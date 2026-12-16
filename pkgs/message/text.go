package message

import (
	"time"

	"github.com/google/uuid"
)

const Text MessageType = "text"

// ConversationSummaryPrefix marks a system text message holding a
// compaction summary.
const ConversationSummaryPrefix = "[Conversation summary]"

//go2ts:enum
type Role string

const (
	User   Role = "user"
	Agent  Role = "agent"
	System Role = "system"
)

type TextMessage struct {
	ID        string      `json:"id"`
	InvokeID  string      `json:"invoke_id"`
	CreatedAt time.Time   `json:"created_at"`
	Type      MessageType `json:"type" go2ts:"value='text'"`
	Content   string      `json:"content"`
	Role      Role        `json:"role"`
}

// GetID implements [Message].
func (t *TextMessage) GetID() string {
	return t.ID
}

// GetCreatedAt implements [Message].
func (t *TextMessage) GetCreatedAt() time.Time {
	return t.CreatedAt
}

// GetInvokeID implements [Message].
func (t *TextMessage) GetInvokeID() string {
	return t.InvokeID
}

// GetType implements [Message].
func (t *TextMessage) GetType() MessageType {
	return t.Type
}

// SetInvokeID implements [Message].
func (t *TextMessage) SetInvokeID(id string) {
	t.InvokeID = id
}

func NewTextMessage(content string, role Role) *TextMessage {
	return &TextMessage{
		ID:        uuid.New().String(),
		InvokeID:  "",
		CreatedAt: time.Now(),
		Type:      Text,
		Content:   content,
		Role:      role,
	}
}
