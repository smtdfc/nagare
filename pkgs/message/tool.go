package message

import (
	"time"

	"github.com/google/uuid"
)

const (
	ToolCall       MessageType = "ToolCall"
	ToolCallResult MessageType = "ToolCallResult"
	ToolPromote    MessageType = "ToolPromote"
)

type ToolCallMessage struct {
	ID        string      `json:"id"`
	InvokeID  string      `json:"invoke_id"`
	CreatedAt time.Time   `json:"created_at"`
	Type      MessageType `json:"type" go2ts:"value='ToolCall'"`

	CallID       string `json:"call_id"`
	Name         string `json:"name"`
	RawArguments string `json:"raw_arguments"`
}

func (t *ToolCallMessage) GetID() string {
	return t.ID
}

func (t *ToolCallMessage) GetCreatedAt() time.Time {
	return t.CreatedAt
}

func (t *ToolCallMessage) GetType() MessageType {
	return t.Type
}

func (t *ToolCallMessage) GetInvokeID() string {
	return t.InvokeID
}

func (t *ToolCallMessage) SetInvokeID(s string) {
	t.InvokeID = s
}

func NewToolCallMessage(callID, name, rawArgs string) *ToolCallMessage {
	return &ToolCallMessage{
		ID:        uuid.New().String(),
		InvokeID:  "",
		CreatedAt: time.Now(),
		Type:      ToolCall,

		CallID:       callID,
		Name:         name,
		RawArguments: rawArgs,
	}
}

type ToolCallResultMessage struct {
	ID        string      `json:"id"`
	InvokeID  string      `json:"invoke_id"`
	CreatedAt time.Time   `json:"created_at"`
	Type      MessageType `json:"type" go2ts:"value='ToolCallResult'"`

	CallID  string `json:"call_id"`
	Name    string `json:"name"`
	Result  string `json:"result"`
	IsError bool   `json:"is_error"`
}

func (t *ToolCallResultMessage) GetID() string {
	return t.ID
}

func (t *ToolCallResultMessage) GetCreatedAt() time.Time {
	return t.CreatedAt
}

func (t *ToolCallResultMessage) GetType() MessageType {
	return t.Type
}

func (t *ToolCallResultMessage) GetInvokeID() string {
	return t.InvokeID
}

func (t *ToolCallResultMessage) SetInvokeID(id string) {
	t.InvokeID = id
}

func NewToolCallResultMessage(callID, name, result string, isError bool) *ToolCallResultMessage {
	return &ToolCallResultMessage{
		ID:        uuid.New().String(),
		InvokeID:  "",
		CreatedAt: time.Now(),
		Type:      ToolCallResult,

		CallID:  callID,
		Name:    name,
		Result:  result,
		IsError: isError,
	}
}

type ToolPromoteMessage struct {
	ID        string      `json:"id"`
	InvokeID  string      `json:"invoke_id"`
	CreatedAt time.Time   `json:"created_at"`
	Type      MessageType `json:"type" go2ts:"value='ToolPromote'"`
	Tools     []string    `json:"tools"`
}

func (m *ToolPromoteMessage) GetID() string {
	return m.ID
}

func (m *ToolPromoteMessage) GetCreatedAt() time.Time {
	return m.CreatedAt
}

func (m *ToolPromoteMessage) GetType() MessageType {
	return m.Type
}

func (m *ToolPromoteMessage) GetInvokeID() string {
	return m.InvokeID
}

func (m *ToolPromoteMessage) SetInvokeID(invokeID string) {
	m.InvokeID = invokeID
}

func NewToolPromoteMessage(tools []string) *ToolPromoteMessage {
	return &ToolPromoteMessage{
		ID:        uuid.New().String(),
		CreatedAt: time.Now(),
		Type:      ToolPromote,
		Tools:     tools,
	}
}
