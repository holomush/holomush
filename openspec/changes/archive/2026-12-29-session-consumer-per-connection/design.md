# Design

## Context

GitHub issue 5192. `JetStreamSubscriber.OpenSession` (`internal/eventbus/subscriber.go`) names the durable pull consumer `session_<sessionID>`. Each Subscribe stream of a session opens that same consumer, and JetStream gives each message of a consumer to one reader. The exploration record `explore.md` holds the facts and the choices C1 to C11.

The facts that the design builds on, each read in the code at `863d66c3`:

- The Subscribe handler (`internal/grpc/subscribe_handler.go`) registers the connection with `sessionStore.AddConnection` before it opens the bus stream, and removes the row in a deferred `RemoveConnection`. The primary key of `session_connections` is the connection ID.
- The web gateway (`internal/web/handler.go`, `StreamEvents`) mints one connection ID for each client stream. The telnet gateway (`internal/telnet/gateway_handler.go`, `trySubscribe`) mints one for each Subscribe.
- `LifecycleHandler.Disconnect` (`internal/grpc/lifecycle_handler.go`) and `RemoveConnection` remove a connection row by its ID alone. The lease refresh, the focus of a connection and the stream registry also use the connection ID.
- grpc-go returns a stream from `Subscribe` before the handler ran. A handler error arrives at the first `Recv`.
- `buildConsumerConfig` (`internal/eventbus/subscriber_consumer_config.go`) copies the start policy of a consumer that exists (INV-PRIVACY-8), and starts a new one by time at `minFloor`.
- The per-event scope floor check of the Subscribe loop (`internal/grpc/subscribe_handler.go`, the `streamScopeFloor` comparison) drops an event below the floor at delivery, for each start policy.
- `SelectCharacter` clears the detach time of a session before the Subscribe of the reattach runs.
- The session store deletes a session row in `PostgresSessionStore.Delete` and `PostgresSessionStore.DeleteByCharacter` (`internal/store/session_store.go`). Each caller publishes the session-ended event before it deletes the row. PostgreSQL also deletes session rows by the foreign key cascade from `player_sessions` (`internal/store/migrations/000008_session_player_fk.sql`), and no Go code runs for those.
- The session store locks the session row before a connection row (INV-SCENE-27, `RemoveConnectionAndCount`).
- `ulid.ParseStrict` accepts lowercase letters.
- nats.go v1.56.0 has `ConsumerInfo.AckFloor.Stream`, `ConsumerConfig.Metadata`, `DeliverByStartSequencePolicy`, `Stream.ConsumerNames` and `Stream.DeleteConsumer`.

## Goals / Non-Goals

**Goals:**

- Each connection on a session receives every event that matches its filters.
- One connection resumes at its own position after a reconnect.
- The number of consumers stays bounded.
- The identity of a connection row does not change: each stream keeps a fresh connection ID, so the removal, the lease, the focus and the registry of a connection work as they do today.

**Non-Goals:**

- The client type of web streams (GitHub issue 5266).
- A history load for telnet.
- A consumer that outlives its session.

## Decisions

### D1: A resume key names the consumer, and the connection ID stays fresh

The first plan of this change reused the connection ID as the resume identity (choices C2 to C5 of `explore.md`). The plan review showed that a reused connection ID lets a late removal of the old stream delete the row of the new one, and lets a reassigned stream read the focus of another tab. This design keeps the results of C2 to C5 and changes the mechanism: the client presents a **resume key**, and each stream still gets a fresh connection ID.

- A resume key is a ULID in canonical text form. `internal/ulidgen` gets `ParseCanonical(s string) (ulid.ULID, error)`, which fails when `ulid.ParseStrict` fails or when the `String()` of the parsed value differs from `s`. Core and the web gateway both call it, so a consumer name holds only characters that JetStream allows.
- `sessionConsumerName(sessionID, resumeKey string) string` returns `session_<sessionID>_<resumeKey>`, and `session_<sessionID>` for an empty key. Session IDs are ULIDs, so the prefix `session_<sessionID>_` matches the consumers of exactly one session.
- A Subscribe with a connection ID and no resume key uses the connection ID as its resume key. A Subscribe with no connection ID ignores a resume key and keeps the name `session_<sessionID>`.

