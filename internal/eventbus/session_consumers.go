// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package eventbus

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/samber/oops"

	"github.com/holomush/holomush/pkg/errutil"
)

// consumerLimitCheckTimeout bounds the count and the deletion that follow
// the creation of a consumer, and the deletion after a failed creation.
const consumerLimitCheckTimeout = 5 * time.Second

// A continuation record is two metadata entries on a consumer that started
// after the acknowledged position of another consumer of its session. It
// names the resume key of that other consumer and the position it had.
const (
	continuesMetadataKey   = ownMetadataPrefix + "continues"
	continuedAtMetadataKey = ownMetadataPrefix + "continued_at"
)

// sessionConsumerInfos returns the info of each consumer of the stream whose
// name equals session_<sessionID> or starts with session_<sessionID>_.
func (s *JetStreamSubscriber) sessionConsumerInfos(
	ctx context.Context, sessionID string,
) ([]*jetstream.ConsumerInfo, error) {
	stream, names, err := s.sessionConsumerNames(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	infos := make([]*jetstream.ConsumerInfo, 0, len(names))
	for _, name := range names {
		cons, err := stream.Consumer(ctx, name)
		if errors.Is(err, jetstream.ErrConsumerNotFound) {
			continue
		}
		if err != nil {
			return nil, oops.Code("EVENTBUS_CONSUMER_LOOKUP_FAILED").
				With("session_id", sessionID).With("consumer", name).Wrap(err)
		}
		infos = append(infos, cons.CachedInfo())
	}
	return infos, nil
}

// sessionConsumerNames returns the stream and the name of each of its
// consumers that belongs to the session.
func (s *JetStreamSubscriber) sessionConsumerNames(
	ctx context.Context, sessionID string,
) (stream jetstream.Stream, names []string, err error) {
	stream, err = s.js.Stream(ctx, StreamName)
	if err != nil {
		return nil, nil, oops.Code("EVENTBUS_CONSUMER_LOOKUP_FAILED").With("session_id", sessionID).Wrap(err)
	}
	base := sessionConsumerName(sessionID, "")
	lister := stream.ConsumerNames(ctx)
	for name := range lister.Name() {
		if name == base || strings.HasPrefix(name, base+"_") {
			names = append(names, name)
		}
	}
	if listErr := lister.Err(); listErr != nil {
		return nil, nil, oops.Code("EVENTBUS_CONSUMER_LOOKUP_FAILED").With("session_id", sessionID).Wrap(listErr)
	}
	return stream, names, nil
}

// resolveStart decides where the consumer of a resume key starts. It returns
// the start sequence and the metadata for a consumer to create. creates
// reports whether the open creates a consumer with a resume key, which the
// limit checks then cover. A zero sequence means that the consumer exists
// and is resumed, or that the session has no consumer and the time rule
// applies. An open without a resume key returns zero and false with no
// lookup: the time rule applies, and no limit check runs.
//
// A consumer of the key that a continuation record names at its current
// acknowledged position is stale: another consumer continued it, and it did
// not move since. resolveStart deletes it, and the new one starts after the
// furthest acknowledged position of the session.
func (s *JetStreamSubscriber) resolveStart(
	ctx context.Context, sessionID string, o SessionOpenOptions,
) (startSeq uint64, metadata map[string]string, creates bool, err error) {
	if o.ResumeKey == "" {
		return 0, nil, false, nil
	}
	infos, err := s.sessionConsumerInfos(ctx, sessionID)
	if err != nil {
		return 0, nil, false, err
	}
	ownName := sessionConsumerName(sessionID, o.ResumeKey)
	plainName := sessionConsumerName(sessionID, "")
	fromName := ""
	if o.ContinueFrom != "" {
		fromName = sessionConsumerName(sessionID, o.ContinueFrom)
	}
	var own, from *jetstream.ConsumerInfo
	var furthest uint64
	// keyed holds the other consumers with a resume key. The limit counts
	// only those.
	keyed := make([]*jetstream.ConsumerInfo, 0, len(infos))
	for _, info := range infos {
		furthest = max(furthest, info.AckFloor.Stream)
		switch info.Name {
		case ownName:
			own = info
			continue
		case fromName:
			from = info
		}
		if info.Name != plainName {
			keyed = append(keyed, info)
		}
	}
	if own != nil && !continuationNames(infos, o.ResumeKey, own) {
		return 0, nil, false, nil
	}
	// The open creates a consumer.
	if roomErr := s.makeRoom(ctx, sessionID, keyed, fromName, o.LiveKeys); roomErr != nil {
		return 0, nil, false, roomErr
	}

	switch {
	case own != nil:
		delErr := s.js.DeleteConsumer(ctx, StreamName, ownName)
		if delErr != nil && !errors.Is(delErr, jetstream.ErrConsumerNotFound) {
			return 0, nil, false, oops.Code("EVENTBUS_SESSION_CONSUMER_FAILED").
				With("session_id", sessionID).With("consumer", ownName).Wrap(delErr)
		}
		return furthest + 1, nil, true, nil
	case from != nil:
		return from.AckFloor.Stream + 1, map[string]string{
			continuesMetadataKey:   o.ContinueFrom,
			continuedAtMetadataKey: strconv.FormatUint(from.AckFloor.Stream, 10),
		}, true, nil
	case len(infos) > 0:
		return furthest + 1, nil, true, nil
	default:
		return 0, nil, true, nil
	}
}

// confirmWithinLimit runs after an open created the consumer name. Opens of
// one session that run at the same time each see room in makeRoom, so
// together they can pass the limit. Each of them counts again here. An open
// that finds the session over the limit deletes its own consumer and fails
// with EVENTBUS_SESSION_CONSUMER_LIMIT, so the limit holds across processes
// with no lock.
//
// The check runs on a context of its own, so a caller that cancels its call
// right after the creation cannot skip it. If the count fails, the check
// deletes the new consumer too.
func (s *JetStreamSubscriber) confirmWithinLimit(ctx context.Context, sessionID, name string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), consumerLimitCheckTimeout)
	defer cancel()
	_, names, countErr := s.sessionConsumerNames(ctx, sessionID)
	// The consumer without a resume key is outside the limit.
	names = slices.DeleteFunc(names, func(n string) bool { return n == sessionConsumerName(sessionID, "") })
	if countErr == nil && len(names) <= s.consumerLimit {
		return nil
	}
	delErr := s.js.DeleteConsumer(ctx, StreamName, name)
	if delErr != nil && !errors.Is(delErr, jetstream.ErrConsumerNotFound) {
		return oops.Code("EVENTBUS_SESSION_CONSUMER_FAILED").
			With("session_id", sessionID).With("consumer", name).
			With("limit", s.consumerLimit).With("consumers", len(names)).
			Wrap(errors.Join(delErr, countErr))
	}
	if countErr != nil {
		return countErr
	}
	return oops.Code("EVENTBUS_SESSION_CONSUMER_LIMIT").
		With("session_id", sessionID).With("limit", s.consumerLimit).
		Errorf("opens at the same time put the session at %d event consumers", len(names))
}

