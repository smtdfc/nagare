package eventbus

import "github.com/nagare-agent/nagare/v2/pkgs/message"

type Payload struct {
	Data any
}

type ConversationRole = string

const (
	ConversationRoleUser   ConversationRole = "user"
	ConversationRolePlugin ConversationRole = "plugin"
)

const SendConversationMessageEvent = "eventbus:conversation:send"

const CompactConversationEvent = "eventbus:conversation:compact"

const ApprovalEvent = "eventbus:hil:approval"

type Approval struct {
	RequestID string
	Approved  bool
	Reason    string
	SessionID string
	PluginID  string
	ChannelID string
}

type SendConversationMessage struct {
	InvokeID  string
	SessionID string
	ChannelID string
	Role      ConversationRole
	Message   []message.Message
}

type CompactConversation struct {
	InvokeID  string
	SessionID string
}
