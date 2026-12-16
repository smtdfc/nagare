package rest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConversationSettingJSON(t *testing.T) {
	maxTokens := 4096
	setting := &ConversationSetting{
		DefaultChatModel:         "gpt-4.1",
		DefaultChatModelProvider: "provider-1",
		MaxOutputToken:           &maxTokens,
		SummaryModel:             "gpt-4o-mini",
		SummaryModelProvider:     "provider-2",
	}

	payload, err := json.Marshal(setting)
	require.NoError(t, err)
	assert.JSONEq(t, `{"default_chat_model":"gpt-4.1","default_chat_model_provider":"provider-1","max_output_token":4096,"summary_model":"gpt-4o-mini","summary_model_provider":"provider-2"}`, string(payload))
}

func TestConversationSettingUpdateJSON_OmitsUnchangedFields(t *testing.T) {
	model := "gpt-4.1"
	payload, err := json.Marshal(&UpdateConversationSettingsRequest{
		ConversationSetting: ConversationSettingUpdate{DefaultChatModel: &model},
	})
	require.NoError(t, err)
	assert.JSONEq(t, `{"conversation_setting":{"default_chat_model":"gpt-4.1"}}`, string(payload))
}

func TestConversationSettingsEndpointConstants(t *testing.T) {
	assert.Equal(t, "/api/v1/settings/conversation", GetConversationSettingsEndpoint)
	assert.Equal(t, GET, GetConversationSettingsMethod)
	assert.Equal(t, "/api/v1/settings/conversation", UpdateConversationSettingsEndpoint)
	assert.Equal(t, PUT, UpdateConversationSettingsMethod)
}
