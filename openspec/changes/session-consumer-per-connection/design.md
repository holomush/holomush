# Design

## Context

GitHub issue 5192. `JetStreamSubscriber.OpenSession` (`internal/eventbus/subscriber.go`) names the durable pull consumer `session_<sessionID>`. Each Subscribe stream of a session opens that same consumer, and JetStream gives each message of a consumer to one reader. The exploration record `explore.md` holds the facts and the decisions C1 to C11.

The facts that the design builds on, each read in the code at `863d66c3`:

- The Subscribe handler (`internal/grpc/subscribe_handler.go`) registers the connection with `sessionStore.AddConnection` before it opens the bus stream. `AddConnection` (`internal/store/session_store.go`) is a plain INSERT, and the primary key of `session_connections` is the connection ID.
- The web gateway (`internal/web/handler.go`, `StreamEvents`) mints one connection ID for each client stream, sends the frame `STREAM_OPENED` with that ID right after `Subscribe` returns, and sends the same ID again on each re-Subscribe.
- grpc-go returns a stream from `Subscribe` before the handler ran. A handler error arrives at the first `Recv`.
- The telnet gateway (`internal/telnet/gateway_handler.go`, `trySubscribe`) mints a new connection ID for each Subscribe.
- `LifecycleHandler.Disconnect` (`internal/grpc/lifecycle_handler.go`) removes the connection row whose ID the request names, for any ID of the session.
- `buildConsumerConfig` (`internal/eventbus/subscriber_consumer_config.go`) copies the start policy of a consumer that exists (INV-PRIVACY-8), and starts a new one by time at `minFloor`.
- The per-event scope floor check of the Subscribe loop (`internal/grpc/subscribe_handler.go`, the `streamScopeFloor` comparison) drops an event below the floor at delivery, for each start policy.
- A session row is deleted by `PostgresSessionStore.Delete` and `PostgresSessionStore.DeleteByCharacter`. The callers of `Delete` are `internal/session/reaper.go`, `internal/grpc/auth_handlers.go`, `internal/grpc/command_handler.go` (two sites) and `internal/grpc/lifecycle_handler.go` (`rg -n "sessionStore\.Delete\(|r\.store\.Delete\(" --type go -g '!*_test.go'`).
- nats.go v1.56.0 has `ConsumerInfo.AckFloor.Stream`, `DeliverByStartSequencePolicy`, `Stream.ConsumerNames` and `Stream.DeleteConsumer`.

## Goals / Non-Goals

**Goals:**

- Each connection on a session receives every event that matches its filters.
- One connection resumes at its own position after a reconnect.
- The number of consumers stays bounded.
- A client can never remove or take over the connection of another client.

**Non-Goals:**

- The client type of web streams (GitHub issue 5266).
- A migration of the consumers named `session_<sessionID>` that exist at the upgrade.
- A history load for telnet.
- A consumer that outlives its session.

## Decisions

### D1: One consumer for each connection

`sessionConsumerName(sessionID, connectionID string) string` returns `session_<sessionID>_<connectionID>`, and `session_<sessionID>` for an empty connection ID. Session IDs and connection IDs are ULIDs, so a name holds only characters that JetStream allows, and the prefix `session_<sessionID>_` matches the consumers of exactly one session.

`Subscriber.OpenSession` gets a variadic tail, so that each existing call compiles unchanged:

```go
type SessionOpenOptions struct {
    ConnectionID string // names the consumer of one connection
    ContinueFrom string // connection ID whose acknowledged position seeds a new consumer
}
type SessionOpenOption func(*SessionOpenOptions)

func WithConnection(connectionID string) SessionOpenOption
func ContinuingFrom(connectionID string) SessionOpenOption
func ApplySessionOpenOptions(opts ...SessionOpenOption) SessionOpenOptions

OpenSession(ctx context.Context, sessionID string, identity SessionIdentity,
    filters []Subject, minFloor time.Time, opts ...SessionOpenOption) (SessionStream, error)
```

`ApplySessionOpenOptions` is exported so that a test double of `Subscriber` can read the options. `jetStreamSessionStream` already keeps its consumer name, so `SetFilters` needs no change.

