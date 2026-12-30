// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package audit

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/holomush/holomush/internal/eventbus/consumer"
	"github.com/holomush/holomush/pkg/errutil"
)

// stubMsg is the minimal jetstream.Msg surface persist() reads:
// Headers, Subject, Data, Metadata. Ack/Nak/InProgress/etc. are not
// used on the validation-error path so they're no-ops.
type stubMsg struct {
	headers nats.Header
	subject string
	data    []byte
	meta    *jetstream.MsgMetadata
	metaErr error
}

func (s *stubMsg) Headers() nats.Header { return s.headers }
func (s *stubMsg) Subject() string      { return s.subject }
func (s *stubMsg) Data() []byte         { return s.data }
func (s *stubMsg) Reply() string        { return "" }
func (s *stubMsg) Metadata() (*jetstream.MsgMetadata, error) {
	return s.meta, s.metaErr
}
func (s *stubMsg) Ack() error                         { return nil }
func (s *stubMsg) AckSync() error                     { return nil }
func (s *stubMsg) DoubleAck(_ context.Context) error  { return nil }
func (s *stubMsg) Nak() error                         { return nil }
func (s *stubMsg) NakWithDelay(_ time.Duration) error { return nil }
func (s *stubMsg) InProgress() error                  { return nil }
func (s *stubMsg) Term() error                        { return nil }
func (s *stubMsg) TermWithReason(_ string) error      { return nil }

// validHeaders returns a minimally-valid header set for persist(); tests
// mutate one field at a time to exercise each validation branch.
func validHeaders(t *testing.T) nats.Header {
	t.Helper()
	h := nats.Header{}
	h.Set(headerMsgID, ulid.Make().String())
	h.Set(headerCodec, "identity")
	h.Set(headerEventType, "test.unit")
	h.Set(headerSchemaVersion, "1")
	h.Set(headerActorKind, defaultActorKind)
	h.Set(headerRendering,
		`{"category":"system","format":"narrative",`+
			`"display_target":"EVENT_CHANNEL_TERMINAL","source_plugin":"builtin",`+
			`"source_plugin_version":"host-test","label":""}`)
	return h
}

// newTestProjection constructs a projection with no pool/consumer. Safe
// only for tests that exit persist() before reaching pool.Exec (i.e.,
// any of the validation error branches).
func newTestProjection() *projection {
	return &projection{cfg: Config{}.Defaults()}
}

func TestPersistRejectsMissingRequiredHeaders(t *testing.T) {
	cases := []struct {
		name     string
		stripKey string
		wantCode string
	}{
		{"missing Nats-Msg-Id", headerMsgID, "AUDIT_MISSING_HEADER"},
		{"missing App-Codec", headerCodec, "AUDIT_MISSING_HEADER"},
		{"missing App-Event-Type", headerEventType, "AUDIT_MISSING_HEADER"},
		{"missing App-Schema-Version", headerSchemaVersion, "AUDIT_MISSING_HEADER"},
	}
	p := newTestProjection()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := validHeaders(t)
			h.Del(tc.stripKey)
			msg := &stubMsg{headers: h, subject: "events.main.test"}
			err := p.persist(msg)
			require.Error(t, err)
			errutil.AssertErrorCode(t, err, tc.wantCode)
		})
	}
}

func TestPersistRejectsMissingAppRenderingHeader(t *testing.T) {
	p := newTestProjection()
	h := validHeaders(t)
	// validHeaders now sets the rendering header; remove it for the negative case.
	h.Del(headerRendering)
	msg := &stubMsg{
		headers: h,
		subject: "events.main.character.01ABC",
		meta:    &jetstream.MsgMetadata{Sequence: jetstream.SequencePair{Stream: 1}},
	}
	err := p.persist(msg)
	require.Error(t, err)
	errutil.AssertErrorCode(t, err, "AUDIT_MISSING_HEADER")
	errutil.AssertErrorContext(t, err, "header", headerRendering)
}

func TestPersistRejectsMalformedSchemaVersion(t *testing.T) {
	p := newTestProjection()
	h := validHeaders(t)
	h.Set(headerSchemaVersion, "not-a-number")
	msg := &stubMsg{headers: h, subject: "events.main.test"}
	err := p.persist(msg)
	require.Error(t, err)
	errutil.AssertErrorCode(t, err, "AUDIT_BAD_SCHEMA_VERSION")
}

