---
name: session-consumer-per-connection
mode: full
status: adopted
recall: done
---

# Exploration: session-consumer-per-connection

## Problem

Question: How does each connection on a game session receive every event that matches its own filters, while a reconnect still resumes where it stopped and consumers do not pile up?

Why: A player with two connections on one session (terminal tab plus scenes workspace tab, two tabs, or web plus telnet) loses events at random, because the connections share one JetStream durable pull consumer. GitHub issue 5192, priority high.

If nothing is done: Players keep losing events such as their own `say`, and `web/e2e/scenes.spec.ts` "workspace open in a second tab does not disturb the terminal stream" keeps failing now and then on `main`.

- K1: The gateway translates protocols only and reaches state through core RPCs (`.claude/rules/gateway-boundary.md`).
- K2: An existing durable keeps its DeliverPolicy, OptStartTime and OptStartSeq; only FilterSubjects changes (`docs/architecture/invariants.yaml` lines 2018 and 2102).
- K3: The fix is proven by a test that goes RED on the old code (engram rule wdn1abkmd6).
- K4: The INV-SCENE-23 integration test uses one session ID for its two streams (issue 5192 acceptance).
- K5: A spec that amends a shipped contract lists every string, comment and meta-test that states the old contract (engram rule 8c2mw2qqm4).

## Parts

- Consumer identity in `internal/eventbus` (name, start position, lifetime)
- Core Subscribe handler and connection registration in `internal/grpc`
- Consumer cleanup on connection close and on session end
- Reconnect resume for web and telnet
- Tests: reproduction test, INV-SCENE-23 integration test, E2E repeat runs
- Documents that state the `session_<sessionID>` contract

## Facts

<!-- F1, F2. The source is a path, a command or a link -->

| id | fact | source |
|---|---|---|
| F1 | `OpenSession` names the durable `session_<sessionID>` through `sessionConsumerName`; two calls with one session ID bind two `Consume` loops to one consumer | `internal/eventbus/subscriber.go:43`, `:166`, `:240` |
| F2 | The reproduction test fails on commit 863d66c3: stream 1 got e0,e2,..e18 and stream 2 got e1,e3,..e19 of 20 events | `mise run test -- -run '^TestTwoStreamsOnOneSessionBothSeeEveryEvent$' -v ./internal/eventbus/`, exit 1 |
| F3 | The only production caller of `OpenSession` is the core Subscribe handler, and it passes `req.SessionId` | `codegraph callers OpenSession`; `rg -n "OpenSession\(" --type go -g '!*_test.go'` gives `internal/grpc/subscribe_handler.go:539` |
| F4 | `SetFilters` rewrites FilterSubjects of the consumer by name, so one connection changes the filters of every connection on the session | `internal/eventbus/subscriber.go:340-377` |
| F5 | No code deletes a session consumer; teardown is `InactiveThreshold` of 24 hours | `rg -n "DeleteConsumer" --type go` gives no hit; `internal/eventbus/subscriber.go:38` |
| F6 | A new consumer starts at `minFloor` (by start time) or at the start of the stream; an existing consumer keeps its position | `internal/eventbus/subscriber_consumer_config.go:63-111` |
| F7 | `minFloor` is the latest floor over the filters: `LocationArrivedAt` for a location subject, the join time for a scene subject | `internal/grpc/scope_floor.go:21-54` |
| F8 | The web gateway mints one connection ID per `StreamEvents` call and reuses it for each core re-Subscribe inside that call; it sends `ClientType: "terminal"` for every web stream | `internal/web/handler.go:290`, `:425-431` |
| F9 | The telnet gateway mints a new connection ID in every `trySubscribe`, also for a re-Subscribe on the same socket | `internal/telnet/gateway_handler.go:672` |
| F10 | `StreamEventsRequest` holds only `session_id`; the client learns its connection ID from the `STREAM_OPENED` frame | `api/proto/holomush/web/v1/web.proto:484-490`; `web/src/routes/(authed)/terminal/+page.svelte:335-346` |
| F11 | The terminal page drops a live event whose `eventId` it saw in the backfill or earlier in the stream | `web/src/routes/(authed)/terminal/+page.svelte:397-400`, `:603-613` |
| F12 | Core registers the connection row in `Subscribe` and removes it when the stream ends; `Disconnect` removes it and counts the rest in one transaction | `internal/grpc/subscribe_handler.go:351-389`; `internal/grpc/lifecycle_handler.go:126-151` |
| F13 | The INV-SCENE-23 integration test opens its two streams with distinct session IDs; the registry entry has `binding: pending` | `test/integration/scenes/multi_connection_visibility_test.go:88-102`; `docs/architecture/invariants.yaml:3149-3159` |
| F14 | The contract `session_<sessionID>` is stated in the JetStream design spec, the privacy spec, one ADR and code comments | `rg -n "session_<sessionID>\|per-session durable\|durable consumer per session"`: `docs/superpowers/specs/2026-04-18-jetstream-event-log-design.md:143,523,528,544,943`; `docs/superpowers/specs/2026-05-17-history-scope-privacy-design.md:193,316`; `docs/adr/holomush-ghpx-filter-at-delivery-and-nats-source-of-truth.md:13`; `internal/eventbus/subscriber.go:42,106`; `internal/grpc/subscribe_handler.go:65`; `internal/grpc/server.go:200`; `cmd/holomush/sub_grpc.go:622`; `test/integration/privacy/privacy_test.go:290` |
| F15 | Issues 4646 and 4942 are open and name the same E2E spec | `gh issue view 4646`, `gh issue view 4942` |
| F16 | An earlier session recorded another cause for the same E2E failure: a focus redirect, because the gateway registers every web stream as `terminal` | engram 1v02jrpdd6 |
| F17 | Engram convention: a routing fault across connections is a data-leak defect, routing is keyed by session and connection, and the spec is not quarantined | engram ewhp3q0nk4 |
| F18 | The default session TTL after disconnect is 30 minutes, the connection lease TTL is 45 seconds, and the gateway refreshes the lease every 15 seconds | `cmd/holomush/core.go:172`, `:1060`; `internal/sessionlease/sessionlease.go:22` |
| F19 | `AddConnection` is a plain INSERT with the connection ID as primary key, so a second registration of a live ID fails | `internal/store/session_store.go:557-560` |
| F20 | The session row stores `DetachedAt`, and `ReattachCAS` clears it; `Subscribe` reads the session before the reattach | `internal/session/session.go:226`; `internal/store/session_store.go:468`, `:480`; `internal/grpc/subscribe_handler.go:431-436` |
| F21 | The telnet gateway has no event history load; the web terminal loads history up to the attach moment of the stream | `rg -n "QueryStreamHistory" internal/telnet` gives no hit; `web/src/routes/(authed)/terminal/+page.svelte:352-358` |
| F22 | A durable pull consumer that several clients read is shared like a queue; a consumer is a view with its own cursor; `InactiveThreshold` removes an idle durable consumer | https://github.com/nats-io/nats.docs/blob/master/nats-concepts/jetstream/README.md and https://github.com/nats-io/nats.docs/blob/master/nats-concepts/jetstream/consumers.md |
| F23 | No open issue tracks that the web gateway reports every web stream as client type `terminal` | `gh issue list -R holomush/holomush --state open --search "client_type terminal comms_hub in:title,body"` lists only 5192 |

