// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package eventbus_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/holomush/holomush/internal/eventbus"
	"github.com/holomush/holomush/pkg/errutil"
)

// consumerExists reports whether the consumer of the resume key exists on
// the session of m.
func consumerExists(t *testing.T, m *multiConn, sessionID, resumeKey string) bool {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), multiConnDeadline)
	defer cancel()
	_, err := m.embedded.JS.Consumer(ctx, eventbus.StreamName, "session_"+sessionID+"_"+resumeKey)
	if errors.Is(err, jetstream.ErrConsumerNotFound) {
		return false
	}
	require.NoError(t, err)
	return true
}

func TestDeleteSessionConsumersRemovesEveryConsumerOfThatSessionOnly(t *testing.T) {
	m := newMultiConn(t)
	otherSession := freshSessionID()
	keys := []string{freshSessionID(), freshSessionID()}
	otherKeys := []string{freshSessionID(), freshSessionID()}
	for i := range keys {
		require.NoError(t, m.open(eventbus.WithResumeKey(keys[i])).Close())
		require.NoError(t, m.openWith(otherSession, []eventbus.Subject{multiConnSubject}, time.Time{},
			eventbus.WithResumeKey(otherKeys[i])).Close())
	}
	require.NoError(t, m.open().Close())

	require.NoError(t, m.embedded.Bus.DeleteSessionConsumers(context.Background(), m.sessionID, keys[:1]))

	assert.True(t, consumerExists(t, m, m.sessionID, keys[0]), "the consumer of a kept resume key must stay")
	assert.False(t, consumerExists(t, m, m.sessionID, keys[1]))
	_, err := m.embedded.JS.Consumer(context.Background(), eventbus.StreamName, "session_"+m.sessionID)
	assert.ErrorIs(t, err, jetstream.ErrConsumerNotFound, "the consumer without a resume key must go")
	assert.True(t, consumerExists(t, m, otherSession, otherKeys[0]), "the consumers of another session must stay")
	assert.True(t, consumerExists(t, m, otherSession, otherKeys[1]), "the consumers of another session must stay")
}

func TestDeleteSessionConsumerIgnoresAConsumerThatIsGone(t *testing.T) {
	m := newMultiConn(t)
	key := freshSessionID()
	require.NoError(t, m.open(eventbus.WithResumeKey(key)).Close())

	require.NoError(t, m.embedded.Bus.DeleteSessionConsumer(context.Background(), m.sessionID, key))
	assert.False(t, consumerExists(t, m, m.sessionID, key))

	assert.NoError(t, m.embedded.Bus.DeleteSessionConsumer(context.Background(), m.sessionID, key),
		"a consumer that is gone already is not an error")
}

// failingRemover is a SessionConsumerRemover whose deletions fail.
type failingRemover struct {
	err         error
	sessionID   string
	keepKeys    []string
	deleteCalls int
}

func (f *failingRemover) DeleteSessionConsumer(context.Context, string, string) error { return f.err }

func (f *failingRemover) DeleteSessionConsumers(_ context.Context, sessionID string, keep []string) error {
	f.deleteCalls++
	f.sessionID, f.keepKeys = sessionID, keep
	return f.err
}

func TestSessionDeleteHookLogsAFailureAndReturns(t *testing.T) {
	var logged bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	remover := &failingRemover{err: errors.New("broker is away")}
	// A cancelled request context must not stop the deletion.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	eventbus.SessionDeleteHook(remover)(ctx, "01SESSION", []string{"01KEEP"})

	assert.Equal(t, 1, remover.deleteCalls)
	assert.Equal(t, "01SESSION", remover.sessionID)
	assert.Equal(t, []string{"01KEEP"}, remover.keepKeys)
	assert.Contains(t, logged.String(), "session_id=01SESSION")
	assert.Contains(t, logged.String(), "broker is away")
}

// limitedConn returns a multiConn whose subscriber allows limit consumers
// for each session.
func limitedConn(t *testing.T, limit int) *multiConn {
	t.Helper()
	m := newMultiConn(t)
	m.sub = m.embedded.Bus.Subscriber(eventbus.WithSessionConsumerLimit(limit))
	return m
}

func TestOpenAtTheConsumerLimitDeletesTheIdleConsumerThatWasActiveLongestAgo(t *testing.T) {
	m := limitedConn(t, 3)
	keys := []string{freshSessionID(), freshSessionID(), freshSessionID(), freshSessionID()}
	// The first consumer never delivers an event, so its creation is its
	// last activity. The second one delivers an event after that.
	require.NoError(t, m.open(eventbus.WithResumeKey(keys[0])).Close())
	second := m.open(eventbus.WithResumeKey(keys[1]))
	third := m.open(eventbus.WithResumeKey(keys[2]))
	m.publish(multiConnSubject, 1)
	m.take(second, 1)
	m.take(third, 1)
	require.NoError(t, second.Close())

	m.open(eventbus.WithResumeKey(keys[3]))

	assert.False(t, consumerExists(t, m, m.sessionID, keys[0]), "the idle consumer that was active longest ago must go")
	assert.True(t, consumerExists(t, m, m.sessionID, keys[1]), "one deletion makes room, so the other idle consumer must stay")
	assert.True(t, consumerExists(t, m, m.sessionID, keys[2]))
	assert.True(t, consumerExists(t, m, m.sessionID, keys[3]))
}