func TestPersistRejectsMalformedMsgID(t *testing.T) {
	p := newTestProjection()
	h := validHeaders(t)
	h.Set(headerMsgID, "not-a-ulid")
	// Metadata must parse BEFORE MsgID decode per current code order —
	// but persist decodes MsgID last, so a stub that returns valid
	// metadata is required. Provide a minimal one.
	msg := &stubMsg{
		headers: h,
		subject: "events.main.test",
		meta:    &jetstream.MsgMetadata{Sequence: jetstream.SequencePair{Stream: 1}},
	}
	err := p.persist(msg)
	require.Error(t, err)
	// persist() wraps decodeULIDString's AUDIT_BAD_ULID in AUDIT_BAD_MSG_ID;
	// errutil.AssertErrorCode surfaces the innermost code.
	errutil.AssertErrorCode(t, err, "AUDIT_BAD_ULID")
}

func TestPersistRejectsMalformedActorID(t *testing.T) {
	p := newTestProjection()
	h := validHeaders(t)
	h.Set(headerActorID, "not-a-ulid")
	msg := &stubMsg{
		headers: h,
		subject: "events.main.test",
		meta:    &jetstream.MsgMetadata{Sequence: jetstream.SequencePair{Stream: 1}},
	}
	err := p.persist(msg)
	require.Error(t, err)
	errutil.AssertErrorCode(t, err, "AUDIT_BAD_ACTOR_ID")
}

func TestPersistPropagatesMetadataError(t *testing.T) {
	p := newTestProjection()
	h := validHeaders(t)
	sentinel := errors.New("metadata broken")
	msg := &stubMsg{
		headers: h,
		subject: "events.main.test",
		metaErr: sentinel,
	}
	err := p.persist(msg)
	require.Error(t, err)
	errutil.AssertErrorCode(t, err, "AUDIT_METADATA_FAILED")
	require.ErrorIs(t, err, sentinel)
}

func TestDecodeULIDStringAcceptsValid(t *testing.T) {
	id := ulid.Make()
	bytes, err := decodeULIDString(id.String())
	require.NoError(t, err)
	require.Len(t, bytes, 16)
	require.Equal(t, id[:], bytes)
}

func TestDecodeULIDStringRejectsInvalid(t *testing.T) {
	_, err := decodeULIDString("not-a-ulid")
	require.Error(t, err)
	errutil.AssertErrorCode(t, err, "AUDIT_BAD_ULID")
}

// shortBackoffs is the per-call schedule this package's one retry-touching
// test passes so it does not pay the production schedule's wall time.
//
// It is an OPTION, not a swap of consumer.DefaultBackoffs. Mutating that
// exported var from here made a package-level constraint owned by
// internal/eventbus/consumer ("MUST NOT call t.Parallel()") binding on a
// second package that never restated it.
//
// The retry loop itself lives in internal/eventbus/consumer and is tested
// there (D-46). What remains in this package is the WRAP contract below —
// the part the relocation MUST NOT have changed.
var shortBackoffs = []time.Duration{1 * time.Millisecond, 2 * time.Millisecond}

// TestNewProjectionWrapSurfacesUnderlyingNATSError pins the observability
// contract: when CreateOrUpdateConsumer ultimately fails, the wrapped
// error MUST surface the underlying NATS error message via a structured
// `nats_err` field, not just the AUDIT_CONSUMER_CREATE_FAILED code.
// Without this, Ginkgo's Succeed() matcher and oops.Code() consumers
// see only the code and cannot diagnose the root cause (the original
// holomush-l015 failure observation lost the underlying error here).
func TestNewProjectionWrapSurfacesUnderlyingNATSError(t *testing.T) {
	// Use the retry helper directly with a permanent error to exercise
	// the wrap path. newProjection itself can't be reached without a
	// real jetstream.JetStream impl; the wrap shape is the only thing
	// under test here.
	permanent := errors.New("nats: no stream matches subject")
	_, retryErr := consumer.CreateWithRetry(context.Background(), func(_ context.Context) (jetstream.Consumer, error) {
		return nil, permanent
	}, consumer.WithBackoffs(shortBackoffs...))
	require.Error(t, retryErr)

	// Apply the same wrap newProjection applies.
	wrapped := wrapConsumerCreateError(retryErr, "EVENTS", "host_audit_projection")

	errutil.AssertErrorCode(t, wrapped, "AUDIT_CONSUMER_CREATE_FAILED")
	require.ErrorContains(t, wrapped, "no stream matches subject",
		"wrapped error chain MUST contain the underlying NATS message")
	errutil.AssertErrorContext(t, wrapped, "nats_err", permanent.Error())
}

