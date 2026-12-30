package rest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateChannelRequestJSON(t *testing.T) {
	inactive := false
	payload, err := json.Marshal(&UpdateChannelRequest{ID: "channel-1", IsActive: &inactive})
	require.NoError(t, err)
	assert.JSONEq(t, `{"is_active":false}`, string(payload))

	var request UpdateChannelRequest
	require.NoError(t, json.Unmarshal([]byte(`{"allow_messages":true}`), &request))
	assert.Nil(t, request.IsActive)
	require.NotNil(t, request.AllowMessages)
	assert.True(t, *request.AllowMessages)
	assert.Empty(t, request.ID)
}

func TestUpdateChannelResponseJSON(t *testing.T) {
	payload, err := json.Marshal(&UpdateChannelResponse{
		Channel: &Channel{ID: "channel-1", SessionID: "session-1", ExternalID: "telegram:42", IsActive: false, AllowMessages: true},
	})
	require.NoError(t, err)
	assert.JSONEq(t, `{"channel":{"id":"channel-1","session_id":"session-1","external_id":"telegram:42","is_active":false,"allow_messages":true}}`, string(payload))
}

func TestChannelEndpointConstants(t *testing.T) {
	assert.Equal(t, "/api/v1/channels", ListChannelsEndpoint)
	assert.Equal(t, GET, ListChannelsMethod)
	assert.Equal(t, "/api/v1/channels/:id", UpdateChannelEndpoint)
	assert.Equal(t, PATCH, UpdateChannelMethod)
	assert.Equal(t, "/api/v1/channels/:id", DeleteChannelEndpoint)
	assert.Equal(t, DELETE, DeleteChannelMethod)
}