The implementers of `Subscriber.OpenSession` (`rg -n "\) OpenSession\(" --type go`): `internal/eventbus/subscriber.go`, `internal/eventbus/bus_test.go`, `internal/grpc/server_helpers_test.go`, `internal/grpc/subscribe_server_test.go` (three), `test/integration/world/world_suite_test.go`, `test/integration/auth/auth_suite_test.go`. Each gets the variadic parameter. The one production caller is `internal/grpc/subscribe_handler.go` (`rg -n "\.OpenSession\(" --type go -g '!*_test.go'`).

Alternative: an options struct in place of the positional parameters. Rejected, because it rewrites about 50 test call sites for no gain.

### D2: Resume by identity

A stream that opens with a connection ID whose consumer exists resumes at the position of that consumer. `buildConsumerConfig` already copies the start policy of a consumer that exists, so INV-PRIVACY-3 and INV-PRIVACY-8 hold unchanged for the new names.

### D3: Start of a new consumer

`buildConsumerConfig` gets one parameter, the name of the consumer to continue from:

```go
func buildConsumerConfig(ctx context.Context, js consumerLookup, streamName, consumerName,
    continueFrom string, filterSubjects []string, minFloor time.Time) (jetstream.ConsumerConfig, error)
```

Its callers (`rg -n "buildConsumerConfig\(" --type go`): `OpenSession` and `SetFilters` in `internal/eventbus/subscriber.go`, and five calls in `internal/eventbus/subscriber_consumer_config_test.go`. `SetFilters` passes an empty `continueFrom`.

The order of the branches:

1. The consumer exists: copy its start policy (unchanged).
2. The consumer does not exist, `continueFrom` is not empty, the lookup of `continueFrom` finds a consumer, and its `AckFloor.Stream` is above zero: `DeliverByStartSequencePolicy` with `OptStartSeq = AckFloor.Stream + 1`.
3. The consumer does not exist in each other case: start by time at `minFloor`, or `DeliverAllPolicy` for a zero `minFloor` (unchanged).
4. A lookup error other than not-found: `EVENTBUS_CONSUMER_LOOKUP_FAILED` (unchanged, and also for the lookup of `continueFrom`).

A start by sequence can begin before the scope floor. The per-event scope floor check at delivery drops such events, so the privacy floor holds.

The Subscribe handler computes `minFloor` for a request with a connection ID with a new function in `internal/grpc/scope_floor.go`:

```go
// newConsumerStart returns the start time for a consumer that does not exist yet.
func newConsumerStart(info *session.Info, floor time.Time, otherLive bool, now time.Time) time.Time
```

- `info.Status == session.StatusDetached` and `info.DetachedAt != nil`: the later of `floor` and `*info.DetachedAt`.
- Otherwise, `otherLive` is true: `now`.
- Otherwise: `floor`.

`info` is the snapshot that the handler reads before `ReattachCAS`, because the reattach clears the detach time. If `sessionStore.ListConnectionsBySession` returns a connection with an ID other than the own one, `otherLive` is true. If that call fails, the handler logs a warning and uses `false`, which replays more and loses nothing. A request without a connection ID keeps `maxStreamScopeFloor` as it is.

### D4: Core assigns the connection ID in effect

This decision replaces the mechanism of choice C4 of `explore.md` and keeps its result. C4 let core refuse with an error code and let the gateway subscribe again. That does not work for the web gateway, which has already sent `STREAM_OPENED` with the refused ID by the time the error arrives at the first `Recv`. C4 also marked the refused consumer as continued and deleted it later. The mark is dropped: without it, the first tab still resumes after its own reload, and the idle expiry of D7 bounds the consumer of a dead connection.

Proto changes in `api/proto/holomush/core/v1/core.proto`:

- `SubscribeRequest.connection_id_reassignable` (`bool`, field 8): the connection ID came from a client or is derived, so another live connection can hold it.
- `ControlSignal.CONTROL_SIGNAL_CONNECTION_ASSIGNED` (value 4), and `ControlFrame.connection_id` (`string`, field 5), set only on that signal.

`PostgresSessionStore.AddConnection` returns the oops code `CONNECTION_ID_IN_USE` for the PostgreSQL unique violation `23505` (`errors.As` to `*pgconn.PgError`). Each other failure keeps its shape.

The Subscribe handler, for a request with a connection ID:

