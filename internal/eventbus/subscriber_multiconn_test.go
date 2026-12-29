// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package eventbus_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/holomush/holomush/internal/eventbus"
	"github.com/holomush/holomush/internal/eventbus/eventbustest"
)

const (
	multiConnSubject      = eventbus.Subject("events.main.location.loc1")
	multiConnOtherSubject = eventbus.Subject("events.main.location.loc2")
	multiConnDeadline     = 10 * time.Second
)

// multiConn is one embedded bus with one session, for the tests of several
// connections on that session.
type multiConn struct {
	t         *testing.T
	embedded  *eventbustest.Embedded
	pub       eventbus.Publisher
	sub       eventbus.Subscriber
	sessionID string
	published int
}

func newMultiConn(t *testing.T) *multiConn {
	t.Helper()
	embedded := eventbustest.New(t)
	return &multiConn{
		t:         t,
		embedded:  embedded,
		pub:       embedded.Bus.Publisher(),
		sub:       embedded.Bus.Subscriber(),
		sessionID: freshSessionID(),
	}
}

// open opens a stream on the session with the main subject and a zero floor.
func (m *multiConn) open(opts ...eventbus.SessionOpenOption) eventbus.SessionStream {
	m.t.Helper()
	return m.openWith(m.sessionID, []eventbus.Subject{multiConnSubject}, time.Time{}, opts...)
}

func (m *multiConn) openWith(
	sessionID string, filters []eventbus.Subject, minFloor time.Time, opts ...eventbus.SessionOpenOption,
) eventbus.SessionStream {
	m.t.Helper()
	stream, err := m.sub.OpenSession(context.Background(), sessionID, testIdentity(), filters, minFloor, opts...)
	require.NoError(m.t, err)
	m.t.Cleanup(func() { _ = stream.Close() })
	return stream
}

// publish publishes n events on the subject and returns their payloads. Each
// payload is unique in the test.
func (m *multiConn) publish(subject eventbus.Subject, n int) []string {
	m.t.Helper()
	payloads := make([]string, 0, n)
	for range n {
		payload := fmt.Sprintf("e%d", m.published)
		m.published++
		payloads = append(payloads, payload)
		require.NoError(m.t, m.pub.Publish(context.Background(), newTestEnvelope(subject, []byte(payload))))
	}
	return payloads
}

// take reads n deliveries from the stream, acknowledges each one and waits
// for the server to record it, and returns the payloads in arrival order.
func (m *multiConn) take(stream eventbus.SessionStream, n int) []string {
	m.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), multiConnDeadline)
	defer cancel()
	got := make([]string, 0, n)
	for range n {
		d, err := stream.Next(ctx)
		require.NoError(m.t, err, "the stream delivered %d of %d events: %v", len(got), n, got)
		require.NoError(m.t, eventbus.AckSyncForTest(ctx, d))
		got = append(got, string(d.Event().Payload))
	}
	return got
}

// createConsumer creates the consumer of the resume key on the session
// without the event bus, as an open of another process does.
func (m *multiConn) createConsumer(resumeKey string) error {
	ctx, cancel := context.WithTimeout(context.Background(), multiConnDeadline)
	defer cancel()
	_, err := m.embedded.JS.CreateOrUpdateConsumer(ctx, eventbus.StreamName, jetstream.ConsumerConfig{
		Durable:        m.consumerName(resumeKey),
		AckPolicy:      jetstream.AckExplicitPolicy,
		FilterSubjects: []string{string(multiConnSubject)},
	})
	return err
}

func (m *multiConn) consumerName(resumeKey string) string {
	if resumeKey == "" {
		return "session_" + m.sessionID
	}
	return "session_" + m.sessionID + "_" + resumeKey
}

func (m *multiConn) consumerInfo(resumeKey string) *jetstream.ConsumerInfo {
	m.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), multiConnDeadline)
	defer cancel()
	cons, err := m.embedded.JS.Consumer(ctx, eventbus.StreamName, m.consumerName(resumeKey))
	require.NoError(m.t, err)
	info, err := cons.Info(ctx)
	require.NoError(m.t, err)
	return info
}