`Subscriber.OpenSession` gets a variadic tail, so that each existing call compiles unchanged:

```go
type SessionOpenOptions struct {
    ResumeKey    string // names the consumer of one connection
    ContinueFrom string // resume key whose acknowledged position seeds a new consumer
}
type SessionOpenOption func(*SessionOpenOptions)

func WithResumeKey(key string) SessionOpenOption
func ContinuingFrom(key string) SessionOpenOption
func ApplySessionOpenOptions(opts ...SessionOpenOption) SessionOpenOptions

OpenSession(ctx context.Context, sessionID string, identity SessionIdentity,
    filters []Subject, minFloor time.Time, opts ...SessionOpenOption) (SessionStream, error)
```

`ApplySessionOpenOptions` is exported so that a test double of `Subscriber` can read the options. `jetStreamSessionStream` already keeps its consumer name. `SetFilters` changes only through `buildConsumerConfig`, which now copies the `Metadata` of a consumer that exists (D2).

The implementers of `Subscriber.OpenSession` (`rg -n "\) OpenSession\(" --type go`): `internal/eventbus/subscriber.go`, `internal/eventbus/bus_test.go`, `internal/grpc/server_helpers_test.go`, `internal/grpc/subscribe_server_test.go` (three), `test/integration/world/world_suite_test.go`, `test/integration/auth/auth_suite_test.go`. Each gets the variadic parameter. The one production caller is `internal/grpc/subscribe_handler.go` (`rg -n "\.OpenSession\(" --type go -g '!*_test.go'`).

### D2: The start of a consumer

One function reads the consumers of a session, and both the start rule and the removal (D5) use it:

```go
// sessionConsumerInfos returns the info of each consumer of the stream whose name equals
// session_<sessionID> or starts with session_<sessionID>_.
func (s *JetStreamSubscriber) sessionConsumerInfos(ctx context.Context, sessionID string) ([]*jetstream.ConsumerInfo, error)
```

A continuation leaves a record on the new consumer, and it never writes to the consumer of the presented key. The record is two entries of `ConsumerConfig.Metadata`, set when the consumer is created: `holomush.continues` with the presented key, and `holomush.continued_at` with the acknowledged stream sequence of the presented consumer as decimal text. A live connection can hold the presented consumer, and only the Subscribe handler that owns a consumer writes its config.

`OpenSession` with a resume key K reads `sessionConsumerInfos` and decides in this order:

1. The consumer of K exists, and another consumer of the session holds a record that names K at the acknowledged position that K still holds: K is stale. Delete it, and start a new consumer by sequence after the highest acknowledged position of the deleted consumer and the other consumers of the session.
2. The consumer of K exists otherwise: resume it. `buildConsumerConfig` copies its start policy and its `Metadata`, so INV-PRIVACY-3 and INV-PRIVACY-8 hold unchanged, and a filter change keeps a record.
3. The consumer of K does not exist, and the consumer of `ContinueFrom` exists: start by sequence at its `AckFloor.Stream + 1`, with the record on the new consumer. An acknowledged position of zero is valid and gives sequence 1.
4. The consumer of K does not exist otherwise, and the session has one or more consumers: start by sequence at the highest `AckFloor.Stream + 1` of them.
5. The session has no consumer: start by time at `minFloor`, or `DeliverAllPolicy` for a zero `minFloor`, as today.

An open without a resume key resumes the consumer `session_<sessionID>` or takes step 5, which is the behavior of today.

If the continuing consumer is gone when K returns, no record names K, and step 2 resumes K at its own position. K then delivers again what the continuing consumer showed. K never starts before its own acknowledged position.

A start by sequence can begin before the scope floor. The per-event scope floor check at delivery drops such events, so the privacy floor holds. The Subscribe handler keeps `maxStreamScopeFloor` for `minFloor` unchanged.

This replaces the time rule of choice C6 (detach time, or the current time with other live connections). The detach time is not available at Subscribe after a `SelectCharacter` reattach, and a count of connection rows is wrong while a stale row exists. The acknowledged positions of the consumers of the session need neither, and they also carry a consumer from before the upgrade (choice C11).

`buildConsumerConfig` gets two parameters, and a new method of `JetStreamSubscriber` computes them:

```go
// startSeq is the stream sequence at which a consumer that does not exist starts. Zero means: start by time.
// metadata is the Metadata of a consumer that does not exist. A consumer that exists keeps its own.
func buildConsumerConfig(ctx context.Context, js consumerLookup, streamName, consumerName string,
    filterSubjects []string, minFloor time.Time, startSeq uint64, metadata map[string]string) (jetstream.ConsumerConfig, error)

// resolveStart applies steps 1 to 4. It deletes a stale consumer of the key. It returns the start
// sequence and the metadata for a consumer to create, or zero and nil.
func (s *JetStreamSubscriber) resolveStart(ctx context.Context, sessionID string, o SessionOpenOptions) (uint64, map[string]string, error)
```

The callers of `buildConsumerConfig` (`rg -n "buildConsumerConfig\(" --type go`): `OpenSession` and `SetFilters` in `internal/eventbus/subscriber.go`, and five calls in `internal/eventbus/subscriber_consumer_config_test.go`. `SetFilters` passes zero and nil. A lookup error other than not-found in `resolveStart` returns `EVENTBUS_CONSUMER_LOOKUP_FAILED`, as the existing lookup does.

### D3: Core keeps a resume key exclusive among the connections of a session

Migration `internal/store/migrations/000058_session_connection_resume_key.sql` adds the column `resume_key TEXT` to `session_connections` and the unique index `session_connections_resume_key_uq` on `(session_id, resume_key)` for rows with a key. `session.Connection` gets the field `ResumeKey string`, and `PostgresSessionStore.AddConnection` writes it.

`AddConnection` returns the oops code `RESUME_KEY_IN_USE` for a unique violation whose constraint is `session_connections_resume_key_uq`. The new leaf package `internal/pgerr` has `IsUniqueViolation(err error) bool` and `ConstraintName(err error) string`. The copies of that check in `internal/eventbus/crypto/dek/`, `internal/bootstrap/setting.go` and `internal/auth/` stay as they are. GitHub issue 5267 tracks their move to `internal/pgerr`, because the `dek` edits need the crypto review.

The Subscribe handler, for a request with a connection ID:

1. A presented resume key that `ulidgen.ParseCanonical` rejects ends the stream with `SUBSCRIBE_INVALID_CONNECTION`, the code of an invalid connection ID. The check runs before `AddConnection` and before `OpenSession`.
2. `AddConnection` succeeds: the key in effect is the presented one. With no presented key, it is the connection ID.
3. `AddConnection` fails with `RESUME_KEY_IN_USE`: the handler mints a key with `ulidgen.New()`, calls `AddConnection` again with it, and opens the bus stream with `ContinuingFrom(<presented key>)`. A failure of the second call returns `SUBSCRIBE_ADD_CONNECTION_FAILED`.
4. After the registration, the handler sends `CONTROL_SIGNAL_RESUME_KEY` with the key in effect, before the bus stream opens.

The handler opens the bus stream with `WithResumeKey(<key in effect>)`. The connection ID of the request is used unchanged for the row, the registry, the focus and the live loop. A stale row after a crash holds its key until the lease sweep, so a re-Subscribe in that time gets a new key that continues after the acknowledged position of the old one.

Proto changes in `api/proto/holomush/core/v1/core.proto`: `SubscribeRequest.resume_key` (`string`, field 8), `ControlSignal.CONTROL_SIGNAL_RESUME_KEY` (value 4), and `ControlFrame.resume_key` (`string`, field 5), set only on that signal. The sites that build a `corev1.SubscribeRequest` (`rg -n "corev1\.SubscribeRequest\{" --type go`): `internal/web/handler.go`, `internal/telnet/gateway_handler.go`, `internal/testsupport/integrationtest/session.go`, `test/integration/auth/multi_tab_test.go`, and tests in `internal/grpc/server_helpers_test.go`, `internal/grpc/subscribe_server_test.go`, `internal/grpcclient/client_test.go`. The field is additive, so only the two gateways change. The sites that read a core control signal (`rg -n "corev1\.ControlSignal_CONTROL_SIGNAL_" --type go -g '!*.pb.go'`): `internal/web/handler.go` maps the new signal, `internal/telnet/gateway_handler.go` and `internal/testsupport/integrationtest/subscribe_stream.go` ignore it, and `internal/grpc` sends it.

### D4: The gateways and the web client