// deleteAfterFailedCreate deletes the consumer name after its creation
// returned an error, on a context of its own. It logs a failure.
func (s *JetStreamSubscriber) deleteAfterFailedCreate(ctx context.Context, sessionID, name string) {
	delCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), consumerLimitCheckTimeout)
	defer cancel()
	err := s.js.DeleteConsumer(delCtx, StreamName, name)
	if err != nil && !errors.Is(err, jetstream.ErrConsumerNotFound) {
		errutil.LogErrorContext(ctx, "eventbus: consumer of a failed creation not deleted", err,
			"session_id", sessionID, "consumer", name)
	}
}

// ConfirmWithinLimitForTest runs the check that OpenSession makes after it
// created the consumer of resumeKey. Test-only.
func ConfirmWithinLimitForTest(ctx context.Context, sub Subscriber, sessionID, resumeKey string) error {
	s, ok := sub.(*JetStreamSubscriber)
	if !ok {
		return oops.Errorf("ConfirmWithinLimitForTest needs a *JetStreamSubscriber")
	}
	return s.confirmWithinLimit(ctx, sessionID, sessionConsumerName(sessionID, resumeKey))
}

// makeRoom keeps a session at its consumer limit before an open creates a
// consumer. keyed are the consumers of the session with a resume key,
// without the one to create. The consumer without a resume key is outside
// the limit: makeRoom does not count it and does not delete it.
//
// A consumer is idle when no pull request waits on it and no registered
// connection holds its resume key. The count of waiting pull requests alone
// is not enough, because it is zero for a live stream between two pull
// requests. liveKeys gives the keys of the registered connections. A caller
// registers its connection before it opens and removes it after its stream
// ends, so each live stream has its key there. makeRoom reads the keys
// after the caller listed the consumers.
//
// makeRoom deletes idle consumers, the one that was active longest ago
// first, and never the one named keep. It fails with
// EVENTBUS_SESSION_CONSUMER_LIMIT when too few consumers are idle.
func (s *JetStreamSubscriber) makeRoom(
	ctx context.Context, sessionID string, keyed []*jetstream.ConsumerInfo, keep string,
	liveKeys func(ctx context.Context) ([]string, error),
) error {
	excess := len(keyed) - s.consumerLimit + 1
	if excess <= 0 {
		return nil
	}
	live := map[string]bool{}
	if liveKeys != nil {
		keys, err := liveKeys(ctx)
		if err != nil {
			// oops reports the deepest code of a chain, so the cause is
			// logged and not wrapped: the open then fails with this code.
			errutil.LogErrorContext(ctx, "eventbus: lookup of live resume keys failed", err,
				"session_id", sessionID)
			return oops.Code("EVENTBUS_SESSION_CONSUMER_FAILED").
				With("session_id", sessionID).
				Errorf("the lookup of the live resume keys of the session failed")
		}
		for _, key := range keys {
			live[sessionConsumerName(sessionID, key)] = true
		}
	}
	idle := make([]*jetstream.ConsumerInfo, 0, len(keyed))
	for _, info := range keyed {
		if info.NumWaiting == 0 && info.Name != keep && !live[info.Name] {
			idle = append(idle, info)
		}
	}
	if len(idle) < excess {
		return oops.Code("EVENTBUS_SESSION_CONSUMER_LIMIT").
			With("session_id", sessionID).With("limit", s.consumerLimit).
			Errorf("the session has %d event consumers with a resume key, and %d of them can make room",
				len(keyed), len(idle))
	}
	slices.SortFunc(idle, func(a, b *jetstream.ConsumerInfo) int {
		return lastActive(a).Compare(lastActive(b))
	})
	for _, info := range idle[:excess] {
		err := s.js.DeleteConsumer(ctx, StreamName, info.Name)
		if err != nil && !errors.Is(err, jetstream.ErrConsumerNotFound) {
			return oops.Code("EVENTBUS_SESSION_CONSUMER_FAILED").
				With("session_id", sessionID).With("consumer", info.Name).Wrap(err)
		}
	}
	return nil
}

