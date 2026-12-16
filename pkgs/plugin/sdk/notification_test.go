package sdk

import (
	"context"
	"testing"
)

func TestNotifyWithoutConnection(t *testing.T) {
	p := NewPlugin()

	err := p.Notify(context.Background(), NotificationRequest{Title: "Hi", Body: "there"})
	if err == nil {
		t.Fatalf("expected error when notifying without connection, got nil")
	}
}
