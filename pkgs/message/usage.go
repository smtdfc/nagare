package message

import (
	"time"

	"github.com/google/uuid"
)

const TokenUsage MessageType = "TokenUsage"

const (
	TokenUsageStatusCompleted  = "completed"
	TokenUsageStatusIncomplete = "incomplete"
	TokenUsageStatusFailed     = "failed"
)

type TokenUsageData struct {
	Model            string `json:"model"`
	Status           string `json:"status"`
	InputTokens      int64  `json:"input_tokens"`
	CachedTokens     int64  `json:"cached_tokens"`
	CacheWriteTokens int64  `json:"cache_write_tokens"`
	OutputTokens     int64  `json:"output_tokens"`
	ReasoningTokens  int64  `json:"reasoning_tokens"`
	TotalTokens      int64  `json:"total_tokens"`
}

type TokenUsageMessage struct {
	ID        string         `json:"id"`
	InvokeID  string         `json:"invoke_id"`
	CreatedAt time.Time      `json:"created_at"`
	Type      MessageType    `json:"type" go2ts:"value='TokenUsage'"`
	SessionID string         `json:"session_id"`
	Usage     TokenUsageData `json:"usage"`
}

func (r *TokenUsageMessage) GetID() string {
	return r.ID
}

func (r *TokenUsageMessage) GetCreatedAt() time.Time {
	return r.CreatedAt
}

func (r *TokenUsageMessage) GetType() MessageType {
	return r.Type
}

func (r *TokenUsageMessage) GetInvokeID() string {
	return r.InvokeID
}

func (r *TokenUsageMessage) SetInvokeID(s string) {
	r.InvokeID = s
}

func NewTokenUsageMessage(usage TokenUsageData) *TokenUsageMessage {
	return &TokenUsageMessage{
		ID:        uuid.New().String(),
		InvokeID:  "",
		CreatedAt: time.Now(),
		Type:      TokenUsage,
		Usage:     usage,
	}
}
