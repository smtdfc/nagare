package rest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionJSON(t *testing.T) {
	session := &Session{
		ID:                "session-1",
		Title:             "Chat",
		Type:              SessionTypeUser,
		PluginID:          "plugin-1",
		CurrentModel:      "gpt-4",
		CurrentProviderID: "provider-1",
	}

	payload, err := json.Marshal(session)
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"session-1","title":"Chat","type":"user","plugin_id":"plugin-1","current_model":"gpt-4","current_provider_id":"provider-1"}`, string(payload))
}

func TestSessionJSON_OmitsEmptyPluginID(t *testing.T) {
	payload, err := json.Marshal(&Session{ID: "session-1", Title: "Chat", Type: SessionTypeUser})
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"session-1","title":"Chat","type":"user"}`, string(payload))
}

func TestCreateSessionRequestJSON(t *testing.T) {
	request := &CreateSessionRequest{Session: SessionCreate{Title: "Chat", CurrentModel: "gpt-4", CurrentProviderID: "provider-1"}}
	payload, err := json.Marshal(request)
	require.NoError(t, err)
	assert.JSONEq(t, `{"session":{"title":"Chat","current_model":"gpt-4","current_provider_id":"provider-1"}}`, string(payload))
}

func TestSendMessageJSON(t *testing.T) {
	request := &SendMessageRequest{Message: InputMessage{Text: "hello"}}
	payload, err := json.Marshal(request)
	require.NoError(t, err)
	assert.JSONEq(t, `{"message":{"text":"hello"}}`, string(payload))

	responsePayload, err := json.Marshal(&SendMessageResponse{InvokeID: "invoke-1"})
	require.NoError(t, err)
	assert.JSONEq(t, `{"invoke_id":"invoke-1"}`, string(responsePayload))
}

func TestSendMessageEndpointConstants(t *testing.T) {
	assert.Equal(t, "/api/v1/sessions/:id/send", SendMessageEndpoint)
	assert.Equal(t, POST, SendMessageMethod)
}

func TestCancelInvocationEndpointConstants(t *testing.T) {
	assert.Equal(t, "/api/v1/sessions/:id/invocations/:invoke_id/cancel", CancelInvocationEndpoint)
	assert.Equal(t, POST, CancelInvocationMethod)
}

func TestDeleteSessionResponseJSON(t *testing.T) {
	payload, err := json.Marshal(&ApiResponse[DeleteSessionResponse]{
		IsSuccess: true,
		Data:      DeleteSessionResponse{},
		Error:     nil,
	})
	require.NoError(t, err)
	assert.JSONEq(t, `{"is_success":true,"data":{},"error":null}`, string(payload))
}

func TestSessionEndpointConstants(t *testing.T) {
	assert.Equal(t, "/api/v1/sessions", CreateSessionEndpoint)
	assert.Equal(t, POST, CreateSessionMethod)
	assert.Equal(t, "/api/v1/sessions/:id", GetSessionEndpoint)
	assert.Equal(t, GET, GetSessionMethod)
	assert.Equal(t, GET, ListSessionsMethod)
	assert.Equal(t, PUT, UpdateSessionMethod)
	assert.Equal(t, DELETE, DeleteSessionMethod)
}

func TestCompactSessionResponseJSON(t *testing.T) {
	payload, err := json.Marshal(&CompactSessionResponse{SessionID: "session-1", InvokeID: "invoke-1"})
	require.NoError(t, err)
	assert.JSONEq(t, `{"session_id":"session-1","invoke_id":"invoke-1"}`, string(payload))
}

func TestCompactSessionEndpointConstants(t *testing.T) {
	assert.Equal(t, "/api/v1/sessions/:id/compact", CompactSessionEndpoint)
	assert.Equal(t, POST, CompactSessionMethod)
}
