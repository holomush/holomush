---
verdict: approve
phase: plan
reviewed_at: 2026-12-29T15:52:35+00:00
head: 10e29c08c04f005663019bb265b478b2e71d7f93
round: 2
next_id: 20
lenses:
  spec-lint: ok
  plan-approach: ok
  plan-fit: ok
  plan-edges: ok
  verify: not-applicable
  second-opinion: not-applicable
---

# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| Each connection on a session must receive every event that matches its filters | goal | Each connection receives every matching event; A live connection ID is not taken over |
| Cursor resume must still work across a reconnect of one tab | goal | A reopened connection resumes its position; Clients present a stable connection ID; Core reports the connection ID in effect |
| Consumers must not pile up | goal | Session consumers are removed |
| The second-tab spec of web/e2e/scenes.spec.ts must be stable | goal | Each connection receives every matching event |
| Core opens one durable consumer for each connection, named `session_<sessionID>_<connectionID>`. A Subscribe without a connection ID keeps the name `session_<sessionID>`. | what-changes | Each connection receives every matching event |
| A reconnect resumes by identity. The client presents the connection ID that it had, and core reopens the consumer of that ID, which kept its position. | what-changes | A reopened connection resumes its position; Clients present a stable connection ID |
| When a presented connection ID is live already, core assigns a new connection ID and starts the new consumer right after the acknowledged position of the presented one. No connection takes over a live one. Core tells the gateway the connection ID that is in effect in a new first control frame of each Subscribe stream. | what-changes | A live connection ID is not taken over; Core reports the connection ID in effect |
| A consumer that does not exist yet starts at a bounded position. For a detached session, that is the detach time. If the session has other live connections, it is the current time. Otherwise it is the scope floor of today. | what-changes | A new consumer starts at a bounded position |
| A web tab keeps its connection ID in sessionStorage, one key for each session and surface, and sends it in a new field of `StreamEventsRequest`. | what-changes | Clients present a stable connection ID |
| The telnet gateway derives its connection ID from the session ID, so that a telnet client resumes after a reconnect. | what-changes | Clients present a stable connection ID |
| JetStream removes an idle session consumer after a configured time, 1 hour by default (24 hours before). When a session row is deleted, core deletes every consumer of that session. | what-changes | Session consumers are removed |
| A new invariant INV-EVENTBUS-31 states that each connection on a session receives every event that matches its filters. The INV-SCENE-23 integration test uses one session ID for its two streams. | what-changes | Each connection receives every matching event |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | a7ba0259a6ec0eb7b8a8169c8e29f913db0450e0 | a9cd78ffdc1451ae638029509132cd1f51030522f9275a13aa2f25db671414cb | 9cb2f6109028 | changes-requested | 19 | 0 | 0 | 0 |  |
| 2 | plan | check | 10e29c08c04f005663019bb265b478b2e71d7f93 | ee88426a24891bcad05e3b94153532bca13b3e7e7e81286d4eeca55f3c1a57e5 | 8f15d64b9a7e | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/session-event-delivery/spec.md","Scenario: Return to a detached session"],"the stream delivers the events from the detach time on, and no event before the scope floor"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | The detach time is gone before Subscribe on every reattach through SelectCharacter. SelectCharacter sets the row active with a nil detach time, so newConsumerStart returns the scope floor or now, never the detach time. A telnet login and the scenes workspace both take this path. Without a kept consumer, telnet replays everything since the arrival at the location. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/session-event-delivery/spec.md","Requirement: Core reports the connection ID in effect"],"The gateways MUST use only that connection ID in a Disconnect request and in the stream-opened frame for the client."] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | If the first core open of a web stream fails before the assignment, the client never gets its connection ID. The existing error path sets firstOpen to false, so the retry is a later open: it sends RECONNECTED and drops CONNECTION_ASSIGNED. No STREAM_OPENED follows, assigned stays false, and a reassigned ID is lost, so the lease refresh names the wrong connection and no Disconnect runs. Today STREAM_OPENED goes out before that error. |
| R-3 | 1 | 1 | blocker | deviates-design | wrong-behaviour | ["artifact",["specs/session-event-delivery/spec.md","Scenario: Telnet resubscribe on one socket"],"the request carries the connection ID that core assigned, and it does not mark the ID as reassignable"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  | scope? in-change 0.62 | After a core crash the old connection row remains, so a telnet resubscribe with its own non-reassignable ID is refused. The refusal arrives at the first Recv, trySubscribe returns a closed channel with no error, and resubscribe reports success, so the Handle loop retries with no backoff. Its lease ticker keeps refreshing the stale row under the same ID, so the sweep never removes it and the player stays cut off. Today each trySubscribe mints a new ID and recovers at once. |
| R-4 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/session-event-delivery/spec.md","Scenario: A consumer deletion fails"],"**THEN** the deletion of the session row still succeeds, and core logs the failure"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | No task tests the scenario of a failed consumer deletion. Task 2.5 names no test in which the deletion fails, and the log line lives in an untested closure of cmd/holomush/sub_grpc.go. |
| R-5 | 1 | 1 | blocker | in-change | wrong-behaviour | ["artifact",["specs/session-event-delivery/spec.md","Requirement: A live connection ID is not taken over"],"Core MUST NOT change or remove the live connection."] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | ped-2: A late removal by the previous stream deletes the row of the live stream that reopened with the same connection ID. Two removals run for each closed stream, the deferred RemoveConnection of core and the Disconnect of the gateway, and both match on the ID alone. Until now each StreamEvents call had a fresh ID, so this could not happen. If the client reopens between the two, the second one removes the new row: the session detaches under a live stream, and a duplicated tab can register the same ID and share the consumer again. I3 does not help, because the ID was assigned to both streams.; pap-6: D4 uses the ID in effect for the registration, the frame and the bus stream only. The Subscribe handler parses the request's connection ID a second time for the live loop, which reads that connection's focus to decide between scene content and a badge. If the build leaves that line as it is, a reassigned stream follows the focus of the other tab. No scenario covers it. |
| R-6 | 1 | 1 | should-fix | deviates-design | wrong-behaviour | ["artifact",["design.md","D4: Core assigns the connection ID in effect"],"The mark is dropped: without it, the first tab still resumes after its own reload"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | D4 drops the deletion of a refused consumer that the operator chose in C4, and its reason covers only the browser tab. The telnet case that the deletion fixed (O3) comes back: after a refused telnet login, the next login with the derived ID reopens the old consumer and shows again what the random ID showed. Telnet drops only a repeat of the last event ID. |
| R-7 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/session-event-delivery/spec.md","Scenario: A live connection at the end of a session"],"core keeps the consumer of that connection until its stream ends, and deletes it then"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | The two removal paths of D7 can both skip one consumer. Each delete site publishes session_ended before it deletes the row, so the Subscribe handler can end in between. If Delete reads the connection IDs before the handler removes its row, and the handler reads the session before the DELETE, the hook keeps the consumer and the handler keeps it too. It stays until the idle expiry. |
| R-8 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/session-event-delivery/spec.md","Scenario: A session ends"],"**THEN** no consumer of the first session exists, and both consumers of the second session exist"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | No test runs the wiring that removes consumers in production. Task 2.5 tests the store hook and the handler with doubles, and task 1.5 tests the event bus alone. If cmd/holomush/sub_grpc.go sets no hook or no ConsumerRemover, the nil remover skips the step, all planned tests pass, and no consumer is deleted when a session ends. |
| R-9 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["path","internal/grpc/subscribe_handler.go",615] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | The Subscribe loop would keep the presented ID after a reassignment. The handler parses req.ConnectionId again before runSubscribeLoop, and dispatchDelivery reads the focus of that ID. A duplicated tab would then get scene content or badges by the focus of the first tab. D4 names the ID in effect only for the frame and the bus stream, and no test of task 2.3 looks at the loop. |
| R-10 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D3: Start of a new consumer"],"its `AckFloor.Stream` is above zero"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | Branch 2 of D3 excludes an acknowledged position of zero. The presented connection is live, so otherLive is true and the fallback start is the current time. Each event that the presented connection received and did not acknowledge is then skipped. Position zero is what JetStream reports for a consumer of a new, empty stream before its first ack. The planned table row for an ack floor of zero would fix the wrong result in a test. |
| R-11 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D7: Removal of consumers"],"`Delete` and `DeleteByCharacter` read the connection IDs of the session before the DELETE"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | A stream that ends while its session row is deleted can leave its consumer behind. Delete reads the live connection IDs in a separate statement before the DELETE. If the stream ends between the two, its handler still finds the session and keeps the consumer, and the hook keeps it too because the ID was in the list. The session-ended event goes out right before Delete, so the two run at the same time at each quit, logout and boot. The consumer stays until the idle expiry. |
| R-12 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","1. Event bus: one consumer for each connection"],"(the name with and without a connection ID, and a 1 hour inactive threshold)"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | No planned test passes a configured idle expiry to a consumer. Both tests of task 1.4 assert 1 hour, which is also the built-in default of the subscriber. If Subsystem.Subscriber never passes the setting, both stay green and event_bus.session_consumer_idle_expiry has no effect. |
| R-13 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/session-event-delivery/spec.md","Scenario: A duplicated browser tab"],"and the first stream stays open"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | Nothing asserts that the first stream of a duplicated tab stays open. Task 2.3 checks the options of the second bus stream only. If the deferred cleanup of the second stream removed the presented ID, the row of the first tab would go and every planned test would pass. |
| R-14 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/session-event-delivery/spec.md","Scenario: Terminal and workspace in one tab"],"**THEN** each of the two surfaces keeps and presents its own connection ID"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | No step proves that the terminal page presents its stored connection ID. Task 4.2 changes +page.svelte, but its one test is in altSessions.test.ts and covers the workspace surface. The second-tab E2E spec of task 5.2 opens new tabs and asserts no ID, so it passes with the terminal part missing. |
| R-15 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D1: One consumer for each connection"],"Session IDs and connection IDs are ULIDs, so a name holds only characters that JetStream allows"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  | severity? blocker 0.69 | D1 relies on connection IDs being ULIDs, but the guards accept other text. ulidgen.Parse and the ulid.Parse of the Subscribe handler check the length and the first character only, so a 26-character value with dots or spaces passes. The ID now comes from the browser. If the raw string goes into the consumer name, JetStream refuses the name and the stream of that tab fails on each retry. |
| R-16 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D4: Core assigns the connection ID in effect"],"for the PostgreSQL unique violation `23505` (`errors.As` to `*pgconn.PgError`)"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | D4 and task 2.2 write one more unique-violation (23505) check in internal/store, although the repository already has several copies and an exported dek.IsUniqueViolation. |
| R-17 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D7: Removal of consumers"],"`Config.Defaults` sets 1 hour."] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | D7 states the 1 hour idle expiry twice, in Config.Defaults and in DefaultSessionInactiveThreshold, and does not tie one to the other. |
| R-18 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D3: Start of a new consumer"],"returns a connection with an ID other than the own one, `otherLive` is true"] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | D3 finds another live connection by scanning ListConnectionsBySession, where the existing CountConnections after the own registration answers it. |
| R-19 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D7: Removal of consumers"],"`PostgresSessionStore` gets `SetDeleteHook("] | fixed | 8c7fd34e777dd92eaaf644f7a82e4fcc06c2b93e | 1 |  |  | D7 adds a store-level delete hook and names neither the existing teardown hooks (WithDisconnectHook, ReaperConfig.OnExpired) nor why they do not serve. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/session-consumer-per-connection/.openspec.yaml | 0cffcb2f79d64a42615cd1df8a86f2aee22ea716 |  |
| openspec/changes/session-consumer-per-connection/clarify.md | c3828e2cc57e7e029acc58512bbbd7dafec03399 |  |
| openspec/changes/session-consumer-per-connection/design.md | 7a4a8356f7848b46c972e85cd491ec915c32ff7b |  |
| openspec/changes/session-consumer-per-connection/explore.md | 860993df5a7ebdc8ff032e8cc1663f0169e7efa9 |  |
| openspec/changes/session-consumer-per-connection/proposal.md | 0146c151bcf15d6c6ce40487803e78e1936c8f3a |  |
| openspec/changes/session-consumer-per-connection/specs/session-event-delivery/spec.md | a2b6ea7990b42be8ef4f5cef6b5b1cb641d058a2 |  |
| openspec/changes/session-consumer-per-connection/tasks.md | sha256:9bd8eb99bd3762eedacbb91b509fc0930d6a76f6ca766993698623a46d149e14 |  |
