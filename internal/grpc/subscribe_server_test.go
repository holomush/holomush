// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package grpc

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/samber/oops"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/metadata"

	"github.com/holomush/holomush/internal/core"
	"github.com/holomush/holomush/internal/eventbus"
	"github.com/holomush/holomush/internal/session"
	"github.com/holomush/holomush/internal/ulidgen"
	corev1 "github.com/holomush/holomush/pkg/proto/holomush/core/v1"
)

// concurrentSubscribeStream is a thread-safe variant of fakeSubscribeStream
// for tests that run Subscribe() in a goroutine concurrently with polling.
type concurrentSubscribeStream struct {
	mu   sync.Mutex
	ctx  context.Context //nolint:containedctx // test stub
	sent []*corev1.SubscribeResponse
	err  error
}

func (c *concurrentSubscribeStream) Context() context.Context       { return c.ctx }
func (c *concurrentSubscribeStream) SendHeader(_ metadata.MD) error { return nil }
func (c *concurrentSubscribeStream) SetHeader(_ metadata.MD) error  { return nil }
func (c *concurrentSubscribeStream) SetTrailer(_ metadata.MD)       {}
func (c *concurrentSubscribeStream) SendMsg(_ any) error            { return nil }
func (c *concurrentSubscribeStream) RecvMsg(_ any) error            { return nil }
func (c *concurrentSubscribeStream) Send(r *corev1.SubscribeResponse) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return c.err
	}
	c.sent = append(c.sent, r)
	return nil
}

func (c *concurrentSubscribeStream) sentLen() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.sent)
}

func (c *concurrentSubscribeStream) first() *corev1.SubscribeResponse {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.sent) == 0 {
		return nil
	}
	return c.sent[0]
}

// fakeSubscriber is a full eventbus.Subscriber stub whose OpenSession returns
// a caller-supplied fakeSessionStream.
type fakeSubscriber struct {
	stream  eventbus.SessionStream
	openErr error
	opens   int
	// openOpts holds the open options of the latest OpenSession call.
	openOpts eventbus.SessionOpenOptions
}

func (f *fakeSubscriber) OpenSession(_ context.Context, _ string, _ eventbus.SessionIdentity, _ []eventbus.Subject, _ time.Time, opts ...eventbus.SessionOpenOption) (eventbus.SessionStream, error) {
	f.opens++
	f.openOpts = eventbus.ApplySessionOpenOptions(opts...)
	if f.openErr != nil {
		return nil, f.openErr
	}
	return f.stream, nil
}

func TestSubscribeOpenSessionErrorSurfacesWrapped(t *testing.T) {
	t.Parallel()
	future := time.Now().Add(time.Hour)
	info := &session.Info{
		ID:          "s1",
		ExpiresAt:   &future,
		Status:      session.StatusActive,
		CharacterID: core.NewULID(),
	}
	sub := &fakeSubscriber{openErr: errors.New("js down")}
	s := &CoreServer{
		subscriber:        sub,
		sessionStore:      newTestSessionStore(t, map[string]*session.Info{"s1": info}),
		playerSessionRepo: newFakePlayerSessionRepo(ulid.ULID{}),
	}
	s.buildHandlers()
	err := s.Subscribe(&corev1.SubscribeRequest{
		SessionId:          "s1",
		PlayerSessionToken: testPlayerSessionToken,
	}, &fakeSubscribeStream{ctx: context.Background()})
	require.Error(t, err)
	o, ok := oops.AsOops(err)
	require.True(t, ok)
	assert.Equal(t, "SUBSCRIBE_FAILED", o.Code())
	assert.Equal(t, 1, sub.opens)
}