## Assumptions

<!-- A1, A2. The status is open, tested, accepted or broken. The memory is the id of the engram record, or none: <reason> -->

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | Two consumers with different names each receive every event that matches their filters | The fix does not fix the loss | tested | F22; the distinct-session streams of `test/integration/scenes/multi_connection_visibility_test.go:88-102` each receive their events today | none: tested, not accepted |
| A2 | A connection ID is unique among the live connections of the system | Two live connections share a consumer again | tested | F19: the primary key refuses a second live registration | none: tested, not accepted |
| A3 | The web client can lose its stored connection ID at any time without loss of events | A tab without sessionStorage loses events | tested | F11 and F21: the history load and the event ID check cover a new consumer that starts by the time rule | none: tested, not accepted |
| A4 | One hour of idle life is longer than any reattach of a session | A reattach inside the session TTL finds no consumer and starts by the time rule | accepted | F18: the default TTL is 30 minutes; an operator who sets a TTL above the consumer idle time gets the time rule, which loses nothing on the web and replays from the detach time on telnet | none: the rule is in the change's spec |

## Choices

<!-- C1, C2. A thing that the change leaves out is a choice too. decided is operator or agent. hard (hard to undo), notice (the operator notices it in use) and shown (the operator saw it) are yes or no -->

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | Which fix shape? | A durable consumer for each connection, named from the session ID and the connection ID. A Subscribe without a connection ID keeps the name `session_<sessionID>` | operator | yes | no | yes |
| C2 | How does a reconnect resume? | By identity: the client presents the connection ID that it had, and core reopens the consumer of that ID, which kept its position | operator | yes | yes | yes |
| C3 | Where does a web tab keep its connection ID? | In sessionStorage, one key for each session and surface (terminal, workspace). The tab sends it in a new field of `StreamEventsRequest` | operator | no | no | yes |
| C4 | What happens when a presented connection ID is live already? | Core answers the first Subscribe of a stream with the code `SUBSCRIBE_CONNECTION_IN_USE`. The gateway mints a new ID and subscribes again, and it names the refused ID in a new field of the core `SubscribeRequest`. Core starts the new consumer right after the acknowledged position of the refused one, and marks the refused consumer as continued. Core deletes a consumer that is marked as continued when its own connection ends. No connection takes over a live one. A later re-Subscribe of the gateway with its own ID keeps the behavior of today | operator | no | no | yes |
| C5 | Which connection ID does telnet use? | One derived from the session ID and the word telnet, in ULID form, from a helper in `internal/ulidgen`. A second live telnet client on the session gets a random ID through C4. The telnet gateway keeps its ID for a re-Subscribe on the same socket | operator | yes | no | yes |
| C6 | Where does a consumer start when none exists for the connection ID? | By time: a session with no other live connection that was never detached starts at the floor of today; a session with other live connections starts at now; a detached session starts at its detach time, and never before the floor | operator | no | yes | yes |
| C7 | How long does a consumer live? | JetStream removes it after its own idle time, a config value with a default of 1 hour. When a session ends or times out, core deletes every consumer of that session at once | operator | no | no | yes |
| C8 | Which invariant covers the fix? | A new INV-EVENTBUS entry: each connection on a session receives every event that matches its filters. The reproduction test binds it. The INV-SCENE-23 integration test uses one session ID with two connection IDs | operator | no | no | yes |
| C9 | Is the client type of web streams in the change? | No. The web gateway keeps `ClientType: "terminal"` for every web stream. A new GitHub issue tracks that the client type reaches every place that needs it | operator | no | no | yes |
| C10 | When do issues 4646 and 4942 close? | The pull request says that they can close only if the repeated E2E runs of the second-tab spec stay green. The agent closes neither | operator | no | no | yes |
| C11 | What happens to the consumers named `session_<sessionID>` that exist at the upgrade? | Nothing reads them, and JetStream removes each after its 24 hour idle time. A connection that is live across the upgrade gets a new consumer by C6 | agent | no | no | yes |

