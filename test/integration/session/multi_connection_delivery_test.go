// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

//go:build integration

package session_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2" //nolint:revive // ginkgo convention
	. "github.com/onsi/gomega"    //nolint:revive // gomega convention

	"github.com/holomush/holomush/internal/testsupport/integrationtest"
	"github.com/holomush/holomush/internal/ulidgen"
)

// These specs run the production Subscribe handler against the real event
// bus. Two streams of one session model two browser tabs. They carry no
// matrix-row marker: they are about event delivery, and the session-lifecycle
// matrix has no cell for it.
var _ = Describe("Two connections on one session", func() {
	const marker = "multiconn-marker"

	var (
		ctx context.Context
		ts  *integrationtest.Server
	)

	BeforeEach(func() {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), 60*time.Second)
		DeferCleanup(cancel)
		ts = lifecycleHarness()
	})

	// emit publishes one marker event to the location stream of the session.
	emit := func(sess *integrationtest.Session, text string) {
		GinkgoHelper()
		Expect(sess.EmitDirectEvent(ctx, "location."+sess.LocationID.String(), marker,
			[]byte(`{"message":"`+text+`"}`))).To(Succeed())
	}

	It("delivers every event to both tabs of one session, and a second tab that duplicates a resume key still leaves the first tab its events", func() {
		sess := ts.ConnectGuest(ctx)
		firstKey := ulidgen.New().String()
		firstTab := sess.OpenExtraStream(ctx, firstKey)
		Expect(firstTab.ResumeKey()).To(Equal(firstKey))

		emit(sess, "one")

		// Under one shared consumer, JetStream gives the event to only one
		// of the two streams, and the other wait ends at the context deadline.
		Expect(sess.WaitForEvent(ctx, marker).GetId()).
			To(Equal(firstTab.WaitForEvent(ctx, marker).GetId()))

		// A duplicated tab presents the key of the first tab. Its consumer
		// starts after the acknowledged position of the first tab, so that
		// position must hold event one before the duplicate opens.
		ts.AwaitConsumerAcked(ctx, sess.SessionID, firstKey)
		duplicate := sess.OpenExtraStream(ctx, firstKey)
		Expect(duplicate.ResumeKey()).NotTo(Equal(firstKey),
			"core must assign another key while the first tab holds its key")

		emit(sess, "two")

		second := firstTab.WaitForEvent(ctx, marker)
		Expect(duplicate.WaitForEvent(ctx, marker).GetId()).To(Equal(second.GetId()))
		Expect(sess.WaitForEvent(ctx, marker).GetId()).To(Equal(second.GetId()))

		// The end of the duplicate must leave the first tab its consumer.
		duplicate.Close()
		emit(sess, "three")

		Expect(firstTab.WaitForEvent(ctx, marker).GetId()).To(Equal(sess.WaitForEvent(ctx, marker).GetId()))
	})

	It("deletes the consumers of a session that ends and keeps the consumers of another session", func() {
		ending := ts.ConnectGuest(ctx)
		endingTab := ending.OpenExtraStream(ctx, ulidgen.New().String())
		other := ts.ConnectGuest(ctx)
		other.OpenExtraStream(ctx, ulidgen.New().String())
		Expect(ts.SessionConsumerNames(ctx, ending.SessionID)).To(HaveLen(2))
		Expect(ts.SessionConsumerNames(ctx, other.SessionID)).To(HaveLen(2))

		// Logout deletes the session row. The second tab is still registered
		// at that moment, so its consumer stays until its stream ends.
		ending.Logout(ctx)
		Expect(ts.SessionConsumerNames(ctx, ending.SessionID)).To(HaveLen(1),
			"the consumer of the closed transport must go with the session row")
		endingTab.Close()

		Expect(ts.SessionConsumerNames(ctx, ending.SessionID)).To(BeEmpty())
		Expect(ts.SessionConsumerNames(ctx, other.SessionID)).To(HaveLen(2))
	})
})