// Verifies: INV-EVENTBUS-31
func TestTwoConnectionsOnOneSessionBothSeeEveryEvent(t *testing.T) {
	t.Run("the same filter", func(t *testing.T) {
		m := newMultiConn(t)
		first := m.open(eventbus.WithResumeKey(freshSessionID()))
		second := m.open(eventbus.WithResumeKey(freshSessionID()))

		want := m.publish(multiConnSubject, 20)

		assert.Equal(t, want, m.take(first, 20), "the first connection must receive every event")
		assert.Equal(t, want, m.take(second, 20), "the second connection must receive every event")
	})

	t.Run("different filters", func(t *testing.T) {
		m := newMultiConn(t)
		first := m.open(eventbus.WithResumeKey(freshSessionID()))
		second := m.openWith(m.sessionID, []eventbus.Subject{multiConnOtherSubject}, time.Time{},
			eventbus.WithResumeKey(freshSessionID()))

		wantFirst := make([]string, 0, 5)
		wantSecond := make([]string, 0, 5)
		for range 5 {
			wantFirst = append(wantFirst, m.publish(multiConnSubject, 1)...)
			wantSecond = append(wantSecond, m.publish(multiConnOtherSubject, 1)...)
		}

		assert.Equal(t, wantFirst, m.take(first, 5))
		assert.Equal(t, wantSecond, m.take(second, 5))
	})
}

func TestReopenedConnectionResumesAfterItsLastAckedEvent(t *testing.T) {
	m := newMultiConn(t)
	key := freshSessionID()
	reopened := m.open(eventbus.WithResumeKey(key))
	other := m.open(eventbus.WithResumeKey(freshSessionID()))

	early := m.publish(multiConnSubject, 3)
	require.Equal(t, early, m.take(reopened, 3))
	require.NoError(t, reopened.Close())
	late := m.publish(multiConnSubject, 2)

	again := m.open(eventbus.WithResumeKey(key))

	assert.Equal(t, late, m.take(again, 2), "the reopened connection must continue after its last acknowledged event")
	assert.Equal(t, append(early, late...), m.take(other, 5), "the other connection must receive every event")
}

func TestContinuingConsumerStartsAfterTheAckedPositionOfTheNamedKey(t *testing.T) {
	m := newMultiConn(t)
	presented := freshSessionID()
	holder := m.open(eventbus.WithResumeKey(presented))
	all := m.publish(multiConnSubject, 5)
	require.Equal(t, all[:3], m.take(holder, 3))

	continuing := m.open(eventbus.WithResumeKey(freshSessionID()), eventbus.ContinuingFrom(presented))

	assert.Equal(t, all[3:], m.take(continuing, 2))
}

func TestContinuingConsumerStartsAtSequenceOneForAnAckedPositionOfZero(t *testing.T) {
	m := newMultiConn(t)
	presented := freshSessionID()
	m.open(eventbus.WithResumeKey(presented))
	all := m.publish(multiConnSubject, 2)

	// A floor in the future gives nothing by the time rule, so the two events
	// can come only from the start at sequence 1.
	continuing := m.openWith(m.sessionID, []eventbus.Subject{multiConnSubject}, time.Now().Add(time.Hour),
		eventbus.WithResumeKey(freshSessionID()), eventbus.ContinuingFrom(presented))

	assert.Equal(t, all, m.take(continuing, 2))
}

func TestContinuingConsumerStartsAsANewConsumerWhenTheNamedKeyHasNone(t *testing.T) {
	m := newMultiConn(t)
	other := m.open(eventbus.WithResumeKey(freshSessionID()))
	early := m.publish(multiConnSubject, 2)
	require.Equal(t, early, m.take(other, 2))

	continuing := m.open(eventbus.WithResumeKey(freshSessionID()), eventbus.ContinuingFrom(freshSessionID()))
	late := m.publish(multiConnSubject, 1)

	assert.Equal(t, late, m.take(continuing, 1), "the consumer must start after the furthest reader of the session")
}

