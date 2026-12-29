# Proposal

## Why

GitHub issue 5192: two client connections on one game session share one JetStream durable pull consumer named `session_<sessionID>`. JetStream gives each message of a consumer to one reader, so each connection gets about half of the events. On `main` at `863d66c3` the reproduction test delivers 10 of 20 events to each of two streams. The defect makes the second-tab spec of `web/e2e/scenes.spec.ts` flaky, and that spec failed CI on `main` on 2026-12-28. The loss is silent, and it affects each player who opens a second tab or uses web and telnet together.

## What Changes

- Core opens one durable consumer for each connection, named `session_<sessionID>_<connectionID>`. A Subscribe without a connection ID keeps the name `session_<sessionID>`.
- A reconnect resumes by identity. The client presents the connection ID that it had, and core reopens the consumer of that ID, which kept its position.
- When a presented connection ID is live already, core assigns a new connection ID and starts the new consumer right after the acknowledged position of the presented one. No connection takes over a live one. Core tells the gateway the connection ID that is in effect in a new first control frame of each Subscribe stream.
- A consumer that does not exist yet starts at a bounded position. For a detached session, that is the detach time. If the session has other live connections, it is the current time. Otherwise it is the scope floor of today.
- A web tab keeps its connection ID in sessionStorage, one key for each session and surface, and sends it in a new field of `StreamEventsRequest`.
- The telnet gateway derives its connection ID from the session ID, so that a telnet client resumes after a reconnect.
- JetStream removes an idle session consumer after a configured time, 1 hour by default (24 hours before). When a session row is deleted, core deletes every consumer of that session.
- A new invariant INV-EVENTBUS-31 states that each connection on a session receives every event that matches its filters. The INV-SCENE-23 integration test uses one session ID for its two streams.

Not in this change:

- The client type of web streams. The web gateway keeps `ClientType: "terminal"` for every web stream. GitHub issue 5266 tracks it.
- A migration of the consumers named `session_<sessionID>` that exist at the upgrade. JetStream removes each after its idle time.
- A history load for telnet.
- The close of GitHub issues 4646 and 4942. The pull request states whether the repeated E2E runs support a close.

## Capabilities

### New Capabilities

- `session-event-delivery`: how the events of a game session reach each of its connections: one consumer for each connection, resume after a reconnect, the start position of a new consumer, and the removal of consumers.

### Modified Capabilities

None.

## Impact

- `internal/eventbus`: consumer name, open options, start position, consumer removal, idle time setting.
- `internal/grpc`: the Subscribe handler (connection assignment, start time, first control frame).
- `internal/store`: a typed error for a connection ID that is in use, and a hook after a session row is deleted.
- `internal/web`, `internal/telnet`, `internal/ulidgen`: the gateways present, keep and derive connection IDs.
- `api/proto/holomush/core/v1/core.proto`, `api/proto/holomush/web/v1/web.proto`, and the generated Go and TypeScript clients.
- `web/src`: the terminal page and the scenes workspace keep their connection IDs.
- `docs/architecture/invariants.yaml`, the event store page of the docs site, and the comments that state the old consumer name.
- An operator sees one consumer for each connection in JetStream, and a new setting `event_bus.session_consumer_idle_expiry`.

Acceptance command:

```bash
mise run test -- -run '^(TestTwoConnectionsOnOneSessionBothSeeEveryEvent|TestReopenedConnectionResumesAfterItsLastAckedEvent|TestContinuingConnectionStartsAfterTheAckedPositionOfTheNamedConnection|TestDeleteSessionConsumersRemovesEveryConsumerOfThatSessionOnly)$' ./internal/eventbus/
```
