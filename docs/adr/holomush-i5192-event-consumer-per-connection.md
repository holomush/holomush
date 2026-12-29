<!-- SPDX-License-Identifier: Apache-2.0 -->
<!-- Copyright 2026 HoloMUSH Contributors -->

# One durable event consumer for each connection of a session

**Date:** 2026-12-29
**Status:** Accepted
**Decision:** holomush-i5192
**Deciders:** HoloMUSH Contributors
**Amends:** holomush-ghpx (the statement that Subscribe creates one durable consumer for each session), holomush-85exr (a re-Subscribe now presents a resume key, and core reopens the consumer of that key)

## Context

Subscribe created one durable JetStream pull consumer for each session, named `session_<sessionID>`. A session can have more than one connection: two browser tabs, or a terminal and a workspace pane. JetStream gives each message of a pull consumer to only one of its readers. With two connections on one session, each event reached only one of them. GitHub issue 5192 shows the result: a workspace in a second tab took events away from the terminal stream.

The two-tier privacy enforcement of `holomush-ghpx-filter-at-delivery-and-nats-source-of-truth.md` does not change. Its rule that an existing consumer keeps its start policy also holds. This record changes only how many consumers a session has.

## Decision

Each connection of a session reads its own durable consumer. The consumer name is `session_<sessionID>_<resumeKey>`. A stream that presents no resume key keeps the name `session_<sessionID>`.

### How a reconnect resumes

The resume key is a ULID that the client keeps. The connection ID stays a fresh value for each stream.

- A stream that presents the key of an earlier stream reopens that consumer. JetStream kept its acknowledged position, so delivery goes on after the last acknowledged event.
- The web client stores one key for each session and surface in sessionStorage, so a reload of a tab resumes. The telnet gateway derives its key from the session ID.
- Two registered connections of one session never hold the same key. A unique index on `session_connections (session_id, resume_key)` detects a duplicate, for example from a duplicated browser tab. Core then assigns a new key to the second stream. The new consumer starts after the acknowledged position of the presented one, and records which key it continues.
- Core reports the key in effect in a `CONTROL_SIGNAL_RESUME_KEY` frame before any event.
- A new consumer of a session that has other consumers starts after the furthest acknowledged position among them. A session with no consumer starts by the time rule of the privacy floor.

### How a consumer is removed

1. Idle expiry. JetStream removes a consumer that no stream reads for `event_bus.session_consumer_idle_expiry`. The default is one hour, and the value stays below the stream retention.
2. The end of a stream whose session is gone. The Subscribe handler removes its connection row, and then reads the session. If the session does not exist, it deletes its own consumer.
3. The deletion of a session row. The session store deletes the session and its connection rows in one transaction. It then calls a hook. The hook deletes each consumer of the session that no registered connection reads.

### How the number of consumers is bounded

One session has at most `event_bus.session_consumer_limit` consumers with a resume key. The default is 16. The consumer `session_<sessionID>` is outside the limit. At the limit, an open that creates a consumer first deletes an idle one, the one that was active longest ago. An idle consumer has no waiting pull request, and no registered connection holds its resume key. The count of waiting pull requests alone is not enough, because it is zero for a live stream between two pull requests. If no consumer is idle, the open fails with `EVENTBUS_SESSION_CONSUMER_LIMIT`. Without the limit, one client can create a consumer with each Subscribe. An open also counts the consumers after it created one. If opens at the same time put the session over the limit, each of them deletes its own consumer and fails.

## Consequences

- Each connection receives every event that matches its filters. INV-EVENTBUS-31 states this, and `internal/eventbus/subscriber_multiconn_test.go` proves it.
- A session has as many consumers as it has connections, plus the ones that wait for their idle expiry. Each open with a resume key lists the consumer names of the stream once.
- A consumer whose key another stream continued is stale. If its holder comes back, it starts as a new consumer after the furthest reader of the session.
- A session row that a cascade from `player_sessions` deletes runs no hook. Idle expiry removes its consumers, and a live stream deletes its own consumer at its end.