// drainPoll is one scripted awaitDrained poll: the consumer and stream Info
// results.
type drainPoll struct {
	c    *jetstream.ConsumerInfo
	cErr error
	s    *jetstream.StreamInfo
	sErr error
}

// drainScript replays one drainPoll per Info call and repeats the last one.
type drainScript struct {
	polls         []drainPoll
	consumerCalls int
	streamCalls   int
}

func (d *drainScript) poll(i int) drainPoll { return d.polls[min(i, len(d.polls)-1)] }

type drainJS struct {
	jetstream.JetStream
	script *drainScript
}

func (j drainJS) Stream(context.Context, string) (jetstream.Stream, error) {
	return drainStream{script: j.script}, nil
}

type drainStream struct {
	jetstream.Stream
	script *drainScript
}

func (s drainStream) Info(context.Context, ...jetstream.StreamInfoOpt) (*jetstream.StreamInfo, error) {
	p := s.script.poll(s.script.streamCalls)
	s.script.streamCalls++
	return p.s, p.sErr
}

type drainConsumer struct {
	jetstream.Consumer
	script *drainScript
}

func (c drainConsumer) Info(context.Context) (*jetstream.ConsumerInfo, error) {
	p := c.script.poll(c.script.consumerCalls)
	c.script.consumerCalls++
	return p.c, p.cErr
}

// fatalRecorder is an AwaitT that records the Fatalf message.
type fatalRecorder struct{ msg string }

func (*fatalRecorder) Helper() {}

func (r *fatalRecorder) Fatalf(format string, args ...any) { r.msg = fmt.Sprintf(format, args...) }

func TestAwaitDrainedTimeoutReportsLastConsistentSnapshotAndInfoErrors(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ackPending := func(floor uint64) *jetstream.ConsumerInfo {
			return &jetstream.ConsumerInfo{NumAckPending: 2, AckFloor: jetstream.SequenceInfo{Stream: floor}}
		}
		stream := &jetstream.StreamInfo{State: jetstream.StreamState{LastSeq: 5}}
		script := &drainScript{polls: []drainPoll{
			{c: ackPending(3), s: stream},
			{cErr: errors.New("consumer info down"), s: stream},
			{c: ackPending(4), sErr: errors.New("stream info down")},
		}}
		p := &projection{js: drainJS{script: script}, consumer: drainConsumer{script: script}}
		rec := &fatalRecorder{}

		p.awaitDrained(rec, 3*AwaitPollInterval)

		require.Equal(t, 3, script.consumerCalls, "the timeout allows exactly three polls")
		assert.Contains(t, rec.msg, "ack_floor=3 last_seq=5",
			"the snapshot comes from the last poll in which both Info calls succeeded")
		assert.Contains(t, rec.msg, "(2 polls had an info error; last: stream info down)")
	})
}

func TestAwaitDrainedWaitsForAckFloorAndOutstandingAcks(t *testing.T) {
	t.Parallel()
	info := func(floor, lastSeq uint64, ackPending int) drainPoll {
		return drainPoll{
			c: &jetstream.ConsumerInfo{NumAckPending: ackPending, AckFloor: jetstream.SequenceInfo{Stream: floor}},
			s: &jetstream.StreamInfo{State: jetstream.StreamState{LastSeq: lastSeq}},
		}
	}
	tests := []struct {
		name      string
		polls     []drainPoll
		wantPolls int
	}{
		{
			// JetStream raises NumPending after the PubAck, so a consumer can
			// report 0/0 for a message that it has not delivered yet.
			name:      "keeps waiting when pending counts are zero but the published message is not acked",
			polls:     []drainPoll{info(0, 1, 0), info(0, 1, 0), info(1, 1, 0)},
			wantPolls: 3,
		},
		{
			name:      "returns on the first poll when a resumed consumer already acked the last message",
			polls:     []drainPoll{info(1, 1, 0)},
			wantPolls: 1,
		},
		{
			name:      "keeps waiting while an ack is outstanding",
			polls:     []drainPoll{info(1, 1, 1), info(1, 1, 0)},
			wantPolls: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				script := &drainScript{polls: tt.polls}
				p := &projection{js: drainJS{script: script}, consumer: drainConsumer{script: script}}
				rec := &fatalRecorder{}

				p.awaitDrained(rec, 10*AwaitPollInterval)

				assert.Empty(t, rec.msg)
				assert.Equal(t, tt.wantPolls, script.consumerCalls)
			})
		})
	}
}
