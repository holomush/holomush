// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package eventbus

import (
	"context"
	"errors"
	"testing"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeleteSessionConsumersTriesEachConsumerAndJoinsTheErrors(t *testing.T) {
	failure := errors.New("delete failed")
	var tried []string
	del := func(_ context.Context, name string) error {
		tried = append(tried, name)
		switch name {
		case "session_S_A":
			return failure
		case "session_S_B":
			return jetstream.ErrConsumerNotFound
		}
		return nil
	}

	err := deleteConsumers(context.Background(), []string{"session_S_A", "session_S_B", "session_S_C"}, del)

	assert.Equal(t, []string{"session_S_A", "session_S_B", "session_S_C"}, tried, "each consumer must be tried")
	require.ErrorIs(t, err, failure)
	assert.NotErrorIs(t, err, jetstream.ErrConsumerNotFound, "a consumer that is gone already is not an error")
}