`api/proto/holomush/web/v1/web.proto`: `StreamEventsRequest.resume_key` (`string`, field 3), `ControlSignal.CONTROL_SIGNAL_RESUME_KEY` (value 7) and `ControlFrame.resume_key` (`string`, field 6, after `attach_moment_ms` and `scene_id`). The one production site that reads the request is `StreamEvents` in `internal/web/handler.go`.

- Web gateway: If `ulidgen.ParseCanonical` rejects the presented key, `StreamEvents` drops it. `runSubscribeOnce` gets the parameter `resumeKey *string` and sends its value on each Subscribe. The control mapping forwards a core `CONTROL_SIGNAL_RESUME_KEY` frame as the web one, and stores its key in `*resumeKey`, so a re-Subscribe presents the key in effect. The connection ID, `STREAM_OPENED`, `RECONNECTED`, the lease refresh and `Disconnect` do not change.
- Telnet gateway: `internal/ulidgen` gets `Derive(parts ...string) ulid.ULID`, the first 16 bytes of the SHA-256 of the parts, each followed by a zero byte. `trySubscribe` sends `ulidgen.Derive(h.sessionID, "telnet").String()` as the resume key on each Subscribe, and keeps its fresh connection ID. The `Handle` loop ignores the new control signal. The gateway boundary allows `internal/ulidgen` in a gateway.
- Web client: `web/src/lib/resumeKey.ts` has `loadResumeKey(sessionId, surface)`, `saveResumeKey(sessionId, surface, key)` and `clearResumeKeys()`. The key is `holomush-resume:<sessionId>:<surface>` in sessionStorage, and the surface is `terminal` or `workspace`. The terminal page and `altSessions.svelte.ts` pass the stored key to `streamEvents` and save the key of each resume-key frame. `clearResumeKeys(sessionId)` removes the keys of one session, and with no argument the keys of each session. In `authStore.ts`, `clearCharacterSession` removes the keys of the session that ended, and `clearAuth` removes each key. A key of another session of the tab, such as the workspace session of another character, stays. A duplicated tab copies sessionStorage, so both tabs present one key, and D3 gives the second tab its own.

### D5: Removal of consumers

Three mechanisms:

- Idle expiry. `eventbus.Config` gets `SessionConsumerIdleExpiry time.Duration` with the key `event_bus.session_consumer_idle_expiry`. `DefaultSessionInactiveThreshold` becomes `time.Hour`, and `Config.Defaults` assigns that constant, so the value has one definition. `Subsystem.Subscriber` passes the setting as the first option, `WithSessionInactiveThreshold`.
- A stream whose session is gone deletes its own consumer. `SubscribeDeps` gets the field `ConsumerRemover`, of a new interface in `internal/eventbus`:

  ```go
  type SessionConsumerRemover interface {
      DeleteSessionConsumer(ctx context.Context, sessionID, resumeKey string) error
      DeleteSessionConsumers(ctx context.Context, sessionID string, keepResumeKeys []string) error
  }
  ```

  `*eventbus.Subsystem` implements it. At the end of a Subscribe, the handler first removes its connection row, and then calls `sessionStore.Get`. If that returns the code `SESSION_NOT_FOUND`, the handler calls `DeleteSessionConsumer` for its key in effect, with a context that the stream does not cancel. A nil remover skips the step.
- A deleted session row deletes the consumers that no registered connection reads. `PostgresSessionStore` gets `SetDeleteHook(func(ctx context.Context, sessionID string, liveResumeKeys []string))`. `Delete` and `DeleteByCharacter` share one transaction helper. It locks the session row first with `SELECT id FROM sessions ... FOR UPDATE` (by the ID, or by the character and the status), which is the lock order of INV-SCENE-27. Then it runs `DELETE FROM session_connections WHERE session_id = ... RETURNING resume_key`, and then the DELETE of the session row. A row with a NULL key, which a connection from before the upgrade has, adds nothing to the list. After a commit that deleted a session row, they call the hook. `internal/eventbus` gets the function `SessionDeleteHook(remover SessionConsumerRemover) func(context.Context, string, []string)`, which calls `DeleteSessionConsumers` with a 5 second context that the request does not cancel, and logs a failure with the session ID. `cmd/holomush/sub_grpc.go` and the integration test support package (`internal/testsupport/integrationtest/harness.go`) both set it with `SetDeleteHook`. The hook never fails the deletion.

