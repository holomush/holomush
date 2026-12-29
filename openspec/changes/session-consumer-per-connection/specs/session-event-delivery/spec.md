# Spec Delta

## Purpose

This capability states how the events of a game session reach each client connection of that session. It covers the consumer of each connection, the resume after a reconnect, the start position of a new consumer, and the removal of consumers.

## ADDED Requirements

### Requirement: Each connection receives every matching event

While two or more connections are open on one game session, the event bus SHALL deliver every event that matches the filters of a connection to that connection. This is invariant INV-EVENTBUS-31 of `docs/architecture/invariants.yaml`.

#### Scenario: Two connections with the same filters

- **WHEN** two connections with different connection IDs open a stream on one session with the same filter, and 20 events are published on that subject
- **THEN** each of the two streams delivers all 20 events

#### Scenario: Two connections with different filters

- **WHEN** two streams with different connection IDs are open on one session, each with its own filter, and events are published on both subjects
- **THEN** each stream delivers every event of its own subject and no event of the other subject

### Requirement: A reopened connection resumes its position

When a stream opens with a connection ID whose consumer exists, the event bus SHALL continue after the last event that this connection acknowledged, and it MUST NOT change the start policy of that consumer.

#### Scenario: Reconnect of one connection

- **WHEN** a connection acknowledges 3 events and closes its stream, 2 more events are published, and the same connection ID opens a stream again
- **THEN** the new stream delivers the 2 later events and none of the 3 earlier ones

#### Scenario: The other connection is not affected

- **WHEN** one of two connections on a session closes and reopens its stream
- **THEN** the stream of the other connection delivers every event that was published in that time

### Requirement: A live connection ID is not taken over

If a Subscribe presents a reassignable connection ID that a live connection holds, then core SHALL register the new stream under a new connection ID, and it SHALL start the new consumer at the first event after the acknowledged position of the consumer of the presented ID. Core MUST NOT change or remove the live connection.

#### Scenario: A duplicated browser tab

- **WHEN** a connection is live, it acknowledged 3 of 5 published events, and a second Subscribe presents the same connection ID as reassignable
- **THEN** the second stream gets a different connection ID in its first control frame, it delivers the 2 events after the acknowledged position, and the first stream stays open

#### Scenario: The presented ID is not reassignable

- **WHEN** a Subscribe presents a connection ID that a live connection holds, and the request does not mark the ID as reassignable
- **THEN** core ends the stream with an error and registers no connection

#### Scenario: The presented ID has no consumer

- **WHEN** core assigns a new connection ID, and no consumer exists for the presented ID in this session
- **THEN** the new consumer starts at the start time of a new consumer

### Requirement: A new consumer starts at a bounded position

When a stream opens with a connection ID that has no consumer, core SHALL start the consumer at a time that is not before the scope floor of the session: the detach time for a session that was detached, the current time for a session that has another live connection, and the scope floor in each other case.

#### Scenario: First connection of a session

- **WHEN** the first connection of a session that was never detached opens a stream
- **THEN** the consumer starts at the scope floor, as it did before this change

#### Scenario: Second connection of a session

- **WHEN** a session has a live connection, events were published after the scope floor, and a second connection with a new connection ID opens a stream
- **THEN** the second stream delivers none of the earlier events and delivers each event that is published after it opened

#### Scenario: Return to a detached session

- **WHEN** a session is detached, events are published after the detach time, and a connection with a new connection ID opens a stream
- **THEN** the stream delivers the events from the detach time on, and no event before the scope floor

### Requirement: Core reports the connection ID in effect

When a Subscribe request carries a connection ID, core SHALL send a control frame with the connection ID in effect as the first frame of the stream. The gateways MUST use only that connection ID in a Disconnect request and in the stream-opened frame for the client.

#### Scenario: The ID was accepted

- **WHEN** a Subscribe presents a connection ID that no live connection holds
- **THEN** the first frame of the stream is a connection-assigned control frame with the presented ID

#### Scenario: The stream ends before the assignment

- **WHEN** a web stream that presented a client connection ID ends before the gateway received the connection-assigned frame
- **THEN** the gateway sends no Disconnect request with the presented ID

### Requirement: Clients present a stable connection ID

When a web client opens an event stream, it SHALL present the connection ID that this browser tab last received for the same session and surface. When the telnet gateway opens its first stream for a session, it SHALL present a connection ID that is derived from the session ID.

#### Scenario: Reload of a web tab

- **WHEN** a tab received a connection ID in a stream-opened frame, and the tab opens the event stream of the same session and surface again
- **THEN** the request carries that connection ID

#### Scenario: Terminal and workspace in one tab

- **WHEN** one tab holds a terminal stream and a workspace stream of the same session
- **THEN** each of the two surfaces keeps and presents its own connection ID

#### Scenario: Telnet reconnect

- **WHEN** the telnet gateway opens its first stream for a session two times
- **THEN** both Subscribe requests carry the same connection ID, and both mark it as reassignable

#### Scenario: Telnet resubscribe on one socket

- **WHEN** the core stream of a telnet client breaks, and the gateway subscribes again on the same socket
- **THEN** the request carries the connection ID that core assigned, and it does not mark the ID as reassignable

### Requirement: Session consumers are removed

When a session row is deleted, core SHALL delete every consumer of that session. The event bus SHALL create each session consumer with the configured idle expiry, which is 1 hour by default.

#### Scenario: A session ends

- **WHEN** two sessions each have two consumers, and the row of the first session is deleted
- **THEN** no consumer of the first session exists, and both consumers of the second session exist

#### Scenario: Idle expiry setting

- **WHEN** the event bus opens a session consumer with no explicit setting
- **THEN** the inactive threshold of the consumer is 1 hour

#### Scenario: A live connection at the end of a session

- **WHEN** a session row is deleted while a connection of that session has an open stream
- **THEN** core keeps the consumer of that connection until its stream ends, and deletes it then

#### Scenario: A consumer deletion fails

- **WHEN** the session row is deleted, and the deletion of a consumer fails
- **THEN** the deletion of the session row still succeeds, and core logs the failure
