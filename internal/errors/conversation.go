package apperrors

var (
	ErrMessageNotFound        = NewError("Message not found", 404)
	ErrConversationProcessing = NewError("The conversation is currently being processed. No further messages can be sent at this time.", 400)
	ErrSaveMessagesFailed     = NewError("Cannot save messages to the session at this time", 400)
	ErrGetHistoryFailed       = NewError("Cannot get the conversation history at this time", 400)

	ErrAcquireAgentFailed        = NewError("Cannot acquire an agent at this time", 400)
	ErrStartInvocationFailed     = NewError("Cannot start the conversation invocation at this time", 400)
	ErrPrepareConversationFailed = NewError("Cannot prepare the conversation at this time", 400)
	ErrChatModelProviderNotSet   = NewError("Chat model provider has not been set up. Please configure it before use.", 400)
	ErrChatModelNotSet           = NewError("Chat model has not been set up. Please set it up before use.", 400)
	ErrGetAdapterFailed          = NewError("Cannot get the model adapter at this time", 400)
	ErrInvokeAgentFailed         = NewError("Cannot invoke the agent at this time", 400)
	ErrNothingToCompact          = NewError("Conversation is too short to compact", 400)
	ErrCompactConversationFailed = NewError("Cannot compact the conversation at this time", 400)
)
