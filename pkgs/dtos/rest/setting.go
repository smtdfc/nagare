package rest

// Conversation settings
const (
	GetConversationSettingsEndpoint    = "/api/v1/settings/conversation"
	GetConversationSettingsMethod      = GET
	UpdateConversationSettingsEndpoint = "/api/v1/settings/conversation"
	UpdateConversationSettingsMethod   = PUT
)

type ConversationSetting struct {
	DefaultChatModel         string `json:"default_chat_model"`
	DefaultChatModelProvider string `json:"default_chat_model_provider"`
	MaxOutputToken           *int   `json:"max_output_token"`

	SummaryModel         string `json:"summary_model"`
	SummaryModelProvider string `json:"summary_model_provider"`
}

type ConversationSettingUpdate struct {
	DefaultChatModel         *string `json:"default_chat_model,omitempty"`
	DefaultChatModelProvider *string `json:"default_chat_model_provider,omitempty"`
	MaxOutputToken           *int    `json:"max_output_token,omitempty"`

	SummaryModel         *string `json:"summary_model,omitempty"`
	SummaryModelProvider *string `json:"summary_model_provider,omitempty"`
}

type GetConversationSettingsResponse struct {
	ConversationSetting *ConversationSetting `json:"conversation_setting"`
}

type UpdateConversationSettingsRequest struct {
	ConversationSetting ConversationSettingUpdate `json:"conversation_setting"`
}

type UpdateConversationSettingsResponse struct {
	ConversationSetting *ConversationSetting `json:"conversation_setting"`
}