The order closes the race between the two: either the transaction sees the row of a stream, so the hook keeps that consumer and the stream deletes it at its end, or the row is gone, so the hook deletes the consumer.

`DeleteSessionConsumers` reads `sessionConsumerInfos` (D2), and deletes each consumer except the ones of `keepResumeKeys`. It tries each one, and returns the joined errors. A consumer that is gone already is not an error. A consumer with a registered reader is kept on purpose: a delete under a live reader ends its stream before the session-ended event arrives.

The existing hooks `WithDisconnectHook` and `ReaperConfig.OnExpired` do not serve, because they do not run for each deletion of a session row. `DeleteByCharacter` has callers outside them.

A session row that PostgreSQL deletes by the cascade from `player_sessions` runs no hook. A stream of such a session still deletes its own consumer at its end, and the idle expiry removes the rest.

The integration test support package gets what the specs of the tasks need:

```go
// OpenExtraStream opens one more Subscribe stream on the session, with a fresh connection ID and the given resume key.
func (s *Session) OpenExtraStream(ctx context.Context, resumeKey string) *ExtraStream
func (e *ExtraStream) ResumeKey() string // the key of the resume-key frame
func (e *ExtraStream) WaitForEvent(ctx context.Context, eventType string) *corev1.EventFrame
func (e *ExtraStream) Close()
// SessionConsumerNames returns the names of the consumers of one session on the EVENTS stream.
func (s *Server) SessionConsumerNames(ctx context.Context, sessionID string) []string
```

### D6: Invariants and the old contract

A new registry entry INV-EVENTBUS-31 with `origin_spec: "openspec/specs/session-event-delivery/spec.md"`, bound to `internal/eventbus/subscriber_multiconn_test.go`. The entry of INV-SCENE-23 keeps its text, and its integration test opens both streams with one session ID and two resume keys.

Each place that states the consumer name `session_<sessionID>` as the contract:

- Code comments: `internal/eventbus/subscriber.go` (the comments at `sessionConsumerName`, `OpenSession`, `jetStreamSessionStream` and `DefaultSessionInactiveThreshold`), `internal/eventbus/bus.go` (`SessionStream`), `internal/grpc/subscribe_handler.go` (the `Subscriber` field of `SubscribeDeps`), `internal/grpc/server.go` and `cmd/holomush/sub_grpc.go` ("per-session durable consumers"), `internal/web/handler.go` and `internal/telnet/gateway_handler.go` ("the durable consumer resumes server-side").
- Tests: `TestJetStreamSubscriberUsesSessionConsumerName` in `internal/eventbus/subscriber_test.go` (name and 24 hour threshold), `internal/eventbus/eventbustest/embedded_test.go` and `test/integration/eventbus_e2e/reconnect_resume_test.go` (they open without a resume key and stay valid), `test/integration/privacy/privacy_test.go`, `test/integration/scenes/multi_connection_visibility_test.go`.
- Documents: `site/src/content/docs/contributing/explanation/event-store.md` (the settings list), and the rule file `.claude/rules/event-interfaces.md` (the `Subscriber` signature).
- Historical documents that stay as they are: `docs/superpowers/specs/2026-04-18-jetstream-event-log-design.md`, `docs/superpowers/specs/2026-05-17-history-scope-privacy-design.md`, `docs/adr/holomush-ghpx-filter-at-delivery-and-nats-source-of-truth.md`, `docs/repository-audit/2026-05-13/design-alignment-review.md`. A new ADR in `docs/adr/` records the consumer for each connection and names the ADR that it amends.

### D7: The consumer limit of a session

Idle expiry alone does not bound the consumers of a session, because a client can make a consumer with each Subscribe that presents a new resume key. `resolveStart` calls `makeRoom` before an open creates a consumer:

```go
// DefaultSessionConsumerLimit = 16; Config.SessionConsumerLimit (koanf "session_consumer_limit") overrides it.
func WithSessionConsumerLimit(n int) SubscribeOption
func (s *JetStreamSubscriber) makeRoom(ctx context.Context, sessionID string, keyed []*jetstream.ConsumerInfo, keep string, liveKeys func(ctx context.Context) ([]string, error)) error
```

