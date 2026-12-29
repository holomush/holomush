// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

//go:build integration

package integrationtest

import (
	"context"
	"strings"
	"time"

	corev1 "github.com/holomush/holomush/pkg/proto/holomush/core/v1"

	"github.com/holomush/holomush/internal/eventbus"
	"github.com/holomush/holomush/internal/idgen"
)

// ExtraStream is one more Subscribe stream on a session, beside the
// transport that the Session owns. It models a second tab or pane.
type ExtraStream struct {
	session *Session
	stream  *subscribeStream
	cancel  context.CancelFunc
	done    chan struct{}
	err     error
}

// OpenExtraStream opens one more Subscribe stream on the session, with a
// fresh connection ID and the given resume key. It returns after
// REPLAY_COMPLETE, so the event consumer of the stream exists.
func (s *Session) OpenExtraStream(ctx context.Context, resumeKey string) *ExtraStream {
	s.server.t.Helper()
	streamCtx, cancel := context.WithCancel(context.Background())
	e := &ExtraStream{
		session: s,
		stream:  newSubscribeStream(streamCtx, 0),
		cancel:  cancel,
		done:    make(chan struct{}),
	}
	req := &corev1.SubscribeRequest{
		SessionId:          s.SessionID,
		PlayerSessionToken: s.playerSessionToken,
		ConnectionId:       idgen.New().String(),
		ClientType:         clientTypeTerminal,
		ResumeKey:          resumeKey,
	}
	go func() {
		e.err = s.server.coreServer.Subscribe(req, e.stream)
		close(e.done)
	}()
	s.server.t.Cleanup(e.Close)

	select {
	case <-e.stream.replayDone:
	case <-e.done:
		s.server.t.Fatalf("integrationtest.Session.OpenExtraStream: Subscribe exited before REPLAY_COMPLETE (err=%v)", e.err)
	case <-time.After(transportAttachReplayTimeout):
		cancel()
		s.server.t.Fatalf("integrationtest.Session.OpenExtraStream: REPLAY_COMPLETE not received within %s", transportAttachReplayTimeout)
	case <-ctx.Done():
		cancel()
		s.server.t.Fatalf("integrationtest.Session.OpenExtraStream: ctx cancelled before REPLAY_COMPLETE: %v", ctx.Err())
	}
	return e
}

// ResumeKey returns the key of the resume-key frame: the key in effect.
func (e *ExtraStream) ResumeKey() string {
	e.stream.mu.Lock()
	defer e.stream.mu.Unlock()
	return e.stream.resumeKey
}

// WaitForEvent blocks until the stream delivers an event of eventType. It
// fails the test when the stream ends or ctx is cancelled first.
func (e *ExtraStream) WaitForEvent(ctx context.Context, eventType string) *corev1.EventFrame {
	t := e.session.server.t
	t.Helper()
	for {
		select {
		case ev := <-e.stream.events:
			if ev != nil && ev.GetType() == eventType {
				return ev
			}
		case <-e.done:
			t.Fatalf("integrationtest.ExtraStream.WaitForEvent: stream exited before event %q (err=%v)", eventType, e.err)
			return nil
		case <-ctx.Done():
			t.Fatalf("integrationtest.ExtraStream.WaitForEvent: ctx cancelled before event %q", eventType)
			return nil
		}
	}
}

// Close ends the stream and waits for the Subscribe handler to return.
// It is idempotent.
func (e *ExtraStream) Close() {
	e.cancel()
	select {
	case <-e.done:
	case <-time.After(transportAttachReplayTimeout):
		e.session.server.t.Logf("integrationtest.ExtraStream.Close: Subscribe did not return within %s", transportAttachReplayTimeout)
	}
}

// SessionConsumerNames returns the names of the consumers of one session on
// the EVENTS stream.
func (s *Server) SessionConsumerNames(ctx context.Context, sessionID string) []string {
	s.t.Helper()
	stream, err := s.bus.JS.Stream(ctx, eventbus.StreamName)
	if err != nil {
		s.t.Fatalf("integrationtest.Server.SessionConsumerNames: stream lookup: %v", err)
	}
	base := "session_" + sessionID
	var names []string
	lister := stream.ConsumerNames(ctx)
	for name := range lister.Name() {
		if name == base || strings.HasPrefix(name, base+"_") {
			names = append(names, name)
		}
	}
	if err := lister.Err(); err != nil {
		s.t.Fatalf("integrationtest.Server.SessionConsumerNames: list: %v", err)
	}
	return names
}

// awaitAckedInterval is the time between two reads of the consumer info in
// AwaitConsumerAcked.
const awaitAckedInterval = 5 * time.Millisecond

// AwaitConsumerAcked blocks until the server recorded the acknowledgement of
// each event that it delivered to the consumer of the resume key, and it
// delivered at least one. A test calls it before a step that reads the
// acknowledged position of that consumer. It fails the test at the deadline
// of ctx.
func (s *Server) AwaitConsumerAcked(ctx context.Context, sessionID, resumeKey string) {
	s.t.Helper()
	name := "session_" + sessionID + "_" + resumeKey
	for {
		cons, err := s.bus.JS.Consumer(ctx, eventbus.StreamName, name)
		if err == nil {
			info, infoErr := cons.Info(ctx)
			if infoErr == nil && info.Delivered.Consumer > 0 && info.AckFloor.Consumer == info.Delivered.Consumer {
				return
			}
		}
		select {
		case <-ctx.Done():
			s.t.Fatalf("integrationtest.Server.AwaitConsumerAcked: consumer %s has deliveries without an acknowledgement (err=%v)", name, err)
			return
		case <-time.After(awaitAckedInterval):
		}
	}
}
