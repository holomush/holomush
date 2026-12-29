# Proposal

## Why

GitHub issue 5192: two client connections on one game session share one JetStream durable pull consumer named `session_<sessionID>`. JetStream gives each message of a consumer to one reader, so each connection gets about half of the events. On `main` at `863d66c3` the reproduction test delivers 10 of 20 events to each of two streams. The defect makes the second-tab spec of `web/e2e/scenes.spec.ts` flaky, and that spec failed CI on `main` on 2026-12-28. The loss is silent, and it affects each player who opens a second tab or uses web and telnet together.

## What Changes

- Core opens one durable consumer for each connection, named `session_<sessionID>_<resumeKey>`. A Subscribe without a connection ID keeps the name `session_<sessionID>`.
- A reconnect resumes by identity. The client presents the resume key that it had, and core reopens the consumer of that key, which kept its position. Each stream still gets a fresh connection ID.
- If a registered connection of the session holds a presented resume key, core assigns a new key and starts the new consumer right after the acknowledged position of the presented one. No connection takes over a live one. Core reports the resume key in effect in a new control frame of each Subscribe stream.
- A consumer that does not exist yet starts after the furthest acknowledged position of the other consumers of its session. For a session with no consumer, it starts at the scope floor of today.
- A web tab keeps its resume key in sessionStorage, one key for each session and surface, and sends it in a new field of `StreamEventsRequest`.
- The telnet gateway derives its resume key from the session ID, so that a telnet client resumes after a reconnect.
- JetStream removes an idle session consumer after a configured time, 1 hour by default (24 hours before). When the session store deletes a session row, core deletes the consumers of that session.
- A new invariant INV-EVENTBUS-31 states that each connection on a session receives every event that matches its filters. The INV-SCENE-23 integration test uses one session ID for its two streams.

Not in this change:

- The client type of web streams. The web gateway keeps `ClientType: "terminal"` for every web stream. GitHub issue 5266 tracks it.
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
- `internal/store`, `internal/session`: a migration that adds the resume key to a connection row, a typed error for a key that is in use, and a hook after a session row is deleted.
- `internal/pgerr` (new): the shared check for a PostgreSQL unique violation.
- `internal/web`, `internal/telnet`, `internal/ulidgen`: the gateways present and derive resume keys.
- `api/proto/holomush/core/v1/core.proto`, `api/proto/holomush/web/v1/web.proto`, and the generated Go and TypeScript clients.
- `web/src`: the terminal page and the scenes workspace keep their resume keys.
- `docs/architecture/invariants.yaml`, the event store page of the docs site, and the comments that state the old consumer name.
- An operator sees one consumer for each connection in JetStream, and a new setting `event_bus.session_consumer_idle_expiry`.

Acceptance command:

```bash
mise run test -- -run '^(TestTwoConnectionsOnOneSessionBothSeeEveryEvent|TestReopenedConnectionResumesAfterItsLastAckedEvent|TestContinuingConsumerStartsAfterTheAckedPositionOfTheNamedKey|TestDeleteSessionConsumersRemovesEveryConsumerOfThatSessionOnly)$' ./internal/eventbus/
```