`keyed` are the consumers of the session with a resume key, without the one to create. The limit counts only those. The consumer `session_<sessionID>` is outside the limit: `makeRoom` does not count it and does not delete it, and `confirmWithinLimit` does not count it. So a session has at most the limit of consumers with a key, and that one more. An open without a resume key creates only that consumer, so it does not call `makeRoom`.

A consumer is idle when its `NumWaiting` is zero and no registered connection holds its resume key. `NumWaiting` alone is not enough: it is zero for a live stream between two pull requests, and a deletion then ends that stream with no error. The Subscribe handler gives the open the lookup `eventbus.WithLiveKeys(func(ctx context.Context) ([]string, error))`, which returns the `ResumeKey` of each row of `ListConnectionsBySession`. The handler adds its connection row before the open and removes it after its stream ends, so each live stream has its key there. `makeRoom` calls the lookup only at the limit, after `resolveStart` listed the consumers, so the row of each listed consumer with a live stream exists by then. If the lookup fails, the open fails with `EVENTBUS_SESSION_CONSUMER_FAILED` and deletes nothing. A row that a crash left keeps its consumer until the row is gone, so an open can fail at the limit in that time. That is better than a stream that loses its events. An open with no lookup uses `NumWaiting` alone.

`makeRoom` deletes idle consumers until the new one fits, in the order of their last activity (the latest of creation, last delivery and last acknowledgement), and never the consumer that the open continues. With too few idle consumers it returns `EVENTBUS_SESSION_CONSUMER_LIMIT`, and the Subscribe handler returns `SUBSCRIBE_FAILED` and removes its connection row.

Opens of one session that run at the same time each see room, so together they can pass the limit. After an open created its consumer, `confirmWithinLimit(ctx, sessionID, name)` counts the consumers of the session again. Over the limit, the open deletes its own consumer and fails with `EVENTBUS_SESSION_CONSUMER_LIMIT`. Each of those opens can fail, and each client subscribes again. The check needs no lock, so it holds for more than one core process. It runs on a context of its own with a 5 second limit, so a caller that cancels right after the creation cannot skip it. If the count fails, the open deletes its consumer too. If the creation itself returns an error, `deleteAfterFailedCreate` deletes the consumer, because the server can apply a creation whose reply the caller did not wait for. A test reaches the call in `OpenSession` with `NewJetStreamSubscriber` over a `jetstream.JetStream` whose `CreateOrUpdateConsumer` creates a second consumer of the session, cancels the context, or returns an error.

A reopen with a resume key calls `UpdateConsumer`, which never creates a consumer. Another open at the limit can delete that consumer after the reopen listed it. The update then returns `jetstream.ErrConsumerDoesNotExist`, and `openConsumer` runs `resolveStart` one more time, so the open creates the consumer with `makeRoom` and `confirmWithinLimit`. A second loss ends the open with `EVENTBUS_SESSION_CONSUMER_GONE`. `SetFilters` calls `UpdateConsumer` for the same reason.

A stream whose consumer is deleted gets no more events. The stream gives `Consume` the handler `jetstream.ConsumeErrHandler(onConsumeError)`. On `jetstream.ErrConsumerDeleted` or `nats.ErrNoResponders` the handler closes the channel `gone`, and `Next` returns `EVENTBUS_SESSION_CONSUMER_GONE`. The Subscribe handler ends the stream with `SUBSCRIPTION_ERROR`, and the client subscribes again.

## Risks / Trade-offs

- [A sparse filter] A new consumer starts after the furthest acknowledged position of the session. If the other connections matched no event for a long time, that position is old, and the new connection replays its own events from there. → Never before the scope floor, and never a loss.
- [Listing consumer names] `sessionConsumerInfos` lists every consumer name of the stream, at each open with a resume key and at the end of a session. → One list request for each Subscribe, and none for an event.
- [A continuing consumer that is gone] The consumer of the presented key then resumes at its own position and delivers again what the continuing consumer showed. → Only after the idle expiry of the continuing consumer, and never a loss.
- [More consumers] One consumer for each connection, and one more for each reassigned key until its idle expiry. → Bounded by the 1 hour idle expiry and the deletion with the session.
- [A reload after a duplicated tab] The first tab keeps its key and its consumer, so it resumes. If its consumer was continued and its acknowledged position did not move, it starts after the furthest reader of the session. → The web client loads history up to the attach moment.
- [Two telnet clients on one session] Both derive the same key, so the second gets a random key at each Subscribe, and its consumer stays until the idle expiry. → Bounded, and rare.
- [The upgrade] A core that restarts with the new code finds the consumer `session_<sessionID>` of each live session, and step 4 of D2 continues after its acknowledged position. → No gap. The old consumer is deleted with its session or after its 24 hour idle time.
- [A half-open telnet socket] The gateway acknowledges events for a client that is gone. → Unchanged from today.

