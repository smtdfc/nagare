package domains

type ConversationSetting struct {
	DefaultChatModel         string
	DefaultChatModelProvider string
	MaxOutputToken           *int

	SummaryModel         string
	SummaryModelProvider string
}

type ConversationSettingUpdate struct {
	DefaultChatModel         *string
	DefaultChatModelProvider *string
	MaxOutputToken           *int

	SummaryModel         *string
	SummaryModelProvider *string
}
