# session-event-delivery Specification

## Purpose

This capability states how the events of a game session reach each client connection of that session. It covers the consumer of each connection, the resume after a reconnect, the start position of a new consumer, and the removal of consumers.

## Requirements

### Requirement: Each connection receives every matching event

While two or more connections are open on one game session, the event bus SHALL deliver every event that matches the filters of a connection to that connection. This is invariant INV-EVENTBUS-31 of `docs/architecture/invariants.yaml`.

#### Scenario: Two connections with the same filters

- **WHEN** two connections with different resume keys open a stream on one session with the same filter, and 20 events are published on that subject
- **THEN** each of the two streams delivers all 20 events

#### Scenario: Two connections with different filters

- **WHEN** two streams with different resume keys are open on one session, each with its own filter, and events are published on both subjects
- **THEN** each stream delivers every event of its own subject and no event of the other subject

#### Scenario: Two tabs through core

- **WHEN** two Subscribe streams with different connection IDs and no resume key are open on one session, and an event is published for that session
- **THEN** each of the two Subscribe streams delivers the event

### Requirement: A reopened connection resumes its position

When a stream opens with a resume key whose consumer exists, and no continuation record names that key at the acknowledged position of the consumer, the event bus SHALL continue after the last event that this consumer acknowledged, and it MUST NOT change the start policy of that consumer.

#### Scenario: Reconnect of one connection

- **WHEN** a connection acknowledges 3 events and closes its stream, 2 more events are published, and a stream opens again with the same resume key
- **THEN** the new stream delivers the 2 later events and none of the 3 earlier ones

#### Scenario: The other connection is not affected

- **WHEN** one of two connections on a session closes and reopens its stream
- **THEN** the stream of the other connection delivers every event that was published in that time

### Requirement: A live resume key is not shared

If a Subscribe presents a resume key that a registered connection of the same session holds, then core SHALL register the new stream under a new resume key, and it SHALL start the new consumer at the first event after the acknowledged position of the consumer of the presented key. Core MUST NOT change or remove the connection that holds the presented key.

#### Scenario: A duplicated browser tab

- **WHEN** a connection is registered with a resume key, its consumer acknowledged 3 of 5 published events, and a second Subscribe presents the same resume key
- **THEN** the second stream reports a different resume key, it delivers the 2 events after the acknowledged position, and the first stream still delivers each later event after the second stream ends

#### Scenario: The acknowledged position is zero

- **WHEN** core assigns a new resume key, and the acknowledged position of the consumer of the presented key is zero
- **THEN** the new consumer starts at the first event of the stream

#### Scenario: The presented key has no consumer

- **WHEN** core assigns a new resume key, and no consumer exists for the presented key in this session
- **THEN** the new consumer starts by the rule for a new consumer

#### Scenario: The same key in another session

- **WHEN** two sessions each register a connection with the same resume key
- **THEN** both registrations succeed, and each keeps the presented key

#### Scenario: An invalid resume key

- **WHEN** a Subscribe presents a resume key that is not a canonical ULID, such as a ULID in lowercase letters
- **THEN** core ends the stream with the code `SUBSCRIBE_INVALID_CONNECTION`, registers no connection and opens no consumer

### Requirement: A new consumer starts after the furthest reader of its session

When a stream opens with a resume key that has no consumer and continues no other key, the event bus SHALL start the consumer at the first event after the furthest acknowledged position of the other consumers of that session. If the session has no other consumer, the consumer SHALL start at the scope floor of the session, as before this change. Core MUST NOT deliver an event before the scope floor.

#### Scenario: First connection of a session

- **WHEN** the first connection of a session opens a stream, and the session has no consumer
- **THEN** the consumer starts by time at the scope floor

#### Scenario: Second connection of a session

- **WHEN** a session has a consumer that acknowledged 5 events, and a connection with a new resume key opens a stream with the same filter
- **THEN** the new stream delivers none of the 5 events and delivers each later event

#### Scenario: Return with a new key

- **WHEN** the only connection of a session acknowledged 3 events and closed, 2 events are published, and a connection with a new resume key opens a stream
- **THEN** the new stream delivers the 2 later events

#### Scenario: A consumer from before the upgrade

- **WHEN** a session has a consumer named `session_<sessionID>` that acknowledged 3 events, 2 events are published, and a connection with a resume key opens a stream
- **THEN** the new stream delivers the 2 later events

#### Scenario: An open without a resume key

- **WHEN** a stream opens without a resume key
- **THEN** the consumer is named `session_<sessionID>` and starts as before this change

### Requirement: A continued consumer is not replayed

