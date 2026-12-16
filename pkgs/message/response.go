package message

import (
	"time"

	"github.com/google/uuid"
)

const ResponseFailed MessageType = "ResponseFailed"

type ResponseFailedMessage struct {
	ID        string      `json:"id"`
	InvokeID  string      `json:"invoke_id"`
	CreatedAt time.Time   `json:"created_at"`
	Type      MessageType `json:"type" go2ts:"value='ResponseFailed'"`
	Error     string      `json:"error"`
}

func (r *ResponseFailedMessage) GetID() string {
	return r.ID
}

func (r *ResponseFailedMessage) GetCreatedAt() time.Time {
	return r.CreatedAt
}

func (r *ResponseFailedMessage) GetType() MessageType {
	return r.Type
}

func (r *ResponseFailedMessage) GetInvokeID() string {
	return r.InvokeID
}

func (r *ResponseFailedMessage) SetInvokeID(s string) {
	r.InvokeID = s
}

func NewResponseFailedMessage(err string) *ResponseFailedMessage {
	return &ResponseFailedMessage{
		ID:        uuid.New().String(),
		InvokeID:  "",
		CreatedAt: time.Now(),
		Type:      ResponseFailed,
		Error:     err,
	}
}
