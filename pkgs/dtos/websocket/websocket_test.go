package websocket

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPayloadJSON(t *testing.T) {
	original := &Payload[ListenConversationPayload]{
		Event:     ListenConversation,
		RequestID: "req-1",
		Data:      ListenConversationPayload{SessionID: "session-1"},
	}
	raw, err := json.Marshal(original)
	require.NoError(t, err)

	assert.JSONEq(t, `{"event":"conversation:listen","request_id":"req-1","data":{"session_id":"session-1"}}`, string(raw))

	var decoded Payload[any]
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, ListenConversation, decoded.Event)
	assert.Equal(t, "req-1", decoded.RequestID)
	require.NotNil(t, decoded.Data)

	data, ok := decoded.Data.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "session-1", data["session_id"])
}

func TestEmptyDataJSON(t *testing.T) {
	raw, err := json.Marshal(&Payload[any]{
		Event:     ListenConversationSuccess,
		RequestID: "req-1",
		Data:      EmptyData,
	})
	require.NoError(t, err)

	assert.JSONEq(t, `{"event":"conversation:listen:success","request_id":"req-1","data":{}}`, string(raw))
}

func TestConversationMessagePayloadJSON(t *testing.T) {
	msg := message.NewTextMessage("hi", message.User)
	msg.SetInvokeID("invoke-1")

	original := &Payload[ConversationMessagePayload]{
		Event:     ConversationMessage,
		RequestID: "invoke-1",
		Data:      ConversationMessagePayload{Message: msg, SessionID: "session-1", Seq: 7},
	}
	raw, err := json.Marshal(original)
	require.NoError(t, err)

	assert.JSONEq(t, `{"event":"conversation:message","request_id":"invoke-1","data":{"message":{"id":"`+msg.GetID()+`","invoke_id":"invoke-1","created_at":"`+msg.GetCreatedAt().Format(time.RFC3339Nano)+`","type":"text","content":"hi","role":"user"},"session_id":"session-1","seq":7}}`, string(raw))
}

func TestEventConstants(t *testing.T) {
	assert.Equal(t, Event("conversation:listen"), ListenConversation)
	assert.Equal(t, Event("conversation:listen:success"), ListenConversationSuccess)
	assert.Equal(t, Event("conversation:listen:error"), ListenConversationError)
	assert.Equal(t, Event("conversation:message"), ConversationMessage)
}
