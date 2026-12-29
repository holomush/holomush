# Spec Delta

## Purpose

This capability states how the events of a game session reach each client connection of that session. It covers the consumer of each connection, the resume after a reconnect, the start position of a new consumer, and the removal of consumers.

## ADDED Requirements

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

When a stream opens with a resume key whose consumer exists and is not marked as continued, the event bus SHALL continue after the last event that this consumer acknowledged, and it MUST NOT change the start policy of that consumer.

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

- **WHEN** a Subscribe presents a resume key that is not a canonical ULID
- **THEN** core ends the stream with the code `SUBSCRIBE_INVALID_CONNECTION` and registers no connection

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

When core continues a new consumer from the consumer of a presented key, the event bus SHALL mark the presented consumer with its acknowledged position. When a stream later opens with a key whose consumer holds that mark at an unchanged acknowledged position, the event bus SHALL delete that consumer and start a new one by the rule for a new consumer.

#### Scenario: Return after a crash

- **WHEN** a consumer K is continued by a consumer R, R acknowledges 4 later events, both streams close, and a stream opens again with the key of K
- **THEN** the new stream delivers none of the 4 events that R acknowledged

#### Scenario: The holder of the key was live

- **WHEN** a consumer K is continued by a consumer R, the stream of K acknowledges 2 later events and closes, 1 event is published, and a stream opens again with the key of K
- **THEN** the new stream resumes the consumer K and delivers only the 1 later event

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

#### Scenario: A resume key that is not a ULID

- **WHEN** a web client presents a resume key that is not a canonical ULID
- **THEN** the web gateway sends a Subscribe request without a resume key

#### Scenario: Telnet subscribes two times

- **WHEN** the telnet gateway subscribes two times for one session
- **THEN** both Subscribe requests carry the same resume key and different connection IDs

### Requirement: Session consumers are removed

When a session row is deleted, core SHALL delete every consumer of that session that no registered connection reads. When a Subscribe stream ends and its session no longer exists, core SHALL delete the consumer of that stream. The event bus SHALL create each session consumer with the configured idle expiry, which is 1 hour by default.

#### Scenario: A session ends

- **WHEN** two sessions each have two consumers and no registered connection, and the row of the first session is deleted
- **THEN** no consumer of the first session exists, and both consumers of the second session exist

#### Scenario: A live connection at the end of a session

- **WHEN** a session row is deleted while a connection of that session has an open stream
- **THEN** core keeps the consumer of that connection until its stream ends, and deletes it then

#### Scenario: Idle expiry default

- **WHEN** the event bus opens a session consumer with no explicit setting
- **THEN** the inactive threshold of the consumer is 1 hour

#### Scenario: Idle expiry setting

- **WHEN** the event bus is configured with an idle expiry of 7 minutes and opens a session consumer
- **THEN** the inactive threshold of the consumer is 7 minutes

#### Scenario: A consumer deletion fails

- **WHEN** the session row is deleted, and the deletion of a consumer fails
- **THEN** the deletion of the session row still succeeds, and core logs the session ID and the failure
