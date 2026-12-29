package shared

import (
	"context"
	"time"

	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/memory"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

type MemoryContext interface {
	GetMemoryMgr() *memory.Manager
}

func ResolveMemoryManager(ctx context.Context) (*memory.Manager, error) {
	scoped, ok := ctx.(MemoryContext)
	if !ok {
		return nil, apperrors.ErrMemoryManagerUnavailable
	}

	mgr := scoped.GetMemoryMgr()
	if mgr == nil {
		return nil, apperrors.ErrMemoryManagerUnavailable
	}

	return mgr, nil
}

const memoryContextContentRunes = 2000

func TruncateMemoryContent(content string) string {
	runes := []rune(content)
	if len(runes) <= memoryContextContentRunes {
		return content
	}
	return string(runes[:memoryContextContentRunes]) + "…"
}

func MemoryMessageContent(msg message.Message) string {
	switch t := msg.(type) {
	case *message.TextMessage:
		return TruncateMemoryContent(t.Content)
	case *message.FileMessage:
		return TruncateMemoryContent(t.Content)
	case *message.ToolCallMessage:
		return TruncateMemoryContent(t.Name + " " + t.RawArguments)
	case *message.ToolCallResultMessage:
		return TruncateMemoryContent(t.Result)
	case *message.CronJobTriggerMessage:
		return TruncateMemoryContent(t.Prompt)
	}
	return ""
}

func MemoryMessageRole(msg message.Message) string {
	switch v := msg.(type) {
	case *message.TextMessage:
		return string(v.Role)
	case *message.FileMessage:
		return string(v.Role)
	}
	return ""
}

type MemoryContextEntry struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Role      string    `json:"role,omitempty"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func ToMemoryContextEntry(msg message.Message) MemoryContextEntry {
	return MemoryContextEntry{
		ID:        msg.GetID(),
		Type:      string(msg.GetType()),
		Role:      MemoryMessageRole(msg),
		Content:   MemoryMessageContent(msg),
		CreatedAt: msg.GetCreatedAt(),
	}
}