func TestSubscribeHappyPathSendsReplayCompleteAndReturnsOnCtxCancel(t *testing.T) {
	t.Parallel()
	future := time.Now().Add(time.Hour)
	info := &session.Info{
		ID:          "s1",
		ExpiresAt:   &future,
		Status:      session.StatusActive,
		CharacterID: core.NewULID(),
		// LocationID zero — avoids locationFollower.sendSynthetic path.
	}
	bs := newFakeSessionStream()
	sub := &fakeSubscriber{stream: bs}
	s := &CoreServer{
		subscriber:        sub,
		sessionStore:      newTestSessionStore(t, map[string]*session.Info{"s1": info}),
		playerSessionRepo: newFakePlayerSessionRepo(ulid.ULID{}),
	}
	s.buildHandlers()

	ctx, cancel := context.WithCancel(context.Background())
	stream := &concurrentSubscribeStream{ctx: ctx}
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Subscribe(&corev1.SubscribeRequest{
			SessionId:          "s1",
			PlayerSessionToken: testPlayerSessionToken,
		}, stream)
	}()

	// Wait for REPLAY_COMPLETE to land, then cancel.
	require.Eventually(t, func() bool {
		return stream.sentLen() >= 1
	}, 2*time.Second, 10*time.Millisecond)
	cancel()

	select {
	case err := <-errCh:
		assert.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("Subscribe did not return after ctx cancel")
	}
	require.GreaterOrEqual(t, stream.sentLen(), 1)
	assert.Equal(t, corev1.ControlSignal_CONTROL_SIGNAL_REPLAY_COMPLETE, stream.first().GetControl().GetSignal())
}

func TestSubscribeReattachesDetachedSession(t *testing.T) {
	t.Parallel()
	future := time.Now().Add(time.Hour)
	info := &session.Info{
		ID:          "s1",
		ExpiresAt:   &future,
		Status:      session.StatusDetached,
		CharacterID: core.NewULID(),
	}
	bs := newFakeSessionStream()
	sub := &fakeSubscriber{stream: bs}
	s := &CoreServer{
		subscriber:        sub,
		sessionStore:      newTestSessionStore(t, map[string]*session.Info{"s1": info}),
		playerSessionRepo: newFakePlayerSessionRepo(ulid.ULID{}),
	}
	s.buildHandlers()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stream := &concurrentSubscribeStream{ctx: ctx}
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Subscribe(&corev1.SubscribeRequest{
			SessionId:          "s1",
			PlayerSessionToken: testPlayerSessionToken,
		}, stream)
	}()

	require.Eventually(t, func() bool {
		return stream.sentLen() >= 1
	}, 2*time.Second, 10*time.Millisecond)
	cancel()
	// Bound the wait so the test fails fast if Subscribe stops returning
	// on cancellation instead of hanging until the package timeout. Assert
	// the returned value explicitly — a NoError check pins the happy-path
	// cancellation contract (Subscribe wraps ctx.Canceled into nil per the
	// gRPC conventions used by the other Subscribe tests in this file).
	select {
	case err := <-errCh:
		assert.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("Subscribe did not return after ctx cancel")
	}
}

func TestSubscribeRejectsBadConnectionID(t *testing.T) {
	t.Parallel()
	future := time.Now().Add(time.Hour)
	info := &session.Info{
		ID:          "s1",
		ExpiresAt:   &future,
		Status:      session.StatusActive,
		CharacterID: core.NewULID(),
	}
	bs := newFakeSessionStream()
	sub := &fakeSubscriber{stream: bs}
	s := &CoreServer{
		subscriber:        sub,
		sessionStore:      newTestSessionStore(t, map[string]*session.Info{"s1": info}),
		playerSessionRepo: newFakePlayerSessionRepo(ulid.ULID{}),
	}
	s.buildHandlers()

	err := s.Subscribe(&corev1.SubscribeRequest{
		SessionId:          "s1",
		PlayerSessionToken: testPlayerSessionToken,
		ConnectionId:       "not-a-ulid",
		ClientType:         "telnet",
	}, &fakeSubscribeStream{ctx: context.Background()})
	require.Error(t, err)
	o, ok := oops.AsOops(err)
	require.True(t, ok)
	assert.Equal(t, "SUBSCRIBE_INVALID_CONNECTION", o.Code())
}

func TestSubscribeRejectsConnectionIDWithoutClientType(t *testing.T) {
	t.Parallel()
	future := time.Now().Add(time.Hour)
	info := &session.Info{
		ID:          "s1",
		ExpiresAt:   &future,
		Status:      session.StatusActive,
		CharacterID: core.NewULID(),
	}
	bs := newFakeSessionStream()
	sub := &fakeSubscriber{stream: bs}
	s := &CoreServer{
		subscriber:        sub,
		sessionStore:      newTestSessionStore(t, map[string]*session.Info{"s1": info}),
		playerSessionRepo: newFakePlayerSessionRepo(ulid.ULID{}),
	}
	s.buildHandlers()

	connID := core.NewULID().String()
	err := s.Subscribe(&corev1.SubscribeRequest{
		SessionId:          "s1",
		PlayerSessionToken: testPlayerSessionToken,
		ConnectionId:       connID,
		// ClientType missing
	}, &fakeSubscribeStream{ctx: context.Background()})
	require.Error(t, err)
	o, ok := oops.AsOops(err)
	require.True(t, ok)
	assert.Equal(t, "SUBSCRIBE_INVALID_CONNECTION", o.Code())
}

