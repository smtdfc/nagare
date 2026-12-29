package queues

import (
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

const chunkQueueSize = 1024

type ConversationMessageChunk struct {
	InvokeID  string
	SessionID string
	Seq       int64
	Role      string
	Chunk     message.Message
}

type ConversationMessageQueue = *Queue[ConversationMessageChunk]

// @Injectable
func NewConversationMessageQueue() ConversationMessageQueue {
	return New[ConversationMessageChunk](chunkQueueSize)
}
