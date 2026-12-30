package ws

import (
	"testing"

	dtos "github.com/nagare-agent/nagare/v2/pkgs/dtos/websocket"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/olahol/melody"
	"github.com/stretchr/testify/require"
)

// NewWebsocketCoordinator with a nil ConversationHandler must still produce a
// usable coordinator whose Start() is a no-op instead of nil-dereferencing
// the handler.
func TestCoordinator_Start_SkipsRegistrationWhenHandlerMissing(t *testing.T) {
	m := melody.New()
	coordinator := NewWebsocketCoordinator(m, nil, logger.NewLogger())

	require.NotPanics(t, func() {
		coordinator.Start()
	})

	// A handler-less coordinator must not register a nil OnListen.
	coordinator.mu.RLock()
	_, registered := coordinator.handlers[dtos.ListenConversation]
	coordinator.mu.RUnlock()
	require.False(t, registered, "Start must not register a nil conversation handler")
}