// errAddConnStore wraps a session.Store and forces AddConnection to fail;
// every other method delegates to the embedded store. Used to drive the
// Subscribe fail-fast path (holomush-x6tr).
type errAddConnStore struct {
	session.Store
	err error
}

func (e errAddConnStore) AddConnection(context.Context, *session.Connection) error { return e.err }

// TestSubscribeAddConnectionErrorFailsFastWithoutOpeningSession pins
// holomush-x6tr: when AddConnection fails, Subscribe MUST abort with
// SUBSCRIBE_ADD_CONNECTION_FAILED before opening the bus session, leaving no
// untracked ("zombie") connection. A silent log-and-continue (the original
// bug) would let CountConnections later undercount and prematurely
// detach/delete the session.
func TestSubscribeAddConnectionErrorFailsFastWithoutOpeningSession(t *testing.T) {
	t.Parallel()
	future := time.Now().Add(time.Hour)
	info := &session.Info{
		ID:          "s1",
		ExpiresAt:   &future,
		Status:      session.StatusActive,
		CharacterID: core.NewULID(),
	}
	sub := &fakeSubscriber{stream: newFakeSessionStream()}
	s := &CoreServer{
		subscriber: sub,
		sessionStore: errAddConnStore{
			Store: newTestSessionStore(t, map[string]*session.Info{"s1": info}),
			err:   errors.New("connection insert failed"),
		},
		playerSessionRepo: newFakePlayerSessionRepo(ulid.ULID{}),
	}
	s.buildHandlers()

	err := s.Subscribe(&corev1.SubscribeRequest{
		SessionId:          "s1",
		PlayerSessionToken: testPlayerSessionToken,
		ConnectionId:       core.NewULID().String(),
		ClientType:         "terminal",
	}, &fakeSubscribeStream{ctx: context.Background()})

	require.Error(t, err)
	o, ok := oops.AsOops(err)
	require.True(t, ok)
	assert.Equal(t, "SUBSCRIBE_ADD_CONNECTION_FAILED", o.Code())
	assert.Equal(t, 0, sub.opens,
		"fail-fast: the bus session MUST NOT open after AddConnection fails")
}

var _ eventbus.Subscriber = (*fakeSubscriber)(nil)

// concurrentFakeSubscriber is a thread-safe eventbus.Subscriber for tests
// that fire multiple concurrent Subscribe RPCs through the same CoreServer.
type concurrentFakeSubscriber struct {
	mu      sync.Mutex
	opens   int
	openErr error
}

func (c *concurrentFakeSubscriber) OpenSession(_ context.Context, _ string, _ eventbus.SessionIdentity, _ []eventbus.Subject, _ time.Time, _ ...eventbus.SessionOpenOption) (eventbus.SessionStream, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.opens++
	if c.openErr != nil {
		return nil, c.openErr
	}
	// Return a fresh fake stream per OpenSession call so concurrent
	// Subscribe invocations don't share Next/ack state through one stream.
	return newFakeSessionStream(), nil
}

var _ eventbus.Subscriber = (*concurrentFakeSubscriber)(nil)

// setupSubscribeTestServer creates a CoreServer backed by a real
// SessionStreamRegistry, pre-seeded with a single session entry. Returns
// both so tests can inspect registry state after Subscribe calls.
func setupSubscribeTestServer(t *testing.T) (*CoreServer, *SessionStreamRegistry) {
	t.Helper()
	future := time.Now().Add(time.Hour)
	registry := NewSessionStreamRegistry()
	sub := &concurrentFakeSubscriber{}
	s := &CoreServer{
		subscriber: sub,
		sessionStore: newTestSessionStore(t, map[string]*session.Info{
			"sess-rbcid": {
				ID:          "sess-rbcid",
				ExpiresAt:   &future,
				Status:      session.StatusActive,
				CharacterID: core.NewULID(),
			},
		}),
		playerSessionRepo: newFakePlayerSessionRepo(ulid.ULID{}),
		streamRegistry:    registry,
	}
	s.buildHandlers()
	return s, registry
}