func TestContinuingConsumerLeavesTheConfigOfTheNamedConsumerUnchanged(t *testing.T) {
	m := newMultiConn(t)
	presented := freshSessionID()
	holder := m.open(eventbus.WithResumeKey(presented))
	require.Len(t, m.take(holder, len(m.publish(multiConnSubject, 2))), 2)
	before := m.consumerInfo(presented).Config

	m.open(eventbus.WithResumeKey(freshSessionID()), eventbus.ContinuingFrom(presented))

	assert.Equal(t, before, m.consumerInfo(presented).Config)
}

func TestNewConsumerStartsAfterTheFurthestReaderOfItsSession(t *testing.T) {
	t.Run("a second connection", func(t *testing.T) {
		m := newMultiConn(t)
		first := m.open(eventbus.WithResumeKey(freshSessionID()))
		require.Len(t, m.take(first, len(m.publish(multiConnSubject, 5))), 5)

		second := m.open(eventbus.WithResumeKey(freshSessionID()))
		late := m.publish(multiConnSubject, 1)

		assert.Equal(t, late, m.take(second, 1))
	})

	t.Run("a return with a new key", func(t *testing.T) {
		m := newMultiConn(t)
		first := m.open(eventbus.WithResumeKey(freshSessionID()))
		require.Len(t, m.take(first, len(m.publish(multiConnSubject, 3))), 3)
		require.NoError(t, first.Close())
		late := m.publish(multiConnSubject, 2)

		second := m.open(eventbus.WithResumeKey(freshSessionID()))

		assert.Equal(t, late, m.take(second, 2))
	})

	t.Run("a consumer without a resume key", func(t *testing.T) {
		m := newMultiConn(t)
		first := m.open()
		require.Len(t, m.take(first, len(m.publish(multiConnSubject, 3))), 3)
		require.NoError(t, first.Close())
		late := m.publish(multiConnSubject, 2)

		second := m.open(eventbus.WithResumeKey(freshSessionID()))

		assert.Equal(t, late, m.take(second, 2))
	})

	t.Run("a session with no other consumer", func(t *testing.T) {
		m := newMultiConn(t)
		key := freshSessionID()
		floor := time.Now().Add(-time.Minute)
		all := m.publish(multiConnSubject, 2)

		only := m.openWith(m.sessionID, []eventbus.Subject{multiConnSubject}, floor, eventbus.WithResumeKey(key))

		assert.Equal(t, all, m.take(only, 2))
		assert.Equal(t, jetstream.DeliverByStartTimePolicy, m.consumerInfo(key).Config.DeliverPolicy)
	})

	t.Run("the consumers of another session do not count", func(t *testing.T) {
		m := newMultiConn(t)
		otherSession := m.openWith(freshSessionID(), []eventbus.Subject{multiConnSubject}, time.Time{},
			eventbus.WithResumeKey(freshSessionID()))
		all := m.publish(multiConnSubject, 3)
		require.Equal(t, all, m.take(otherSession, 3))

		mine := m.open(eventbus.WithResumeKey(freshSessionID()))

		assert.Equal(t, all, m.take(mine, 3))
	})
}

func TestOpenWithoutAResumeKeyKeepsTheSessionConsumerNameAndItsStart(t *testing.T) {
	m := newMultiConn(t)
	keyed := m.open(eventbus.WithResumeKey(freshSessionID()))
	all := m.publish(multiConnSubject, 3)
	require.Equal(t, all, m.take(keyed, 3))

	plain := m.open()

	assert.Equal(t, "session_"+m.sessionID, m.consumerInfo("").Name)
	assert.Equal(t, all, m.take(plain, 3),
		"an open without a resume key starts as before, not after the furthest reader of the session")
}

func TestContinuedConsumerIsReplacedWhenItsAckedPositionIsUnchanged(t *testing.T) {
	m := newMultiConn(t)
	presented := freshSessionID()
	holder := m.open(eventbus.WithResumeKey(presented))
	require.Len(t, m.take(holder, len(m.publish(multiConnSubject, 2))), 2)
	require.NoError(t, holder.Close())
	continuing := m.open(eventbus.WithResumeKey(freshSessionID()), eventbus.ContinuingFrom(presented))
	require.Len(t, m.take(continuing, len(m.publish(multiConnSubject, 4))), 4)
	require.NoError(t, continuing.Close())

	again := m.open(eventbus.WithResumeKey(presented))
	late := m.publish(multiConnSubject, 1)

	assert.Equal(t, late, m.take(again, 1), "the returned key must not replay what the continuing consumer acknowledged")
}

