package queues

import (
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

const pluginMessageQueueSize = 512

type PluginConversationChunk struct {
	InvokeID  string
	SessionID string
	ChannelID string
	PluginID  string
	Role      string
	Chunk     message.Message
}

type PluginMessageQueue = *Queue[PluginConversationChunk]

// @Injectable
func NewPluginMessageQueue() PluginMessageQueue {
	return New[PluginConversationChunk](pluginMessageQueueSize)
}