// waitForRegistrations polls until at least n ConnectionIDs are registered
// for sessionID in registry, or the test deadline is reached.
func waitForRegistrations(t *testing.T, registry *SessionStreamRegistry, sessionID string, n int) {
	t.Helper()
	require.Eventually(t, func() bool {
		registry.mu.Lock()
		defer registry.mu.Unlock()
		return len(registry.connections[sessionID]) >= n
	}, 5*time.Second, 10*time.Millisecond, "timed out waiting for %d connection registrations", n)
}

// fakeBindingRepo implements BindingRepo for testing. Create panics (not used
// in Subscribe path); Current returns the canned bindingID or error.
type fakeBindingRepo struct {
	bindingID string
	err       error
}

func (f *fakeBindingRepo) Create(_ context.Context, _, _, _ string) (string, error) {
	panic("fakeBindingRepo.Create: not implemented in Subscribe tests")
}

func (f *fakeBindingRepo) Current(_ context.Context, _ string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.bindingID, nil
}

var _ BindingRepo = (*fakeBindingRepo)(nil)

func TestSubscribeBindingLookupFailureReturnsError(t *testing.T) {
	t.Parallel()
	future := time.Now().Add(time.Hour)
	charID := core.NewULID()
	playerID := core.NewULID()
	info := &session.Info{
		ID:          "s1",
		ExpiresAt:   &future,
		Status:      session.StatusActive,
		CharacterID: charID,
		PlayerID:    playerID,
	}
	bs := newFakeSessionStream()
	sub := &fakeSubscriber{stream: bs}
	s := &CoreServer{
		subscriber:        sub,
		sessionStore:      newTestSessionStore(t, map[string]*session.Info{"s1": info}),
		playerSessionRepo: newFakePlayerSessionRepo(playerID),
		bindings:          &fakeBindingRepo{err: errors.New("db down")},
		cryptoActive:      true, // required to activate binding lookup (KEK-presence gate)
	}
	s.buildHandlers()
	err := s.Subscribe(&corev1.SubscribeRequest{
		SessionId:          "s1",
		PlayerSessionToken: testPlayerSessionToken,
	}, &fakeSubscribeStream{ctx: context.Background()})
	require.Error(t, err)
	o, ok := oops.AsOops(err)
	require.True(t, ok)
	assert.Equal(t, "SUBSCRIBE_BINDING_LOOKUP_FAILED", o.Code())
	assert.Equal(t, 0, sub.opens, "OpenSession must not be called after binding lookup failure")
}

func TestSubscribePassesNonZeroSessionIdentityWhenBindingsWired(t *testing.T) {
	t.Parallel()
	future := time.Now().Add(time.Hour)
	charID := core.NewULID()
	playerID := core.NewULID()
	info := &session.Info{
		ID:          "s1",
		ExpiresAt:   &future,
		Status:      session.StatusActive,
		CharacterID: charID,
		PlayerID:    playerID,
	}
	bs := newFakeSessionStream()
	bindingID := "bnd-001"
	identitySub := &identityCapturingSubscriber{stream: bs}
	s := &CoreServer{
		subscriber:        identitySub,
		sessionStore:      newTestSessionStore(t, map[string]*session.Info{"s1": info}),
		playerSessionRepo: newFakePlayerSessionRepo(playerID),
		bindings:          &fakeBindingRepo{bindingID: bindingID},
		cryptoActive:      true, // required to activate binding lookup (KEK-presence gate)
	}
	s.buildHandlers()

	ctx, cancel := context.WithCancel(context.Background())
	stream := &concurrentSubscribeStream{ctx: ctx}
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Subscribe(&corev1.SubscribeRequest{
			SessionId:          "s1",
			PlayerSessionToken: testPlayerSessionToken,
		}, stream)
	}()

	require.Eventually(t, func() bool {
		return stream.sentLen() >= 1
	}, 2*time.Second, 10*time.Millisecond)
	cancel()
	subscribeErr := <-errCh
	// Subscribe returns nil (clean shutdown) or context.Canceled when the
	// client cancels; neither is a test failure. We capture the value here
	// to prevent the goroutine result from being silently discarded.
	require.True(t, subscribeErr == nil || errors.Is(subscribeErr, context.Canceled),
		"unexpected Subscribe error: %v", subscribeErr)

	assert.Equal(t, 1, identitySub.opens)
	assert.Equal(t, eventbus.IdentityKindCharacter, identitySub.capturedIdentity.Kind)
	assert.Equal(t, playerID.String(), identitySub.capturedIdentity.PlayerID)
	assert.Equal(t, charID.String(), identitySub.capturedIdentity.CharacterID)
	assert.Equal(t, bindingID, identitySub.capturedIdentity.BindingID)
}