1. `AddConnection` succeeds: the ID in effect is the presented one.
2. `AddConnection` fails with `CONNECTION_ID_IN_USE` and the request is reassignable: the handler mints an ID with `ulidgen.New()`, calls `AddConnection` with it, and opens the bus stream with `ContinuingFrom(<presented ID>)`. A failure of the second `AddConnection` returns `SUBSCRIBE_ADD_CONNECTION_FAILED`.
3. `AddConnection` fails with `CONNECTION_ID_IN_USE` and the request is not reassignable: the handler returns the oops code `SUBSCRIBE_CONNECTION_IN_USE`. The gateways treat it as a transient failure and retry, as they do today for `SUBSCRIBE_ADD_CONNECTION_FAILED`.
4. Right after the registration, the handler sends `CONTROL_SIGNAL_CONNECTION_ASSIGNED` with the ID in effect. It is the first frame of the stream.

The handler opens the bus stream with `WithConnection(<ID in effect>)`. A presented ID of another session cannot reach a consumer of that session, because the consumer name holds the authenticated session ID.

The sites that build a `corev1.SubscribeRequest` (`rg -n "corev1\.SubscribeRequest\{" --type go`): `internal/web/handler.go`, `internal/telnet/gateway_handler.go`, `internal/testsupport/integrationtest/session.go`, `test/integration/auth/multi_tab_test.go`, and tests in `internal/grpc/server_helpers_test.go`, `internal/grpc/subscribe_server_test.go`, `internal/grpcclient/client_test.go`. The new field is additive, so only the two gateways change. The sites that read a core control signal (`rg -n "corev1\.ControlSignal_CONTROL_SIGNAL_" --type go -g '!*.pb.go'`): `internal/web/handler.go`, `internal/telnet/gateway_handler.go`, `internal/testsupport/integrationtest/subscribe_stream.go`, `internal/grpc/server.go`, `internal/grpc/subscribe_handler.go` and tests. The two gateways handle the new signal, and the integration test support package ignores it.

### D5: The web gateway and the web client

`api/proto/holomush/web/v1/web.proto`: `StreamEventsRequest.connection_id` (`string`, field 3), the connection ID that the client last received for this session and surface. The one production site that reads the request is `StreamEvents` in `internal/web/handler.go`. The tests in `internal/web/handler_test.go` build it.

`StreamEvents` keeps the connection in a small struct:

```go
type streamConn struct {
    id           string // the ID to send on the next Subscribe
    reassignable bool   // true until core assigned an ID
    assigned     bool   // core sent CONNECTION_ASSIGNED for id
}
```

- A request ID that `ulidgen.Parse` accepts starts as `{id: <presented>, reassignable: true}`. An empty or invalid one starts as `{id: ulidgen.New().String()}`.
- `runSubscribeOnce` takes `*streamConn` in place of `connID string`. On the first open it reads the first frame before it sends anything to the client. A `CONNECTION_ASSIGNED` frame sets `id`, clears `reassignable` and sets `assigned`. Then the gateway sends `STREAM_OPENED` with `id`. A receive error at that point takes the existing path for a receive error.
- On a later open, the gateway sends `RECONNECTED` as today and drops the `CONNECTION_ASSIGNED` frame.
- If `assigned` is false, the deferred `Disconnect` of `StreamEvents` does not run. Before the assignment, core's own deferred `RemoveConnection` removes the row, and a `Disconnect` with a presented ID can remove the row of another tab.

The web client gets `web/src/lib/connectionId.ts` with `loadConnectionId(sessionId, surface)`, `saveConnectionId(sessionId, surface, id)` and `clearConnectionIds()`. The key is `holomush-conn:<sessionId>:<surface>` in sessionStorage, and the surface is `terminal` or `workspace`. The terminal page and `altSessions.svelte.ts` pass the stored ID to `streamEvents` and save the ID of each `STREAM_OPENED` frame. `authStore.ts` calls `clearConnectionIds()` where it removes `holomush-session`. A duplicated tab copies sessionStorage, so both tabs present one ID, and D4 gives the second tab its own.

### D6: The telnet gateway

`internal/ulidgen` gets `Derive(parts ...string) ulid.ULID`: the first 16 bytes of the SHA-256 of the parts, each followed by a zero byte. The gateway boundary allows `internal/ulidgen` in a gateway.

`trySubscribe`:

- `h.connectionID` is empty (the first Subscribe after a character selection): the request carries `ulidgen.Derive(h.sessionID, "telnet")` and `connection_id_reassignable: true`.
- `h.connectionID` is set: the request carries it, not reassignable.
- `trySubscribe` reads the first frame before it starts the receive goroutine. A `CONNECTION_ASSIGNED` frame sets `h.connectionID`. Each other first frame goes into the event channel. A receive error sets `h.lastSubscribeErr` to `grpcclient.TranslateSubscribeErr(err)`, and `trySubscribe` returns a closed channel, so the `Handle` loop classifies the error as it does today.

The four sites that clear `h.sessionID` already clear `h.connectionID` (`rg -n 'h\.connectionID = ""' internal/telnet/gateway_handler.go`), so a new selection derives again. The `Handle` loop ignores a later `CONNECTION_ASSIGNED` frame.

### D7: Removal of consumers

Three mechanisms, each with one owner:

- Idle expiry. `eventbus.Config` gets `SessionConsumerIdleExpiry time.Duration` with the key `event_bus.session_consumer_idle_expiry`, and `Config.Defaults` sets 1 hour. `Subsystem.Subscriber` passes it as the first option, `WithSessionInactiveThreshold`. `DefaultSessionInactiveThreshold` becomes `time.Hour`.
- A stream whose session is gone deletes its own consumer. `SubscribeDeps` gets `ConsumerRemover`, a new interface in `internal/eventbus`:

  ```go
  type SessionConsumerRemover interface {
      DeleteSessionConsumer(ctx context.Context, sessionID, connectionID string) error
      DeleteSessionConsumers(ctx context.Context, sessionID string, keepConnectionIDs []string) error
  }
  ```

  `*eventbus.Subsystem` implements it. When the Subscribe handler returns, and `sessionStore.Get` returns the code `SESSION_NOT_FOUND`, the handler calls `DeleteSessionConsumer` for its own connection with a context that the stream does not cancel. At that point the session-ended event is already delivered on the stream. A nil remover skips the step.
- A deleted session row deletes the consumers that no live connection reads. `PostgresSessionStore` gets `SetDeleteHook(func(ctx context.Context, sessionID string, liveConnectionIDs []string))`. `Delete` and `DeleteByCharacter` read the connection IDs of the session before the DELETE, and call the hook after a DELETE that succeeded (for `DeleteByCharacter`: that returned a row). `cmd/holomush/sub_grpc.go` sets the hook to `s.cfg.EventBus.DeleteSessionConsumers(ctx, sessionID, liveConnectionIDs)` with a 5 second context that the request does not cancel, and logs a failure. The hook never fails the deletion.

`DeleteSessionConsumers` lists the consumer names of the stream, and deletes each name that equals `session_<sessionID>` or starts with `session_<sessionID>_`, except the names of `keepConnectionIDs`. A consumer that is gone already is not an error. A live consumer is kept on purpose: a delete under a live reader ends its stream before the session-ended event arrives.

### D8: Invariants and the old contract

A new registry entry INV-EVENTBUS-31 with `origin_spec: "openspec/specs/session-event-delivery/spec.md"`, bound to `internal/eventbus/subscriber_multiconn_test.go`. The entry of INV-SCENE-23 keeps its text, and its integration test opens both streams with one session ID and two connection IDs.

Each place that states the consumer name `session_<sessionID>` as the contract:

- Code comments: `internal/eventbus/subscriber.go` (the comments at `sessionConsumerName`, `OpenSession` and `jetStreamSessionStream`), `internal/eventbus/bus.go` (`SessionStream`), `internal/grpc/subscribe_handler.go` (the `Subscriber` field of `SubscribeDeps`), `internal/grpc/server.go` and `cmd/holomush/sub_grpc.go` ("per-session durable consumers"), `internal/web/handler.go` and `internal/telnet/gateway_handler.go` ("the durable consumer resumes server-side").
- Tests: `TestJetStreamSubscriberUsesSessionConsumerName` in `internal/eventbus/subscriber_test.go` (name and 24 hour threshold), `internal/eventbus/eventbustest/embedded_test.go` and `test/integration/eventbus_e2e/reconnect_resume_test.go` (they open without a connection ID and stay valid), `test/integration/privacy/privacy_test.go`, `test/integration/scenes/multi_connection_visibility_test.go`.
- Documents: `site/src/content/docs/contributing/explanation/event-store.md` (the settings list), and the rule file `.claude/rules/event-interfaces.md` (the `Subscriber` signature).
- Historical documents that stay as they are: `docs/superpowers/specs/2026-04-18-jetstream-event-log-design.md`, `docs/superpowers/specs/2026-05-17-history-scope-privacy-design.md`, `docs/adr/holomush-ghpx-filter-at-delivery-and-nats-source-of-truth.md`, `docs/repository-audit/2026-05-13/design-alignment-review.md`. A new ADR in `docs/adr/` records the consumer for each connection and names the ADR that it amends.