func TestOpenAtTheConsumerLimitFailsWhenAStreamReadsEachConsumer(t *testing.T) {
	m := limitedConn(t, 2)
	keys := []string{freshSessionID(), freshSessionID()}
	m.open(eventbus.WithResumeKey(keys[0]))
	m.open(eventbus.WithResumeKey(keys[1]))
	newKey := freshSessionID()

	_, err := m.sub.OpenSession(context.Background(), m.sessionID, testIdentity(),
		[]eventbus.Subject{multiConnSubject}, time.Time{}, eventbus.WithResumeKey(newKey))

	errutil.AssertErrorCode(t, err, "EVENTBUS_SESSION_CONSUMER_LIMIT")
	assert.True(t, consumerExists(t, m, m.sessionID, keys[0]), "a consumer with a reader must stay")
	assert.True(t, consumerExists(t, m, m.sessionID, keys[1]), "a consumer with a reader must stay")
	assert.False(t, consumerExists(t, m, m.sessionID, newKey))
}

func TestOpenAtTheConsumerLimitReopensAnExistingConsumer(t *testing.T) {
	m := limitedConn(t, 2)
	keys := []string{freshSessionID(), freshSessionID()}
	require.NoError(t, m.open(eventbus.WithResumeKey(keys[0])).Close())
	require.NoError(t, m.open(eventbus.WithResumeKey(keys[1])).Close())

	m.open(eventbus.WithResumeKey(keys[0]))

	assert.True(t, consumerExists(t, m, m.sessionID, keys[1]), "a reopen creates no consumer, so it must delete none")
}

func TestOpenAtTheConsumerLimitKeepsTheConsumersOfAnotherSession(t *testing.T) {
	m := limitedConn(t, 1)
	otherSession, otherKey := freshSessionID(), freshSessionID()
	require.NoError(t, m.openWith(otherSession, []eventbus.Subject{multiConnSubject}, time.Time{},
		eventbus.WithResumeKey(otherKey)).Close())

	m.open(eventbus.WithResumeKey(freshSessionID()))

	assert.True(t, consumerExists(t, m, otherSession, otherKey))
}

func TestOpenDeletesItsNewConsumerWhenOtherOpensPutTheSessionOverTheLimit(t *testing.T) {
	m := limitedConn(t, 2)
	// Three opens that run at the same time each see room, and each one
	// creates its consumer. A subscriber with the default limit creates
	// that state here.
	unlimited := m.embedded.Bus.Subscriber()
	keys := []string{freshSessionID(), freshSessionID(), freshSessionID()}
	for _, key := range keys {
		stream, err := unlimited.OpenSession(context.Background(), m.sessionID, testIdentity(),
			[]eventbus.Subject{multiConnSubject}, time.Time{}, eventbus.WithResumeKey(key))
		require.NoError(t, err)
		t.Cleanup(func() { _ = stream.Close() })
	}

	err := eventbus.ConfirmWithinLimitForTest(context.Background(), m.sub, m.sessionID, keys[2])

	errutil.AssertErrorCode(t, err, "EVENTBUS_SESSION_CONSUMER_LIMIT")
	assert.False(t, consumerExists(t, m, m.sessionID, keys[2]), "the open over the limit must delete its own consumer")
	assert.True(t, consumerExists(t, m, m.sessionID, keys[0]))
	assert.True(t, consumerExists(t, m, m.sessionID, keys[1]))
}

func TestOpenKeepsItsNewConsumerWhenTheSessionIsAtTheLimit(t *testing.T) {
	m := limitedConn(t, 2)
	keys := []string{freshSessionID(), freshSessionID()}
	m.open(eventbus.WithResumeKey(keys[0]))
	m.open(eventbus.WithResumeKey(keys[1]))

	require.NoError(t, eventbus.ConfirmWithinLimitForTest(context.Background(), m.sub, m.sessionID, keys[1]))

	assert.True(t, consumerExists(t, m, m.sessionID, keys[1]))
}

func TestOpenDeletesItsNewConsumerOverTheLimitWhenItsCallerIsGone(t *testing.T) {
	m := limitedConn(t, 1)
	unlimited := m.embedded.Bus.Subscriber()
	keys := []string{freshSessionID(), freshSessionID()}
	for _, key := range keys {
		stream, err := unlimited.OpenSession(context.Background(), m.sessionID, testIdentity(),
			[]eventbus.Subject{multiConnSubject}, time.Time{}, eventbus.WithResumeKey(key))
		require.NoError(t, err)
		t.Cleanup(func() { _ = stream.Close() })
	}
	// A client that cancels its call right after the creation must not
	// leave the consumer behind.
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	err := eventbus.ConfirmWithinLimitForTest(cancelled, m.sub, m.sessionID, keys[1])

	errutil.AssertErrorCode(t, err, "EVENTBUS_SESSION_CONSUMER_LIMIT")
	assert.False(t, consumerExists(t, m, m.sessionID, keys[1]))
	assert.True(t, consumerExists(t, m, m.sessionID, keys[0]))
}
