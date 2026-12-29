package websocket

import "github.com/nagare-agent/nagare/v2/pkgs/message"

const (
	ListenConversation          Event = "conversation:listen"
	ListenConversationSuccess   Event = "conversation:listen:success"
	ListenConversationError     Event = "conversation:listen:error"
	UnlistenConversation        Event = "conversation:unlisten"
	UnlistenConversationSuccess Event = "conversation:unlisten:success"
	UnlistenConversationError   Event = "conversation:unlisten:error"
	ConversationMessage         Event = "conversation:message"
)

type ListenConversationPayload struct {
	SessionID string `json:"session_id"`
}

type ListenConversationErrorPayload struct {
	Cause string `json:"cause"`
}

type UnlistenConversationPayload struct {
	SessionID string `json:"session_id"`
}

type UnlistenConversationErrorPayload struct {
	Cause string `json:"cause"`
}

type ConversationMessagePayload struct {
	Message   message.Message `json:"message"`
	SessionID string          `json:"session_id"`
	Seq       int64           `json:"seq"`
}