// identityCapturingSubscriber is an eventbus.Subscriber that records the
// SessionIdentity passed to OpenSession for assertion in binding-wiring tests.
type identityCapturingSubscriber struct {
	stream           eventbus.SessionStream
	opens            int
	capturedIdentity eventbus.SessionIdentity
}

func (c *identityCapturingSubscriber) OpenSession(_ context.Context, _ string, identity eventbus.SessionIdentity, _ []eventbus.Subject, _ time.Time, _ ...eventbus.SessionOpenOption) (eventbus.SessionStream, error) {
	c.opens++
	c.capturedIdentity = identity
	return c.stream, nil
}

var _ eventbus.Subscriber = (*identityCapturingSubscriber)(nil)

// TestSubscribeReattachCAS_PreservesLocationArrivedAt asserts the
// session-row-as-continuity rule (spec §5 row 3 + INV-PRIVACY-3, amended
// 2026-05-18): transport-level reattach via Subscribe.ReattachCAS leaves
// LocationArrivedAt UNCHANGED. The session row exists across the
// disconnect; the floor was set at session-create and is only advanced
// by character-move (§5 row 5).
func TestSubscribeReattachCAS_PreservesLocationArrivedAt(t *testing.T) {
	t.Parallel()
	future := time.Now().Add(time.Hour)
	originalArrival := time.Now().Add(-2 * time.Hour)
	info := &session.Info{
		ID:                "s1",
		ExpiresAt:         &future,
		Status:            session.StatusDetached,
		CharacterID:       core.NewULID(),
		LocationArrivedAt: originalArrival,
	}
	bs := newFakeSessionStream()
	sub := &fakeSubscriber{stream: bs}
	sessStore := newTestSessionStore(t, map[string]*session.Info{"s1": info})
	s := &CoreServer{
		subscriber:        sub,
		sessionStore:      sessStore,
		playerSessionRepo: newFakePlayerSessionRepo(ulid.ULID{}),
	}
	s.buildHandlers()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stream := &concurrentSubscribeStream{ctx: ctx}
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Subscribe(&corev1.SubscribeRequest{
			SessionId:          "s1",
			PlayerSessionToken: testPlayerSessionToken,
		}, stream)
	}()

	require.Eventually(t, func() bool {
		return stream.sentLen() >= 1
	}, 2*time.Second, 10*time.Millisecond)
	cancel()
	select {
	case err := <-errCh:
		assert.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("Subscribe did not return after ctx cancel")
	}

	stored, err := sessStore.Get(context.Background(), "s1")
	require.NoError(t, err)
	assert.True(t, stored.LocationArrivedAt.Equal(originalArrival),
		"LocationArrivedAt MUST be unchanged on ReattachCAS (spec §5 row 3, INV-PRIVACY-3); got %v, want %v",
		stored.LocationArrivedAt, originalArrival)
	assert.Equal(t, session.StatusActive, stored.Status,
		"ReattachCAS MUST flip status back to Active")
}

// TestSubscribe_RegistersByConnectionID verifies INV-SCENE-24: when Subscribe
// is called with a ConnectionId, the SessionStreamRegistry MUST register
// the connection via RegisterConnection (per-connection routing), not just
// the session-wide Register path. Two concurrent subscribers on the same
// session with distinct ConnectionIds both appear in registry.connections.
func TestSubscribe_RegistersByConnectionID(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	srv, registry := setupSubscribeTestServer(t)

	sessionID := "sess-rbcid"
	connA := ulid.Make()
	connB := ulid.Make()

	// Fire two Subscribe RPCs in goroutines (Subscribe is a streaming
	// RPC; we let it register, then cancel ctx to deregister cleanly).
	subA, cancelA := context.WithCancel(ctx)
	subB, cancelB := context.WithCancel(ctx)
	defer cancelA()
	defer cancelB()

	go func() {
		_ = srv.Subscribe(&corev1.SubscribeRequest{
			SessionId:          sessionID,
			PlayerSessionToken: testPlayerSessionToken,
			ConnectionId:       connA.String(),
			ClientType:         "terminal",
		}, &fakeSubscribeStream{ctx: subA})
	}()
	go func() {
		_ = srv.Subscribe(&corev1.SubscribeRequest{
			SessionId:          sessionID,
			PlayerSessionToken: testPlayerSessionToken,
			ConnectionId:       connB.String(),
			ClientType:         "comms_hub",
		}, &fakeSubscribeStream{ctx: subB})
	}()

	// Wait until both registrations have landed.
	waitForRegistrations(t, registry, sessionID, 2)

	// INV-SCENE-24: the registry tracks both connections as distinct
	// (sessionID, connectionID) keys in the per-connection routing map.
	assert.True(t, registry.HasConnection(sessionID, connA),
		"Subscribe MUST register connA via RegisterConnection")
	assert.True(t, registry.HasConnection(sessionID, connB),
		"Subscribe MUST register connB via RegisterConnection")
}

