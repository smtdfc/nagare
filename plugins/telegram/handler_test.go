package main

import (
	"testing"
	"time"

	"github.com/mymmrac/telego"
)

func TestTelegramHandlerChunkParsing(t *testing.T) {
	tp := &TelegramPlugin{
		channels:     make(map[string]struct{}),
		idleTimers:   make(map[string]*time.Timer),
		queues:       make(map[string][]telego.Update),
		isProcessing: make(map[string]bool),
	}

	// Test malformed chunk does not panic
	tp.OnReceivedChatMessage("12345", `{invalid_chunk`)

	// Test TextMessage chunk accumulation (agent role only)
	validChunk := `{"type":"text","role":"agent","content":"Hello world"}`
	tp.OnReceivedChatMessage("12345", validChunk)
	buf := tp.getOrCreateBuffer("12345")
	if buf.String() != "Hello world" {
		t.Fatalf("expected buffered content 'Hello world', got %q", buf.String())
	}

	// The user's own message echoed back by the host must not be buffered
	tp.OnReceivedChatMessage("12345", `{"type":"text","role":"user","content":"my own message"}`)
	if buf.String() != "Hello world" {
		t.Fatalf("expected buffered content to stay 'Hello world', got %q", buf.String())
	}
}