// lastActive returns the latest of the creation, the last delivery and the
// last acknowledgement of a consumer.
func lastActive(info *jetstream.ConsumerInfo) time.Time {
	latest := info.Created
	for _, at := range []*time.Time{info.Delivered.Last, info.AckFloor.Last} {
		if at != nil && at.After(latest) {
			latest = *at
		}
	}
	return latest
}

// continuationNames reports whether a consumer other than own holds a
// continuation record for resumeKey at the acknowledged position of own.
func continuationNames(infos []*jetstream.ConsumerInfo, resumeKey string, own *jetstream.ConsumerInfo) bool {
	position := strconv.FormatUint(own.AckFloor.Stream, 10)
	for _, info := range infos {
		if info.Name == own.Name {
			continue
		}
		if info.Config.Metadata[continuesMetadataKey] == resumeKey &&
			info.Config.Metadata[continuedAtMetadataKey] == position {
			return true
		}
	}
	return false
}

// SessionConsumerRemover deletes the durable consumers of a session.
type SessionConsumerRemover interface {
	// DeleteSessionConsumer deletes the consumer of one resume key. A consumer
	// that is gone already is not an error.
	DeleteSessionConsumer(ctx context.Context, sessionID, resumeKey string) error
	// DeleteSessionConsumers deletes each consumer of the session except the
	// ones of keepResumeKeys. It tries each one and returns the joined errors.
	DeleteSessionConsumers(ctx context.Context, sessionID string, keepResumeKeys []string) error
}