## Risks / Trade-offs

- [The upgrade] A connection that is live across the upgrade gets a new consumer by D3. If stale connection rows remain, it starts at the current time, and a telnet client can miss the events of the restart window. → Accepted for this release. The web client loads history up to the attach moment. The old `session_<sessionID>` consumers expire after their 24 hour idle time.
- [A stale connection row] After a crash of core or a gateway, a connection row can remain until the lease sweep. A first Subscribe in that window sees another live connection and starts at the current time. → A client that presents its kept ID resumes its consumer and is not affected.
- [A stream that ends before the assignment] The gateway sends no `Disconnect`, so the session lifecycle does not run for that stream. → The same result as a gateway that dies before `Disconnect` today. The lease sweep and the session reaper cover it.
- [Listing consumer names] `DeleteSessionConsumers` lists every consumer name of the stream. → It runs only at the deletion of a session row.
- [More consumers] One consumer for each connection, and one more for each reassigned ID until its idle expiry. → Bounded by the 1 hour idle expiry and the deletion with the session.
- [A half-open telnet socket] The gateway acknowledges events for a client that is gone. → Unchanged from today.

## Requirement map

| Requirement | Decision |
| --- | --- |
| Each connection receives every matching event | D1 |
| A reopened connection resumes its position | D2 |
| A live connection ID is not taken over | D3, D4 |
| A new consumer starts at a bounded position | D3 |
| Core reports the connection ID in effect | D4, D5, D6 |
| Clients present a stable connection ID | D5, D6 |
| Session consumers are removed | D7 |

## Reuse

- `internal/eventbus/subscriber_consumer_config.go`: `buildConsumerConfig` and its lookup seam `consumerLookup`.
- `internal/eventbus/subscriber.go`: `WithSessionInactiveThreshold`, `jsConsumerLookupAdapter`.
- `internal/eventbus/eventbustest/embedded.go`: `eventbustest.New`, `AwaitAckedSeq`.
- `internal/eventbus/subscriber_test.go`: `newTestEnvelope`, `freshSessionID`, `testIdentity`, and `eventbus.AckSyncForTest` of `internal/eventbus/subscriber.go`.
- `internal/grpc/scope_floor.go`: `maxStreamScopeFloor`.
- `internal/ulidgen/ulidgen.go`: `New`, `Parse`.
- `internal/grpcclient/client.go`: `TranslateSubscribeErr`.
- `internal/testsupport/integrationtest/session.go`: the Subscribe call with a connection ID.
- `web/src/lib/stores/authStore.ts`: the sessionStorage pattern.
- `web/src/lib/connectionId.ts` (new).
- `internal/eventbus/subscriber_multiconn_test.go` (new).

## Invariants

I1: Each connection on a session receives every event that matches its filters (INV-EVENTBUS-31). Enforced: `internal/eventbus/subscriber.go`. Test: `TestTwoConnectionsOnOneSessionBothSeeEveryEvent`.

I2: A consumer that exists keeps its start policy (INV-PRIVACY-8). Enforced: `internal/eventbus/subscriber_consumer_config.go`. Test: `TestBuildConsumerConfig_ExistingConsumer_PreservesStartPolicy`.

I3: A gateway sends only an assigned connection ID in a Disconnect request. Enforced: `internal/web/handler.go`. Test: `TestStreamEventsSkipsDisconnectBeforeAssignment`.

## Not covered

- The client type of web streams: GitHub issue 5266.
- The consumers named `session_<sessionID>` that exist at the upgrade: they expire.
- A history load for telnet.
- Whether GitHub issues 4646 and 4942 close: the pull request reports the repeated E2E runs, and the operator decides.