## Requirement map

| Requirement | Decision |
| --- | --- |
| Each connection receives every matching event | D1 |
| A reopened connection resumes its position | D1, D2 |
| A live resume key is not shared | D2, D3 |
| A new consumer starts after the furthest reader of its session | D2 |
| A continued consumer is not replayed | D2 |
| Core reports the resume key in effect | D3, D4 |
| Clients present a stable resume key | D4 |
| Session consumers are removed | D5 |
| A session has a consumer limit | D7 |

## Reuse

- `internal/eventbus/subscriber_consumer_config.go`: `buildConsumerConfig` and its lookup seam `consumerLookup`.
- `internal/eventbus/subscriber.go`: `WithSessionInactiveThreshold`, `jsConsumerLookupAdapter`, `AckSyncForTest`.
- `internal/eventbus/eventbustest/embedded.go`: `eventbustest.New`, `AwaitAckedSeq`.
- `internal/eventbus/subscriber_test.go`: `newTestEnvelope`, `freshSessionID`, `testIdentity`.
- `internal/pgerr/pgerr.go` (new), with the check of `dek.IsUniqueViolation` (`internal/eventbus/crypto/dek/store.go`) as its model.
- `internal/store/session_store.go`: the lock order of `RemoveConnectionAndCount`.
- `test/integration/session/lifecycle_harness_test.go`: the suite that starts `integrationtest.Start`.
- `internal/grpc/scope_floor.go`: `maxStreamScopeFloor`.
- `internal/ulidgen/ulidgen.go`: `New`, and the new `ParseCanonical` and `Derive`.
- `internal/testsupport/integrationtest/session.go`: the Subscribe call with a connection ID.
- `web/src/lib/stores/authStore.ts`: the sessionStorage pattern.
- `web/src/lib/resumeKey.ts` (new).
- `internal/store/migrations/000058_session_connection_resume_key.sql` (new).
- `internal/eventbus/subscriber_multiconn_test.go` (new).

## Invariants

I1: Each connection on a session receives every event that matches its filters (INV-EVENTBUS-31). Enforced: `internal/eventbus/subscriber.go`. Test: `TestTwoConnectionsOnOneSessionBothSeeEveryEvent`.

I2: A consumer that exists and is resumed keeps its start policy (INV-PRIVACY-8). Enforced: `internal/eventbus/subscriber_consumer_config.go`. Test: `TestBuildConsumerConfig_ExistingConsumer_PreservesStartPolicy`.

I3: Two registered connections of one session never hold the same resume key. Enforced: `internal/store/migrations/000058_session_connection_resume_key.sql`. Test: `TestAddConnectionReturnsResumeKeyInUseForADuplicateKeyInOneSession`.

I4: A consumer name holds only a session ID and a canonical ULID. Enforced: `internal/grpc/subscribe_handler.go`. Test: `TestSubscribeRejectsAResumeKeyThatIsNotACanonicalULID`.

## Not covered

- The client type of web streams: GitHub issue 5266.
- A history load for telnet.
- The consumers of a session row that the cascade from `player_sessions` deletes, when no stream reads them: the idle expiry removes them.
- A stream that outlives its connection row. The lease sweep removes a row only when the gateway stops the lease refresh, and a second Subscribe with the same key then shares the consumer until the first stream ends.
- A repeat for two telnet clients on one session: if the first client acknowledged events of its own after the second one joined, it can see again what the second one showed.
- A NATS server whose clock differs from the clock of core, for the start by time of the first consumer of a session: unchanged from today.
- Whether GitHub issues 4646 and 4942 close: the pull request reports the repeated E2E runs, and the operator decides.