When core continues a new consumer from the consumer of a presented key, the event bus SHALL record that key and its acknowledged position on the new consumer, and it MUST NOT change the presented consumer. When a stream later opens with a key that a record names at an unchanged position, the event bus SHALL replace its consumer by one that starts after the furthest acknowledged position of the session.

#### Scenario: Return after a crash

- **WHEN** a consumer K is continued by a consumer R, R acknowledges 4 later events, both streams close, and a stream opens again with the key of K
- **THEN** the new stream delivers none of the 4 events that R acknowledged

#### Scenario: The holder of the key was live

- **WHEN** a consumer K is continued by a consumer R, the stream of K acknowledges 2 later events and closes, 1 event is published, and a stream opens again with the key of K
- **THEN** the new stream resumes the consumer K and delivers only the 1 later event

#### Scenario: The continuing consumer is behind

- **WHEN** a consumer K acknowledged 5 events and is continued by a consumer R that acknowledges nothing, both streams close, and a stream opens again with the key of K
- **THEN** the new stream delivers none of the 5 events

#### Scenario: The continuing consumer is gone

- **WHEN** a consumer K acknowledged 5 events and is continued by a consumer R, the consumer R is removed, and a stream opens again with the key of K
- **THEN** the new stream resumes the consumer K and delivers none of the 5 events

#### Scenario: A filter change keeps the record

- **WHEN** a consumer K is continued by a consumer R, the stream of R changes its filters and acknowledges 2 later events, both streams close, and a stream opens again with the key of K
- **THEN** the new stream delivers none of the 2 events that R acknowledged

#### Scenario: The presented consumer is not changed

- **WHEN** a consumer K is continued by a consumer R
- **THEN** the configuration of the consumer K is the same as before

### Requirement: Core reports the resume key in effect

When a Subscribe request carries a connection ID, core SHALL send a control frame with the resume key in effect before any event frame. When the request presents no resume key, the key in effect SHALL be the connection ID. The web gateway SHALL forward that frame to the client.

#### Scenario: The key was accepted

- **WHEN** a Subscribe presents a resume key that no registered connection of the session holds
- **THEN** the stream sends a resume-key control frame with the presented key before its first event frame

#### Scenario: No key was presented

- **WHEN** a Subscribe carries a connection ID and no resume key
- **THEN** the resume-key control frame carries the connection ID

#### Scenario: The web gateway forwards the key

- **WHEN** core sends a resume-key control frame on the Subscribe stream of a web client
- **THEN** the client stream carries a resume-key control frame with the same key

### Requirement: Clients present a stable resume key

When a web client opens an event stream, it SHALL present the resume key that this browser tab last received for the same session and surface. When the telnet gateway subscribes for a session, it SHALL present a resume key that is derived from the session ID.

#### Scenario: Reload of a web tab

- **WHEN** a tab received a resume key on the terminal stream, and the page loads again
- **THEN** the stream request of the terminal carries that resume key

#### Scenario: Terminal and workspace in one tab

- **WHEN** one tab holds a terminal stream and a workspace stream of the same session
- **THEN** each of the two surfaces keeps and presents its own resume key

#### Scenario: The end of one session in a tab with two

- **WHEN** a browser tab holds a terminal key for one session and a workspace key for another session, and the first session ends
- **THEN** the tab no longer holds the terminal key, and it still holds the workspace key of the other session

#### Scenario: A resume key that is not a ULID

- **WHEN** a web client presents a resume key that is not a canonical ULID
- **THEN** the web gateway sends a Subscribe request without a resume key

#### Scenario: Telnet subscribes two times

- **WHEN** the telnet gateway subscribes two times for one session
- **THEN** both Subscribe requests carry the same resume key and different connection IDs

### Requirement: Session consumers are removed

When the session store deletes a session row, core SHALL delete every consumer of that session that no registered connection reads. When a Subscribe stream ends and its session no longer exists, core SHALL delete the consumer of that stream. The event bus SHALL create each session consumer with the configured idle expiry, which is 1 hour by default.

#### Scenario: A session ends

- **WHEN** two sessions each have two consumers and no registered connection, and the session store deletes the row of the first session
- **THEN** no consumer of the first session exists, and both consumers of the second session exist

#### Scenario: A live connection at the end of a session

- **WHEN** the session store deletes a session row while a connection of that session has an open stream
- **THEN** core keeps the consumer of that connection until its stream ends, and deletes it then

#### Scenario: Idle expiry default

- **WHEN** the event bus opens a session consumer with no explicit setting
- **THEN** the inactive threshold of the consumer is 1 hour

#### Scenario: Idle expiry setting