// resumeKeyDeadline bounds a wait for the Subscribe handler. It is a failure
// deadline only: a passing test never waits for it.
const resumeKeyDeadline = 10 * time.Second

// frameStream is a Subscribe stream that hands each sent frame to the test.
type frameStream struct {
	fakeSubscribeStream
	frames chan *corev1.SubscribeResponse
}

func (f *frameStream) Send(r *corev1.SubscribeResponse) error {
	f.frames <- r
	return nil
}

// resumeKeyFixture runs Subscribe calls against one session "s1".
type resumeKeyFixture struct {
	t       *testing.T
	server  *CoreServer
	store   session.Store
	sub     *fakeSubscriber
	remover *recordingRemover
}

// recordingRemover is a SessionConsumerRemover that records its calls.
type recordingRemover struct {
	mu      sync.Mutex
	deleted [][2]string
}

func (r *recordingRemover) DeleteSessionConsumer(_ context.Context, sessionID, resumeKey string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deleted = append(r.deleted, [2]string{sessionID, resumeKey})
	return nil
}

func (r *recordingRemover) DeleteSessionConsumers(context.Context, string, []string) error {
	return nil
}

func (r *recordingRemover) calls() [][2]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([][2]string(nil), r.deleted...)
}

func newResumeKeyFixture(t *testing.T) *resumeKeyFixture {
	t.Helper()
	future := time.Now().Add(time.Hour)
	store := newTestSessionStore(t, map[string]*session.Info{"s1": {
		ID: "s1", ExpiresAt: &future, Status: session.StatusActive, CharacterID: core.NewULID(),
	}})
	f := &resumeKeyFixture{
		t:       t,
		store:   store,
		sub:     &fakeSubscriber{stream: newFakeSessionStream()},
		remover: &recordingRemover{},
	}
	f.server = &CoreServer{
		subscriber:        f.sub,
		consumerRemover:   f.remover,
		sessionStore:      store,
		playerSessionRepo: newFakePlayerSessionRepo(ulid.ULID{}),
		streamRegistry:    NewSessionStreamRegistry(),
	}
	f.server.buildHandlers()
	return f
}

// subscribe starts one Subscribe call. It returns the stream of sent frames,
// the function that ends the call, and the channel of its result.
func (f *resumeKeyFixture) subscribe(connID, resumeKey string) (*frameStream, context.CancelFunc, <-chan error) {
	f.t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	f.t.Cleanup(cancel)
	stream := &frameStream{
		fakeSubscribeStream: fakeSubscribeStream{ctx: ctx},
		frames:              make(chan *corev1.SubscribeResponse, 16),
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- f.server.Subscribe(&corev1.SubscribeRequest{
			SessionId:          "s1",
			PlayerSessionToken: testPlayerSessionToken,
			ConnectionId:       connID,
			ClientType:         "terminal",
			ResumeKey:          resumeKey,
		}, stream)
	}()
	return stream, cancel, errCh
}

// nextFrame returns the next frame that the handler sent.
func (f *resumeKeyFixture) nextFrame(stream *frameStream) *corev1.SubscribeResponse {
	f.t.Helper()
	select {
	case frame := <-stream.frames:
		return frame
	case <-time.After(resumeKeyDeadline):
		f.t.Fatal("the Subscribe handler sent no frame")
		return nil
	}
}

// finish ends a Subscribe call and returns its result.
func (f *resumeKeyFixture) finish(cancel context.CancelFunc, errCh <-chan error) error {
	f.t.Helper()
	cancel()
	select {
	case err := <-errCh:
		return err
	case <-time.After(resumeKeyDeadline):
		f.t.Fatal("Subscribe did not return")
		return nil
	}
}

