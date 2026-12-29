// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package grpc

import (
	"context"

	"github.com/samber/oops"

	"github.com/holomush/holomush/internal/eventbus"
	"github.com/holomush/holomush/pkg/errutil"
	corev1 "github.com/holomush/holomush/pkg/proto/holomush/core/v1"
)

// WithConsumerRemover wires the remover that deletes the event consumer of a
// Subscribe stream whose session is gone at the end of the stream.
func WithConsumerRemover(r eventbus.SessionConsumerRemover) CoreServerOption {
	return func(s *CoreServer) { s.consumerRemover = r }
}

// resumeKeyFrame returns a SubscribeResponse containing the RESUME_KEY
// control signal with the resume key in effect for the stream.
func resumeKeyFrame(resumeKey string) *corev1.SubscribeResponse {
	return &corev1.SubscribeResponse{
		Frame: &corev1.SubscribeResponse_Control{
			Control: &corev1.ControlFrame{
				Signal:    corev1.ControlSignal_CONTROL_SIGNAL_RESUME_KEY,
				ResumeKey: resumeKey,
			},
		},
	}
}

// isResumeKeyInUse reports whether err is the session store's answer for a
// resume key that another registered connection of the session holds.
func isResumeKeyInUse(err error) bool {
	oopsErr, ok := oops.AsOops(err)
	return ok && oopsErr.Code() == "RESUME_KEY_IN_USE"
}

// liveResumeKeys gives the event bus the lookup of the resume keys that the
// registered connections of the session hold. An open at the consumer limit
// keeps the consumers of those keys.
func (h *SubscribeHandler) liveResumeKeys(sessionID string) eventbus.SessionOpenOption {
	return eventbus.WithLiveKeys(func(ctx context.Context) ([]string, error) {
		conns, err := h.sessionStore.ListConnectionsBySession(ctx, sessionID)
		if err != nil {
			return nil, oops.Code("SUBSCRIBE_LIST_CONNECTIONS_FAILED").With("session_id", sessionID).Wrap(err)
		}
		keys := make([]string, 0, len(conns))
		for _, conn := range conns {
			if conn.ResumeKey != "" {
				keys = append(keys, conn.ResumeKey)
			}
		}
		return keys, nil
	})
}

// deleteConsumerOfGoneSession deletes the event consumer of a stream at its
// end when the session row is gone. The caller removes its connection row
// first, so a session deletion either saw that row, and leaves the consumer
// to this call, or it ran before, and this call finds no session.
func (h *SubscribeHandler) deleteConsumerOfGoneSession(ctx context.Context, sessionID, resumeKey string) {
	if h.consumerRemover == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, cleanupTimeout)
	defer cancel()
	_, err := h.sessionStore.Get(ctx, sessionID)
	if err == nil {
		return
	}
	if oopsErr, ok := oops.AsOops(err); !ok || oopsErr.Code() != "SESSION_NOT_FOUND" {
		errutil.LogErrorContext(ctx, "subscribe: session lookup failed, its consumer stays until idle expiry", err,
			"session_id", sessionID)
		return
	}
	if delErr := h.consumerRemover.DeleteSessionConsumer(ctx, sessionID, resumeKey); delErr != nil {
		errutil.LogErrorContext(ctx, "subscribe: session consumer not deleted", delErr,
			"session_id", sessionID)
	}
}