- **WHEN** the event bus is configured with an idle expiry of 7 minutes and opens a session consumer
- **THEN** the inactive threshold of the consumer is 7 minutes

#### Scenario: A stream without a connection ID

- **WHEN** a Subscribe stream with no connection ID ends, and its session row no longer exists
- **THEN** core deletes the consumer `session_<sessionID>`

#### Scenario: A consumer deletion fails

- **WHEN** the session store deletes a session row, and the deletion of one of its two consumers fails
- **THEN** the deletion of the session row still succeeds, core deletes the other consumer, and core logs the session ID and the failure

#### Scenario: A connection row without a resume key

- **WHEN** the session store deletes a session that has one connection row without a resume key and one with a key
- **THEN** the deletion succeeds, and core keeps only the consumer of that one key

### Requirement: A session has a consumer limit

A session SHALL have at most `event_bus.session_consumer_limit` consumers with a resume key. An open that creates a consumer at the limit SHALL first delete the idle consumer that was active longest ago. A consumer is idle when no registered connection holds its resume key and no pull request waits on it. With no idle consumer, the open SHALL fail with the code `EVENTBUS_SESSION_CONSUMER_LIMIT`. A reopen SHALL delete no consumer.

#### Scenario: An idle consumer makes room

- **WHEN** the limit is 3, a session has three idle consumers, only the first one delivered an event after all three existed, and a stream opens with a new resume key
- **THEN** the second consumer no longer exists, and the other three consumers exist

#### Scenario: A registered connection holds each key

- **WHEN** the limit is 2, a registered connection holds the key of each of the two consumers of a session, and a stream opens with a new resume key
- **THEN** the open fails with the code `EVENTBUS_SESSION_CONSUMER_LIMIT`, both consumers exist, and no consumer of the new key exists

#### Scenario: A live key with no waiting pull request

- **WHEN** the limit is 2, a session has two consumers with no waiting pull request, a registered connection holds the key of the first one, and a stream opens with a new resume key
- **THEN** the first consumer exists, the second one no longer exists, and the consumer of the new key exists

#### Scenario: The lookup of the live keys fails

- **WHEN** the limit is 1, a session has one idle consumer, the lookup of the registered connections fails, and a stream opens with a new resume key
- **THEN** the open fails with the code `EVENTBUS_SESSION_CONSUMER_FAILED`, the consumer exists, and no consumer of the new key exists

#### Scenario: The consumer without a resume key

- **WHEN** the limit is 1, a session has the consumer `session_<sessionID>`, and two streams open one after the other, each with a new resume key
- **THEN** both opens succeed, the consumer of the first key no longer exists, and the consumer `session_<sessionID>` exists

#### Scenario: A reopen at the limit

- **WHEN** the limit is 2, a session has two idle consumers, and a stream opens with the resume key of the second one
- **THEN** both consumers exist, and the creation time of the first one is unchanged

#### Scenario: A reopen whose consumer another open deleted

- **WHEN** the limit is 1, a stream opens with the resume key of an idle consumer, and another open deletes that consumer and creates its own before the first open writes
- **THEN** the first open fails with `EVENTBUS_SESSION_CONSUMER_LIMIT`, and the consumer of its resume key does not exist

#### Scenario: A stream whose consumer is deleted

- **WHEN** a stream reads a consumer, and that consumer is deleted
- **THEN** the next read of the stream fails with `EVENTBUS_SESSION_CONSUMER_GONE`

#### Scenario: Another session at the limit

- **WHEN** the limit is 1, another session has one idle consumer, and a stream opens with a new resume key on a session with no consumer
- **THEN** the consumer of the other session exists

#### Scenario: Opens at the same time

- **WHEN** the limit is 1, and another open creates a consumer on the session while an open with a new resume key creates its own
- **THEN** that open fails with the code `EVENTBUS_SESSION_CONSUMER_LIMIT`, and its consumer no longer exists

#### Scenario: The caller cancels after the creation

- **WHEN** the limit is 1, another open creates a consumer on the session while an open with a new resume key creates its own, and the caller of that open cancels its context
- **THEN** that open fails with the code `EVENTBUS_SESSION_CONSUMER_LIMIT`, and its consumer no longer exists

#### Scenario: The creation returns an error

- **WHEN** the creation of a consumer returns an error after the server applied it
- **THEN** the open fails with the code `EVENTBUS_SESSION_CONSUMER_FAILED`, and the consumer no longer exists

#### Scenario: Limit default and setting

- **WHEN** the event bus configuration gives no consumer limit
- **THEN** the limit is 16, and a configured limit of 1 makes the second open with a new key fail while a registered connection holds the first key
