package message

import (
	"time"

	"github.com/google/uuid"
)

const Reasoning MessageType = "Reasoning"

type ReasoningMessage struct {
	ID        string      `json:"id"`
	InvokeID  string      `json:"invoke_id"`
	CreatedAt time.Time   `json:"created_at"`
	Type      MessageType `json:"type" go2ts:"value='Reasoning'"`
	Content   string      `json:"content"`
}

func (r *ReasoningMessage) GetID() string {
	return r.ID
}

func (r *ReasoningMessage) GetCreatedAt() time.Time {
	return r.CreatedAt
}

func (r *ReasoningMessage) GetType() MessageType {
	return r.Type
}

func (r *ReasoningMessage) GetInvokeID() string {
	return r.InvokeID
}

func (r *ReasoningMessage) SetInvokeID(s string) {
	r.InvokeID = s
}

func NewReasoningMessage(content string) *ReasoningMessage {
	return &ReasoningMessage{
		ID:        uuid.New().String(),
		InvokeID:  "",
		CreatedAt: time.Now(),
		Type:      Reasoning,
		Content:   content,
	}
}