func TestSubscribeSendsTheResumeKeyFrameBeforeAnyEvent(t *testing.T) {
	t.Parallel()
	presented := ulidgen.New().String()
	tests := []struct {
		name      string
		resumeKey string
		// want returns the expected key in effect for the connection ID.
		want func(connID string) string
	}{
		{"a presented key is the key in effect", presented, func(string) string { return presented }},
		{"a request with no key gets the connection ID", "", func(connID string) string { return connID }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newResumeKeyFixture(t)
			connID := ulidgen.New().String()

			stream, cancel, errCh := f.subscribe(connID, tt.resumeKey)

			first := f.nextFrame(stream).GetControl()
			require.Equal(t, corev1.ControlSignal_CONTROL_SIGNAL_RESUME_KEY, first.GetSignal(),
				"the resume key frame must be the first frame")
			assert.Equal(t, tt.want(connID), first.GetResumeKey())
			second := f.nextFrame(stream).GetControl()
			assert.Equal(t, corev1.ControlSignal_CONTROL_SIGNAL_REPLAY_COMPLETE, second.GetSignal())
			require.NoError(t, f.finish(cancel, errCh))
			assert.Equal(t, tt.want(connID), f.sub.openOpts.ResumeKey)
			assert.Empty(t, f.sub.openOpts.ContinueFrom)
		})
	}
}

func TestSubscribeAssignsANewResumeKeyWhenThePresentedOneIsInUse(t *testing.T) {
	t.Parallel()
	f := newResumeKeyFixture(t)
	presented := ulidgen.New().String()
	require.NoError(t, f.store.AddConnection(context.Background(), &session.Connection{
		ID: ulidgen.New(), SessionID: "s1", ClientType: "terminal", Streams: []string{}, ResumeKey: presented,
	}))
	connID := ulidgen.New()

	stream, cancel, errCh := f.subscribe(connID.String(), presented)

	frame := f.nextFrame(stream).GetControl()
	require.Equal(t, corev1.ControlSignal_CONTROL_SIGNAL_RESUME_KEY, frame.GetSignal())
	assigned := frame.GetResumeKey()
	assert.NotEqual(t, presented, assigned)
	_, err := ulidgen.ParseCanonical(assigned)
	require.NoError(t, err, "the assigned key must be a canonical ULID")
	require.Equal(t, corev1.ControlSignal_CONTROL_SIGNAL_REPLAY_COMPLETE, f.nextFrame(stream).GetControl().GetSignal())

	assert.Equal(t, assigned, f.sub.openOpts.ResumeKey)
	assert.Equal(t, presented, f.sub.openOpts.ContinueFrom)
	assert.True(t, f.server.streamRegistry.HasConnection("s1", connID),
		"the registry must hold the connection ID of the request")
	row, err := f.store.GetConnection(context.Background(), connID)
	require.NoError(t, err)
	assert.Equal(t, assigned, row.ResumeKey)
	require.NoError(t, f.finish(cancel, errCh))
}

func TestSubscribeRejectsAResumeKeyThatIsNotACanonicalULID(t *testing.T) {
	t.Parallel()
	canonical := ulidgen.New().String()
	tests := []struct {
		name      string
		resumeKey string
	}{
		{"a value of 26 characters with a dot", canonical[:12] + "." + canonical[13:]},
		{"a lowercase ULID", strings.ToLower(canonical)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newResumeKeyFixture(t)
			connID := ulidgen.New()

			// The handler must end the call itself: the test does not cancel it.
			_, _, errCh := f.subscribe(connID.String(), tt.resumeKey)
			var err error
			select {
			case err = <-errCh:
			case <-time.After(resumeKeyDeadline):
				t.Fatal("Subscribe did not reject the request")
			}

			require.Error(t, err)
			assert.Equal(t, "SUBSCRIBE_INVALID_CONNECTION", topLevelCode(err))
			_, getErr := f.store.GetConnection(context.Background(), connID)
			assert.Error(t, getErr, "no connection row must exist")
			assert.Zero(t, f.sub.opens, "the bus stream must not open")
		})
	}
}

// orderStore records the order of the RemoveConnection and Get calls.
type orderStore struct {
	session.Store
	mu    sync.Mutex
	calls []string
}

func (o *orderStore) record(call string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.calls = append(o.calls, call)
}