## Options

<!-- Two rows or more for each choice with hard: yes. One of them does not take for granted what the others do. depends on holds assumption ids, or none -->

| choice | option | depends on | source |
|---|---|---|---|
| C1 | A consumer for each connection | A1, A2 | issue 5192 option 1 |
| C1 | The first connection keeps the session consumer, and each further one gets its own | A1 | this exploration; needs an atomic claim in PostgreSQL, and replays from an old position after the first connection leaves |
| C1 | The workspace gets its own session | none | issue 5192 option 2; two terminal tabs or web plus telnet still split |
| C2 | Resume by the connection ID that the client keeps | A2, A3 | issue 5192 option 1 |
| C2 | Resume by time only, with no kept ID | none | this exploration; loses telnet events after a hard gateway kill |
| C2 | Resume by a stream position that core stores in PostgreSQL at each close | none | this exploration; needs a migration |
| C5 | Derive the telnet ID in the gateway from the session ID | A2 | operator, round 1 |
| C5 | Core assigns the telnet ID and returns it | none | this exploration; changes the Subscribe contract |

## Stored names

<!-- N1, N2. Each thing whose name or key is stored, and what happens for each event. "not supported: <reason>" is an answer -->

| id | name | renamed | moved | copied | merged | made again |
|---|---|---|---|---|---|---|
| N1 | JetStream consumer name `session_<sessionID>_<connectionID>` | not supported: JetStream has no rename; a change of the name scheme leaves the old consumers to their idle time, and new ones start by C6 | not supported: the stream `EVENTS` is the only home | not supported: JetStream copies no consumer | not supported: two connections never merge | The same name comes back after the idle time removed it; the consumer is new and starts by C6 |
| N2 | sessionStorage key for the connection ID of a session and surface | The tab finds no ID, the gateway mints one, C6 applies | sessionStorage does not leave its tab | A duplicated tab copies it; C4 gives the second tab a new ID | not supported: no two keys merge | A new tab has no key; the gateway mints an ID |
| N3 | Derived telnet connection ID | A change of the derivation gives a new ID; the old consumer goes by its idle time, and C6 applies one time | not supported: the ID is computed, not stored | A second telnet client computes the same ID; C4 gives it a random one | not supported: no two IDs merge | The same session ID gives the same ID again, which is the purpose |

## Prior art

<!-- P1, P2. The verdict is adopt, wrap, borrow, build or not-searched. A source is an https link that was opened -->

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | Several live readers of one stream must each get every message | borrow | "pull consumer multiple subscribers one durable message distribution"; "consumer InactiveThreshold durable ephemeral per-client" | https://github.com/nats-io/nats.docs/blob/master/nats-concepts/jetstream/README.md https://github.com/nats-io/nats.docs/blob/master/nats-concepts/jetstream/consumers.md | The NATS documents say that a shared pull consumer spreads messages over its readers, and that a reader that needs its own copy gets its own consumer. The change keeps the durable pull consumer of the repository and gives each connection one |

## Walkthrough

<!-- One real session of use from its first command, as a list, with each visible thing -->

