// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package eventbus_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/samber/oops"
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
	ctxErr      error
}

func (f *failingRemover) DeleteSessionConsumer(context.Context, string, string) error { return f.err }

func (f *failingRemover) DeleteSessionConsumers(ctx context.Context, sessionID string, keep []string) error {
	f.deleteCalls++
	f.ctxErr = ctx.Err()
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
	assert.NoError(t, remover.ctxErr, "the deletion must run on a context that is not cancelled")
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

// liveKeys returns a lookup that reports keys as the resume keys of the
// registered connections of the session.
func liveKeys(keys ...string) eventbus.SessionOpenOption {
	return eventbus.WithLiveKeys(func(context.Context) ([]string, error) { return keys, nil })
}

func TestOpenAtTheConsumerLimitDeletesTheIdleConsumerThatWasActiveLongestAgo(t *testing.T) {
	m := limitedConn(t, 3)
	keys := []string{freshSessionID(), freshSessionID(), freshSessionID(), freshSessionID()}
	// The first consumer has the lowest name and the earliest creation, and
	// it is the only one that delivers an event after all three exist. So
	// the second one was active longest ago.
	first := m.open(eventbus.WithResumeKey(keys[0]))
	require.NoError(t, m.open(eventbus.WithResumeKey(keys[1])).Close())
	require.NoError(t, m.open(eventbus.WithResumeKey(keys[2])).Close())
	m.publish(multiConnSubject, 1)
	m.take(first, 1)
	require.NoError(t, first.Close())

	m.open(eventbus.WithResumeKey(keys[3]), liveKeys())

	assert.False(t, consumerExists(t, m, m.sessionID, keys[1]), "the idle consumer that was active longest ago must go")
	assert.True(t, consumerExists(t, m, m.sessionID, keys[0]), "a delivery is activity, so the first consumer must stay")
	assert.True(t, consumerExists(t, m, m.sessionID, keys[2]), "one deletion makes room, so the other idle consumer must stay")
	assert.True(t, consumerExists(t, m, m.sessionID, keys[3]))
}

func TestOpenAtTheConsumerLimitFailsWhenARegisteredConnectionHoldsEachKey(t *testing.T) {
	m := limitedConn(t, 2)
	keys := []string{freshSessionID(), freshSessionID()}
	m.open(eventbus.WithResumeKey(keys[0]))
	m.open(eventbus.WithResumeKey(keys[1]))
	newKey := freshSessionID()

	_, err := m.sub.OpenSession(context.Background(), m.sessionID, testIdentity(),
		[]eventbus.Subject{multiConnSubject}, time.Time{}, eventbus.WithResumeKey(newKey), liveKeys(keys...))

	errutil.AssertErrorCode(t, err, "EVENTBUS_SESSION_CONSUMER_LIMIT")
	assert.True(t, consumerExists(t, m, m.sessionID, keys[0]), "a consumer with a reader must stay")
	assert.True(t, consumerExists(t, m, m.sessionID, keys[1]), "a consumer with a reader must stay")
	assert.False(t, consumerExists(t, m, m.sessionID, newKey))
}

func TestOpenAtTheConsumerLimitKeepsAConsumerWithNoWaitingPullWhoseKeyIsLive(t *testing.T) {
	m := limitedConn(t, 2)
	keys := []string{freshSessionID(), freshSessionID()}
	// Neither consumer has a waiting pull request. That is also the state
	// of a live stream between two pull requests.
	require.NoError(t, m.open(eventbus.WithResumeKey(keys[0])).Close())
	require.NoError(t, m.open(eventbus.WithResumeKey(keys[1])).Close())
	newKey := freshSessionID()

	m.open(eventbus.WithResumeKey(newKey), liveKeys(keys[0]))

	assert.True(t, consumerExists(t, m, m.sessionID, keys[0]),
		"the key of a registered connection must stay, although it was active longest ago")
	assert.False(t, consumerExists(t, m, m.sessionID, keys[1]))
	assert.True(t, consumerExists(t, m, m.sessionID, newKey))
}

func TestOpenAtTheConsumerLimitFailsWhenTheLookupOfLiveKeysFails(t *testing.T) {
	m := limitedConn(t, 1)
	key, newKey := freshSessionID(), freshSessionID()
	require.NoError(t, m.open(eventbus.WithResumeKey(key)).Close())
	// The session store puts its own code on a failed lookup.
	lookupErr := oops.Code("CONNECTION_LIST_FAILED").Errorf("the session store is away")

	_, err := m.sub.OpenSession(context.Background(), m.sessionID, testIdentity(),
		[]eventbus.Subject{multiConnSubject}, time.Time{}, eventbus.WithResumeKey(newKey),
		eventbus.WithLiveKeys(func(context.Context) ([]string, error) { return nil, lookupErr }))

	oopsErr, ok := oops.AsOops(err)
	require.True(t, ok)
	assert.Equal(t, "EVENTBUS_SESSION_CONSUMER_FAILED", oopsErr.Code())
	assert.True(t, consumerExists(t, m, m.sessionID, key), "an open that cannot tell which keys are live must delete none")
	assert.False(t, consumerExists(t, m, m.sessionID, newKey))
}

func TestOpenAtTheConsumerLimitReopensAnExistingConsumer(t *testing.T) {
	m := limitedConn(t, 2)
	keys := []string{freshSessionID(), freshSessionID()}
	require.NoError(t, m.open(eventbus.WithResumeKey(keys[0])).Close())
	require.NoError(t, m.open(eventbus.WithResumeKey(keys[1])).Close())
	created := m.consumerInfo(keys[0]).Created

	m.open(eventbus.WithResumeKey(keys[1]), liveKeys())

	assert.Equal(t, created, m.consumerInfo(keys[0]).Created,
		"a reopen creates no consumer, so it must delete none, and none must be made again")
	assert.True(t, consumerExists(t, m, m.sessionID, keys[1]))
}

func TestOpenAtTheConsumerLimitLeavesTheConsumerWithoutAResumeKeyOutOfTheCount(t *testing.T) {
	m := limitedConn(t, 1)
	require.NoError(t, m.open().Close())
	keys := []string{freshSessionID(), freshSessionID()}

	require.NoError(t, m.open(eventbus.WithResumeKey(keys[0]), liveKeys()).Close())

	assert.True(t, consumerExists(t, m, m.sessionID, keys[0]), "the consumer without a resume key takes no place")

	m.open(eventbus.WithResumeKey(keys[1]), liveKeys())

	assert.False(t, consumerExists(t, m, m.sessionID, keys[0]))
	assert.True(t, consumerExists(t, m, m.sessionID, keys[1]))
	assert.Equal(t, "session_"+m.sessionID, m.consumerInfo("").Name,
		"an open at the limit must not delete the consumer without a resume key")
}

// racingJetStream is a JetStream that runs afterCreate after it created a
// consumer. A test uses afterCreate for what another open does at the same
// time.
type racingJetStream struct {
	jetstream.JetStream
	afterCreate func(ctx context.Context) error
}

func (r *racingJetStream) CreateOrUpdateConsumer(
	ctx context.Context, stream string, cfg jetstream.ConsumerConfig,
) (jetstream.Consumer, error) {
	cons, err := r.JetStream.CreateOrUpdateConsumer(ctx, stream, cfg)
	if err != nil {
		return nil, err
	}
	if afterErr := r.afterCreate(ctx); afterErr != nil {
		return nil, afterErr
	}
	return cons, nil
}

func TestOpenSessionDeletesTheConsumerItCreated(t *testing.T) {
	replyLost := errors.New("the reply did not arrive")
	tests := []struct {
		name     string
		after    func(m *multiConn, otherKey string, cancel context.CancelFunc) error
		wantCode string
	}{
		{
			name: "another open put the session over the limit",
			after: func(m *multiConn, otherKey string, _ context.CancelFunc) error {
				return m.createConsumer(otherKey)
			},
			wantCode: "EVENTBUS_SESSION_CONSUMER_LIMIT",
		},
		{
			name: "the caller cancelled after another open put the session over the limit",
			after: func(m *multiConn, otherKey string, cancel context.CancelFunc) error {
				cancel()
				return m.createConsumer(otherKey)
			},
			wantCode: "EVENTBUS_SESSION_CONSUMER_LIMIT",
		},
		{
			name:     "the creation returned an error after the server applied it",
			after:    func(*multiConn, string, context.CancelFunc) error { return replyLost },
			wantCode: "EVENTBUS_SESSION_CONSUMER_FAILED",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newMultiConn(t)
			key, otherKey := freshSessionID(), freshSessionID()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			sub := eventbus.NewJetStreamSubscriber(&racingJetStream{
				JetStream:   m.embedded.JS,
				afterCreate: func(context.Context) error { return tt.after(m, otherKey, cancel) },
			}, eventbus.WithSessionConsumerLimit(1))

			_, err := sub.OpenSession(ctx, m.sessionID, testIdentity(),
				[]eventbus.Subject{multiConnSubject}, time.Time{}, eventbus.WithResumeKey(key))

			errutil.AssertErrorCode(t, err, tt.wantCode)
			assert.False(t, consumerExists(t, m, m.sessionID, key), "the open must delete the consumer it created")
		})
	}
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

// deletedUnderJetStream is a JetStream that runs before once, ahead of the
// first write of a consumer. A test uses before for what another open does
// between the list of the consumers and that write.
type deletedUnderJetStream struct {
	jetstream.JetStream
	before sync.Once
	run    func()
}

func (d *deletedUnderJetStream) CreateOrUpdateConsumer(
	ctx context.Context, stream string, cfg jetstream.ConsumerConfig,
) (jetstream.Consumer, error) {
	d.before.Do(d.run)
	return d.JetStream.CreateOrUpdateConsumer(ctx, stream, cfg)
}

func (d *deletedUnderJetStream) UpdateConsumer(
	ctx context.Context, stream string, cfg jetstream.ConsumerConfig,
) (jetstream.Consumer, error) {
	d.before.Do(d.run)
	return d.JetStream.UpdateConsumer(ctx, stream, cfg)
}

func TestReopenChecksTheLimitAgainWhenAnotherOpenDeletedItsConsumer(t *testing.T) {
	m := newMultiConn(t)
	key, otherKey := freshSessionID(), freshSessionID()
	require.NoError(t, m.open(eventbus.WithResumeKey(key)).Close())
	// Another open at the limit takes the consumer of key for an idle one
	// after this reopen listed it: it deletes that consumer and creates its
	// own.
	sub := eventbus.NewJetStreamSubscriber(&deletedUnderJetStream{
		JetStream: m.embedded.JS,
		run: func() {
			require.NoError(t, m.embedded.JS.DeleteConsumer(context.Background(), eventbus.StreamName, m.consumerName(key)))
			require.NoError(t, m.createConsumer(otherKey))
		},
	}, eventbus.WithSessionConsumerLimit(1))

	_, err := sub.OpenSession(context.Background(), m.sessionID, testIdentity(),
		[]eventbus.Subject{multiConnSubject}, time.Time{}, eventbus.WithResumeKey(key), liveKeys(otherKey))

	errutil.AssertErrorCode(t, err, "EVENTBUS_SESSION_CONSUMER_LIMIT")
	assert.False(t, consumerExists(t, m, m.sessionID, key), "a reopen must not create its consumer again past the limit")
	assert.True(t, consumerExists(t, m, m.sessionID, otherKey))
}

func TestNextFailsWhenTheConsumerOfTheStreamIsDeleted(t *testing.T) {
	m := newMultiConn(t)
	key := freshSessionID()
	stream := m.open(eventbus.WithResumeKey(key))
	// The server answers only a waiting pull request when its consumer is
	// deleted, so the pull request of the stream must wait first.
	require.Eventually(t, func() bool { return m.consumerInfo(key).NumWaiting > 0 },
		multiConnDeadline, 10*time.Millisecond, "the stream must hold a pull request")
	require.NoError(t, m.embedded.JS.DeleteConsumer(context.Background(), eventbus.StreamName, m.consumerName(key)))
	ctx, cancel := context.WithTimeout(context.Background(), multiConnDeadline)
	defer cancel()

	_, err := stream.Next(ctx)

	errutil.AssertErrorCode(t, err, "EVENTBUS_SESSION_CONSUMER_GONE")
}

func TestOpenAtTheConsumerLimitKeepsAConsumerWithAWaitingPullRequest(t *testing.T) {
	m := limitedConn(t, 1)
	key, newKey := freshSessionID(), freshSessionID()
	m.open(eventbus.WithResumeKey(key))
	require.Eventually(t, func() bool { return m.consumerInfo(key).NumWaiting > 0 },
		multiConnDeadline, 10*time.Millisecond, "the stream must hold a pull request")

	// The open has no lookup of live keys, so the waiting pull request
	// alone must keep the consumer.
	_, err := m.sub.OpenSession(context.Background(), m.sessionID, testIdentity(),
		[]eventbus.Subject{multiConnSubject}, time.Time{}, eventbus.WithResumeKey(newKey))

	errutil.AssertErrorCode(t, err, "EVENTBUS_SESSION_CONSUMER_LIMIT")
	assert.True(t, consumerExists(t, m, m.sessionID, key))
}

func TestSetFiltersFailsWhenTheConsumerOfTheStreamIsDeleted(t *testing.T) {
	m := newMultiConn(t)
	key := freshSessionID()
	stream := m.open(eventbus.WithResumeKey(key))
	ctx, cancel := context.WithTimeout(context.Background(), multiConnDeadline)
	defer cancel()
	require.NoError(t, m.embedded.JS.DeleteConsumer(ctx, eventbus.StreamName, m.consumerName(key)))

	err := stream.SetFilters(ctx, []eventbus.Subject{multiConnSubject, multiConnOtherSubject})

	errutil.AssertErrorCode(t, err, "EVENTBUS_SESSION_CONSUMER_GONE")
	assert.False(t, consumerExists(t, m, m.sessionID, key), "SetFilters must not create the consumer again")
	_, nextErr := stream.Next(ctx)
	errutil.AssertErrorCode(t, nextErr, "EVENTBUS_SESSION_CONSUMER_GONE")
}

func TestOpenSessionRejectsOpenOptionsThatNameNoConsumer(t *testing.T) {
	tests := []struct {
		name string
		opts []eventbus.SessionOpenOption
	}{
		{"a resume key that is not a canonical ULID", []eventbus.SessionOpenOption{eventbus.WithResumeKey("a_b")}},
		{"a continuation with no resume key", []eventbus.SessionOpenOption{eventbus.ContinuingFrom(freshSessionID())}},
		{"a continuation from a key that is not a canonical ULID", []eventbus.SessionOpenOption{
			eventbus.WithResumeKey(freshSessionID()), eventbus.ContinuingFrom("a_b"),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newMultiConn(t)

			_, err := m.sub.OpenSession(context.Background(), m.sessionID, testIdentity(),
				[]eventbus.Subject{multiConnSubject}, time.Time{}, tt.opts...)

			errutil.AssertErrorCode(t, err, "EVENTBUS_SESSION_OPEN_INVALID")
		})
	}
}