func (o *orderStore) RemoveConnection(ctx context.Context, id ulid.ULID) error {
	o.record("remove")
	return o.Store.RemoveConnection(ctx, id)
}

func (o *orderStore) Get(ctx context.Context, id string) (*session.Info, error) {
	o.record("get")
	return o.Store.Get(ctx, id)
}

func (o *orderStore) recorded() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string(nil), o.calls...)
}

func TestSubscribeDeletesItsConsumerWhenItsSessionIsGone(t *testing.T) {
	t.Parallel()
	f := newResumeKeyFixture(t)
	ordered := &orderStore{Store: f.store}
	f.server.sessionStore = ordered
	f.server.buildHandlers()
	resumeKey := ulidgen.New().String()
	stream, cancel, errCh := f.subscribe(ulidgen.New().String(), resumeKey)
	require.Equal(t, corev1.ControlSignal_CONTROL_SIGNAL_RESUME_KEY, f.nextFrame(stream).GetControl().GetSignal())
	require.Equal(t, corev1.ControlSignal_CONTROL_SIGNAL_REPLAY_COMPLETE, f.nextFrame(stream).GetControl().GetSignal())
	require.NoError(t, f.store.Delete(context.Background(), "s1"))

	require.NoError(t, f.finish(cancel, errCh))

	assert.Equal(t, [][2]string{{"s1", resumeKey}}, f.remover.calls())
	calls := ordered.recorded()
	require.GreaterOrEqual(t, len(calls), 2)
	assert.Equal(t, []string{"remove", "get"}, calls[len(calls)-2:],
		"the handler must remove its connection row before it reads the session")
}

func TestSubscribeKeepsItsConsumerWhenItsSessionStillExists(t *testing.T) {
	t.Parallel()
	f := newResumeKeyFixture(t)
	stream, cancel, errCh := f.subscribe(ulidgen.New().String(), ulidgen.New().String())
	require.Equal(t, corev1.ControlSignal_CONTROL_SIGNAL_RESUME_KEY, f.nextFrame(stream).GetControl().GetSignal())
	require.Equal(t, corev1.ControlSignal_CONTROL_SIGNAL_REPLAY_COMPLETE, f.nextFrame(stream).GetControl().GetSignal())

	require.NoError(t, f.finish(cancel, errCh))

	assert.Empty(t, f.remover.calls())
}

// topLevelCode returns the oops code of err itself, with no walk of the chain.
func topLevelCode(err error) string {
	oopsErr, _ := oops.AsOops(err)
	code, _ := oopsErr.Code().(string)
	return code
}

func TestSubscribeWithoutAConnectionIDDeletesItsConsumerWhenItsSessionIsGone(t *testing.T) {
	t.Parallel()
	f := newResumeKeyFixture(t)
	stream, cancel, errCh := f.subscribe("", "")
	require.Equal(t, corev1.ControlSignal_CONTROL_SIGNAL_REPLAY_COMPLETE, f.nextFrame(stream).GetControl().GetSignal())
	require.NoError(t, f.store.Delete(context.Background(), "s1"))

	require.NoError(t, f.finish(cancel, errCh))

	assert.Equal(t, [][2]string{{"s1", ""}}, f.remover.calls())
}

func TestSubscribeGivesTheBusTheResumeKeysOfTheRegisteredConnections(t *testing.T) {
	t.Parallel()
	f := newResumeKeyFixture(t)
	otherKey, ownKey := ulidgen.New().String(), ulidgen.New().String()
	require.NoError(t, f.store.AddConnection(context.Background(), &session.Connection{
		ID: ulidgen.New(), SessionID: "s1", ClientType: "terminal", Streams: []string{}, ResumeKey: otherKey,
	}))
	stream, cancel, errCh := f.subscribe(ulidgen.New().String(), ownKey)
	require.Equal(t, corev1.ControlSignal_CONTROL_SIGNAL_RESUME_KEY, f.nextFrame(stream).GetControl().GetSignal())
	require.Equal(t, corev1.ControlSignal_CONTROL_SIGNAL_REPLAY_COMPLETE, f.nextFrame(stream).GetControl().GetSignal())
	require.NotNil(t, f.sub.openOpts.LiveKeys, "the open must carry the lookup of live keys")

	keys, err := f.sub.openOpts.LiveKeys(context.Background())

	require.NoError(t, err)
	assert.ElementsMatch(t, []string{otherKey, ownKey}, keys)
	require.NoError(t, f.finish(cancel, errCh))
}