func TestContinuedConsumerIsResumedWhenItsHolderWasLive(t *testing.T) {
	m := newMultiConn(t)
	presented := freshSessionID()
	holder := m.open(eventbus.WithResumeKey(presented))
	require.Len(t, m.take(holder, len(m.publish(multiConnSubject, 1))), 1)
	continuing := m.openWith(m.sessionID, []eventbus.Subject{multiConnOtherSubject}, time.Time{},
		eventbus.WithResumeKey(freshSessionID()), eventbus.ContinuingFrom(presented))
	// The holder acknowledges one more event, so its position moves past the record.
	require.Len(t, m.take(holder, len(m.publish(multiConnSubject, 1))), 1)
	require.NoError(t, holder.Close())
	missed := m.publish(multiConnSubject, 1)
	// The continuing consumer goes further than the event that the holder missed.
	require.Len(t, m.take(continuing, len(m.publish(multiConnOtherSubject, 1))), 1)

	again := m.open(eventbus.WithResumeKey(presented))

	assert.Equal(t, missed, m.take(again, 1), "a key whose holder was live must resume at its own position")
}

func TestContinuedConsumerIsNotReplayedWhenTheContinuingConsumerIsBehind(t *testing.T) {
	m := newMultiConn(t)
	presented := freshSessionID()
	holder := m.open(eventbus.WithResumeKey(presented))
	require.Len(t, m.take(holder, len(m.publish(multiConnSubject, 5))), 5)
	require.NoError(t, holder.Close())
	continuing := m.open(eventbus.WithResumeKey(freshSessionID()), eventbus.ContinuingFrom(presented))
	require.NoError(t, continuing.Close())

	again := m.open(eventbus.WithResumeKey(presented))
	late := m.publish(multiConnSubject, 1)

	assert.Equal(t, late, m.take(again, 1))
}

func TestContinuedConsumerIsResumedWhenTheContinuingConsumerIsGone(t *testing.T) {
	m := newMultiConn(t)
	presented := freshSessionID()
	continuingKey := freshSessionID()
	holder := m.open(eventbus.WithResumeKey(presented))
	require.Len(t, m.take(holder, len(m.publish(multiConnSubject, 5))), 5)
	require.NoError(t, holder.Close())
	continuing := m.open(eventbus.WithResumeKey(continuingKey), eventbus.ContinuingFrom(presented))
	require.NoError(t, continuing.Close())
	ctx, cancel := context.WithTimeout(context.Background(), multiConnDeadline)
	defer cancel()
	require.NoError(t, m.embedded.JS.DeleteConsumer(ctx, eventbus.StreamName, m.consumerName(continuingKey)))
	created := m.consumerInfo(presented).Created

	again := m.open(eventbus.WithResumeKey(presented))
	late := m.publish(multiConnSubject, 1)

	assert.Equal(t, late, m.take(again, 1))
	assert.Equal(t, created, m.consumerInfo(presented).Created, "the open must resume the consumer, not replace it")
}

func TestContinuedConsumerIsReplacedAfterAFilterChangeOfTheContinuingConsumer(t *testing.T) {
	m := newMultiConn(t)
	presented := freshSessionID()
	holder := m.open(eventbus.WithResumeKey(presented))
	require.Len(t, m.take(holder, len(m.publish(multiConnSubject, 2))), 2)
	require.NoError(t, holder.Close())
	continuing := m.open(eventbus.WithResumeKey(freshSessionID()), eventbus.ContinuingFrom(presented))
	require.NoError(t, continuing.SetFilters(context.Background(),
		[]eventbus.Subject{multiConnSubject, multiConnOtherSubject}))
	require.Len(t, m.take(continuing, len(m.publish(multiConnSubject, 2))), 2)
	require.NoError(t, continuing.Close())

	again := m.open(eventbus.WithResumeKey(presented))
	late := m.publish(multiConnSubject, 1)

	assert.Equal(t, late, m.take(again, 1), "a filter change must keep the record of the continuation")
}
