package message

import (
	"time"

	"github.com/google/uuid"
)

const (
	AgentStarted         MessageType = "AgentStarted"
	AgentEnded           MessageType = "AgentEnded"
	AgentInvocationError MessageType = "AgentInvocationError"
)

type AgentStartedMessage struct {
	ID        string      `json:"id"`
	InvokeID  string      `json:"invoke_id"`
	CreatedAt time.Time   `json:"created_at"`
	Type      MessageType `json:"type" go2ts:"value='AgentStarted'"`
}

// GetID implements [Message].
func (a *AgentStartedMessage) GetID() string {
	return a.ID
}

// GetCreatedAt implements [Message].
func (a *AgentStartedMessage) GetCreatedAt() time.Time {
	return a.CreatedAt
}

// GetInvokeID implements [Message].
func (a *AgentStartedMessage) GetInvokeID() string {
	return a.InvokeID
}

// GetType implements [Message].
func (a *AgentStartedMessage) GetType() MessageType {
	return a.Type
}

// SetInvokeID implements [Message].
func (a *AgentStartedMessage) SetInvokeID(id string) {
	a.InvokeID = id
}

func NewAgentStartedMessage() *AgentStartedMessage {
	return &AgentStartedMessage{
		ID:        uuid.New().String(),
		Type:      AgentStarted,
		InvokeID:  "",
		CreatedAt: time.Now(),
	}
}

type AgentEndedMessage struct {
	ID          string      `json:"id"`
	InvokeID    string      `json:"invoke_id"`
	CreatedAt   time.Time   `json:"created_at"`
	Type        MessageType `json:"type" go2ts:"value='AgentEnded'"`
	IsSuccess   bool        `json:"is_success"`
	Error       string      `json:"error"`
	ExecuteTime float64     `json:"execute_time"`
}

// GetID implements [Message].
func (a *AgentEndedMessage) GetID() string {
	return a.ID
}

// GetCreatedAt implements [Message].
func (a *AgentEndedMessage) GetCreatedAt() time.Time {
	return a.CreatedAt
}

// GetInvokeID implements [Message].
func (a *AgentEndedMessage) GetInvokeID() string {
	return a.InvokeID
}

// GetType implements [Message].
func (a *AgentEndedMessage) GetType() MessageType {
	return a.Type
}

// SetInvokeID implements [Message].
func (a *AgentEndedMessage) SetInvokeID(id string) {
	a.InvokeID = id
}

func NewAgentEndedMessage(
	isSuccess bool,
	executeTime float64,
	err string,
) *AgentEndedMessage {
	return &AgentEndedMessage{
		ID:          uuid.New().String(),
		InvokeID:    "",
		CreatedAt:   time.Now(),
		Type:        AgentEnded,
		IsSuccess:   isSuccess,
		ExecuteTime: executeTime,
		Error:       err,
	}
}

type AgentInvocationErrorMessage struct {
	ID        string      `json:"id"`
	InvokeID  string      `json:"invoke_id"`
	CreatedAt time.Time   `json:"created_at"`
	Type      MessageType `json:"type" go2ts:"value='AgentInvocationError'"`
	Error     string      `json:"error"`
}

// GetID implements [Message].
func (a *AgentInvocationErrorMessage) GetID() string {
	return a.ID
}

// GetCreatedAt implements [Message].
func (a *AgentInvocationErrorMessage) GetCreatedAt() time.Time {
	return a.CreatedAt
}

// GetInvokeID implements [Message].
func (a *AgentInvocationErrorMessage) GetInvokeID() string {
	return a.InvokeID
}

// GetType implements [Message].
func (a *AgentInvocationErrorMessage) GetType() MessageType {
	return a.Type
}

// SetInvokeID implements [Message].
func (a *AgentInvocationErrorMessage) SetInvokeID(id string) {
	a.InvokeID = id
}

func NewAgentInvocationErrorMessage(err string) *AgentInvocationErrorMessage {
	return &AgentInvocationErrorMessage{
		ID:        uuid.New().String(),
		InvokeID:  "",
		CreatedAt: time.Now(),
		Type:      AgentInvocationError,
		Error:     err,
	}
}