// sessionDeleteHookTimeout bounds the consumer deletion of one ended session.
const sessionDeleteHookTimeout = 5 * time.Second

// DeleteSessionConsumer implements SessionConsumerRemover.
func (s *Subsystem) DeleteSessionConsumer(ctx context.Context, sessionID, resumeKey string) error {
	if s.js == nil {
		return oops.Code("EVENTBUS_SUBSCRIBER_NOT_READY").Errorf("JetStream context is nil")
	}
	return deleteConsumers(ctx, []string{sessionConsumerName(sessionID, resumeKey)}, s.deleteConsumer)
}

// DeleteSessionConsumers implements SessionConsumerRemover.
func (s *Subsystem) DeleteSessionConsumers(ctx context.Context, sessionID string, keepResumeKeys []string) error {
	if s.js == nil {
		return oops.Code("EVENTBUS_SUBSCRIBER_NOT_READY").Errorf("JetStream context is nil")
	}
	infos, err := NewJetStreamSubscriber(s.js).sessionConsumerInfos(ctx, sessionID)
	if err != nil {
		return err
	}
	keep := make([]string, 0, len(keepResumeKeys))
	for _, key := range keepResumeKeys {
		keep = append(keep, sessionConsumerName(sessionID, key))
	}
	names := make([]string, 0, len(infos))
	for _, info := range infos {
		if !slices.Contains(keep, info.Name) {
			names = append(names, info.Name)
		}
	}
	return deleteConsumers(ctx, names, s.deleteConsumer)
}

func (s *Subsystem) deleteConsumer(ctx context.Context, name string) error {
	return s.js.DeleteConsumer(ctx, StreamName, name) //nolint:wrapcheck // deleteConsumers wraps with the consumer name
}

// deleteConsumers deletes each named consumer with del. It tries each one and
// returns the joined errors. A consumer that is gone already is not an error.
func deleteConsumers(ctx context.Context, names []string, del func(context.Context, string) error) error {
	var errs []error
	for _, name := range names {
		err := del(ctx, name)
		if err == nil || errors.Is(err, jetstream.ErrConsumerNotFound) {
			continue
		}
		errs = append(errs, oops.Code("EVENTBUS_SESSION_CONSUMER_DELETE_FAILED").With("consumer", name).Wrap(err))
	}
	return errors.Join(errs...)
}

// SessionDeleteHook returns the function that the session store calls after
// it deleted a session row. It deletes the consumers of the session that no
// registered connection reads. The deletion runs on its own bounded context,
// so a cancelled request does not stop it. A failure is logged and never
// returned, because the session row is gone already.
func SessionDeleteHook(remover SessionConsumerRemover) func(context.Context, string, []string) {
	return func(ctx context.Context, sessionID string, liveResumeKeys []string) {
		deleteCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sessionDeleteHookTimeout)
		defer cancel()
		if err := remover.DeleteSessionConsumers(deleteCtx, sessionID, liveResumeKeys); err != nil {
			errutil.LogErrorContext(ctx, "session consumers not deleted", err, "session_id", sessionID)
		}
	}
}

var _ SessionConsumerRemover = (*Subsystem)(nil)
