package rest

import (
	"time"

	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

// Get user conversation history
const (
	GetHistoryEndpoint = "/api/v1/sessions/:id/history"
	GetHistoryMethod   = GET
)

type GetHistoryRequest struct {
	ID     string  `json:"id"`
	Cursor *string `json:"cursor,omitempty"`
}

type GetHistoryResponse struct {
	Messages []message.Message `json:"messages"`
}

// Get a conversation snapshot
const (
	GetConversationSnapshotEndpoint = "/api/v1/sessions/:id/snapshot"
	GetConversationSnapshotMethod   = GET
)

type GetConversationSnapshotRequest struct {
	ID       string `json:"-"`
	AfterSeq *int64 `json:"-"`
}

type ActiveInvocation struct {
	InvokeID  string     `json:"invoke_id"`
	Kind      string     `json:"kind"`
	Status    string     `json:"status"`
	LastSeq   int64      `json:"last_seq"`
	StartedAt *time.Time `json:"started_at"`
}

type GetConversationSnapshotResponse struct {
	Messages         []message.Message `json:"messages"`
	ActiveInvocation *ActiveInvocation `json:"active_invocation"`
}

// Send message
const (
	SendMessageEndpoint = "/api/v1/sessions/:id/send"
	SendMessageMethod   = POST
)

type InputMessage struct {
	Text        string   `json:"text"`
	ResourceIDs []string `json:"resource_ids,omitempty"`
}

type SendMessageRequest struct {
	ID      string       `json:"-"`
	Message InputMessage `json:"message"`
}

type SendMessageResponse struct {
	InvokeID string `json:"invoke_id"`
}

// Cancel invocation
const (
	CancelInvocationEndpoint = "/api/v1/sessions/:id/invocations/:invoke_id/cancel"
	CancelInvocationMethod   = POST
)

type CancelInvocationRequest struct {
	ID       string `json:"-"`
	InvokeID string `json:"-"`
}

type CancelInvocationResponse struct{}
