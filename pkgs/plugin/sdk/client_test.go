package sdk

import (
	"context"
	"testing"
	"time"

	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
)

func TestPluginClientNewAndHandleEvent(t *testing.T) {
	p := NewPlugin()
	if p == nil {
		t.Fatalf("expected non-nil PluginClient")
	}

	received := false
	p.OnReceivedChatMessage = func(channelID, chunk string) {
		if channelID == "chan-1" && chunk == "test chunk" {
			received = true
		}
	}

	// Test dispatching ReceivedChatMessageEvent
	payload := &contracts.Payload[any]{
		Event: contracts.ReceivedChatMessageEvent,
		Data: map[string]interface{}{
			"channelID": "chan-1",
			"message":   "test chunk",
		},
	}
	p.handleEvent(payload)

	if !received {
		t.Fatalf("expected OnReceivedChatMessage to be invoked")
	}

	// Test Start with invalid socket path returns error
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	p.ConnectConfig.SocketPath = "/non/existent/path/socket.sock"
	err := p.Start(ctx, func() {})
	if err == nil {
		t.Fatalf("expected start error on invalid socket path, got nil")
	}
}
