package rest

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetHistoryRequestJSON(t *testing.T) {
	cursor := "message-1"
	payload, err := json.Marshal(&GetHistoryRequest{ID: "session-1", Cursor: &cursor})
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"session-1","cursor":"message-1"}`, string(payload))
}

func TestGetHistoryEndpointConstants(t *testing.T) {
	assert.Equal(t, "/api/v1/sessions/:id/history", GetHistoryEndpoint)
	assert.Equal(t, GET, GetHistoryMethod)
}

func TestGetHistoryResponseJSON(t *testing.T) {
	text := message.NewTextMessage("hello", message.User)
	payload, err := json.Marshal(&GetHistoryResponse{Messages: []message.Message{text}})
	require.NoError(t, err)
	assert.JSONEq(t, `{"messages":[{"id":"`+text.ID+`","invoke_id":"","created_at":"`+text.GetCreatedAt().Format(time.RFC3339Nano)+`","type":"text","content":"hello","role":"user"}]}`, string(payload))
}
