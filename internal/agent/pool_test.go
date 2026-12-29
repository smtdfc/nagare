package agent

import (
	"context"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/configuration"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgentPool_AcquireReleaseResetsAgent(t *testing.T) {
	pool := NewAgentPool(&configuration.Configuration{AgentPoolSize: 1}, logger.NewLogger())

	a, err := pool.Acquire(context.Background())
	require.NoError(t, err)
	require.NotNil(t, a)
	a.State.AppendMessages([]message.Message{message.NewTextMessage("pending", message.User)})
	a.OnComplete = func() {}

	pool.Release(a)
	reused, err := pool.Acquire(context.Background())
	require.NoError(t, err)
	assert.Same(t, a, reused)
	assert.NotNil(t, reused.State)
	assert.Nil(t, reused.OnComplete)
	assert.Empty(t, reused.State.PendingMessage)
}

func TestAgentPool_AcquireReturnsContextErrorWhenExhausted(t *testing.T) {
	pool := NewAgentPool(&configuration.Configuration{AgentPoolSize: 1}, logger.NewLogger())
	_, err := pool.Acquire(context.Background())
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := pool.Acquire(ctx)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestAgentPool_ClampsNonPositiveSize(t *testing.T) {
	for _, size := range []int{0, -3} {
		pool := NewAgentPool(&configuration.Configuration{AgentPoolSize: size}, logger.NewLogger())
		a, err := pool.Acquire(context.Background())
		require.NoError(t, err)
		require.NotNil(t, a)
		pool.Release(a)
	}
}