1. A player logs in on the web and opens the terminal. The tab has no stored ID, so the gateway mints `01CONNA`, core creates the consumer `session_<S>_01CONNA` from the arrival floor, and the `STREAM_OPENED` frame gives the ID to the tab, which stores it.
2. The player opens the scenes workspace in a second tab. That surface has its own key and no stored ID, so it gets `01CONNB` and the consumer `session_<S>_01CONNB`, which starts at now because the session has a live connection.
3. The player types `say hello` in the terminal tab. Both consumers match the location subject only where their filters say so; the terminal tab shows `You say, "hello"` every time.
4. The player reloads the terminal tab. The old stream ends, the tab sends `01CONNA` again, core reopens the same consumer, and only the events that the tab did not yet acknowledge arrive.
5. The player duplicates the terminal tab. The copy sends `01CONNA` while the first tab is live, core answers `SUBSCRIBE_CONNECTION_IN_USE`, the gateway mints `01CONNC`, and the copy stores it. Both tabs show every event.
6. The player connects by telnet to the same character. The gateway derives the telnet ID from the session ID. The telnet link drops for ten minutes; after the re-login the same ID reopens the same consumer, and the player sees what happened in those ten minutes, and nothing twice.
7. The player quits. The session ends, and core deletes every consumer whose name starts with `session_<S>_`.

## Risks

<!-- R1, R2. The outcome is tested, designed-out or accepted -->

| id | risk | outcome | evidence |
|---|---|---|---|
| R1 | A connection that is live across the upgrade loses the events of the restart window, because its new consumer starts at now | accepted | The operator saw choice C11 in the summary of the exploration; the window is one core restart, one time |
| R2 | A telnet socket that is dead but not yet detected keeps the derived ID live and acknowledges events into the dead socket | accepted | The events that a dead socket acknowledged are lost today as well; the operator saw the case in round 3. By C4 the re-login continues after the acknowledged position, and the derived consumer is deleted when the dead connection ends, so the next re-login shows nothing twice |
| R3 | Listing every consumer name of the stream at each session end is slow | designed-out | The list runs only at a session end, never in Subscribe; the count is the live connections plus those closed in the last hour (C7) |
| R4 | A client presents the connection ID of another session | designed-out | The consumer name holds the session ID that core authenticated, and F19 refuses an ID that is live; a foreign ID gives a new consumer inside the caller's own session |
| R6 | The consumer of a refused ID is deleted while its own tab is live, because the tab was duplicated; a later reload of that tab finds no consumer | designed-out | C6 gives the reloaded tab a consumer that starts at now, and the history load of F11 and F21 covers the rest |
| R5 | Idle consumers pile up | designed-out | C7: the idle time of 1 hour and the delete at session end; a reload reuses its consumer by C2 |

## Attack

<!-- The session attacks its own record. looked at names the rows and files that you read for the check. found is none, or ids of ## Objections -->

| check | looked at | found |
|---|---|---|
| premise | C1 to C7, N1 to N3; `internal/web/handler.go:404-460`, `internal/telnet/gateway_handler.go:660-680`, `internal/store/session_store.go:557-572` | O1, O2, O3 |
| old-data | C11, R1; `internal/eventbus/subscriber.go:38` | none |
| evidence | A1 to A4, R1 to R6, and the three rounds of answers; the reproduction test with two session IDs passed (20 and 20), with one session ID failed (10 and 10) | none |
| cells | C1 to C11 | none |
| undecided | Walkthrough steps 1 to 7, Parts, R1 to R6 | O2 |
| unasked | Parts and C9 | none |
| prior-art | P1 and both opened pages | none |
| contradiction | C4 against C7 and K2; C6 against F7 | none |

## Objections

<!-- O1, O2. What the attack found. A point that a builder can settle alone is no objection. against is a row id. The answer is fixed, refuted or accepted. shown is yes or no -->

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C4 | After a core restart the gateway subscribes again with its own ID while the old row can still exist. A rule that mints a new ID there changes the ID of a live client stream with no `STREAM_OPENED` frame | fixed | C4 now limits the rule to the first Subscribe of a stream; `internal/web/handler.go:425-431` sends the same ID on each later attempt | yes |
| O2 | C4 | A tab that reconnects before the gateway noticed its dead stream is refused its own ID and starts at now, so the scenes workspace misses the events of the gap | fixed | C4 now starts the new consumer after the position of the refused one; the operator chose this in round 3 | yes |
| O3 | C5 | After a refused telnet login the derived consumer keeps an old position, and the next login with the derived ID shows again what the random ID showed | fixed | C4 now marks the refused consumer as continued and deletes it when its connection ends, so the next login starts by C6 at the detach time | yes |

## Not yet specified

<!-- What is still open, as a list. None. when nothing is -->

None.
