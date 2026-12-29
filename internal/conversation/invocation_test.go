package conversation

import (
	"context"
	"testing"

	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInvocationRegistry_FinishCancelsContext(t *testing.T) {
	registry := NewInvocationRegistry(nil, nil)
	invocation, err := registry.Start(context.Background(), InvocationSpec{ID: "invoke-1", SessionID: "session-1"})
	require.NoError(t, err)

	registry.Finish("invoke-1")

	assert.ErrorIs(t, invocation.Context.Err(), context.Canceled)
}

func TestInvocationRegistry_DuplicateStartPreservesOriginal(t *testing.T) {
	registry := NewInvocationRegistry(nil, nil)
	first, err := registry.Start(context.Background(), InvocationSpec{ID: "invoke-1", SessionID: "session-1"})
	require.NoError(t, err)

	second, err := registry.Start(context.Background(), InvocationSpec{ID: "invoke-1", SessionID: "session-2"})

	assert.Nil(t, second)
	assert.Equal(t, apperrors.ErrConversationProcessing, err)
	assert.NoError(t, first.Context.Err())

	assert.True(t, registry.Cancel("invoke-1", "session-1"))
	assert.ErrorIs(t, first.Context.Err(), context.Canceled)
	registry.Finish("invoke-1")
}

func TestInvocationRegistry_CancelRejectsOtherSession(t *testing.T) {
	registry := NewInvocationRegistry(nil, nil)
	invocation, err := registry.Start(context.Background(), InvocationSpec{ID: "invoke-1", SessionID: "session-1"})
	require.NoError(t, err)

	assert.False(t, registry.Cancel("invoke-1", "session-2"))
	assert.NoError(t, invocation.Context.Err())

	assert.True(t, registry.Cancel("invoke-1", "session-1"))
	assert.ErrorIs(t, invocation.Context.Err(), context.Canceled)
	registry.Finish("invoke-1")
}

func TestInvocationRegistry_FinishMissingDoesNotPanic(t *testing.T) {
	registry := NewInvocationRegistry(nil, nil)

	assert.NotPanics(t, func() {
		registry.Finish("missing")
	})
}
