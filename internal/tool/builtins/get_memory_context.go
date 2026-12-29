package builtins

import (
	"context"
	"fmt"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/internal/tool/builtins/shared"
)

type GetMemoryContextInput struct {
	MessageID string `json:"message_id" jsonschema_description:"Message to center the context window on, usually from search_memory"`
	Before    int    `json:"before,omitempty" jsonschema_description:"Messages to include before the target (default 2, max 10)"`
	After     int    `json:"after,omitempty" jsonschema_description:"Messages to include after the target (default 2, max 10)"`
}

type GetMemoryContextOutput struct {
	Messages []shared.MemoryContextEntry `json:"messages"`
}

const (
	defaultMemoryContextWindow = 2
	maxMemoryContextWindow     = 10
)

func clampMemoryWindow(name string, count int) (int, error) {
	if count < 0 {
		return 0, fmt.Errorf("%s must not be negative", name)
	}
	if count == 0 {
		return defaultMemoryContextWindow, nil
	}
	if count > maxMemoryContextWindow {
		return maxMemoryContextWindow, nil
	}
	return count, nil
}

var GetMemoryContextTool = DefineTool(
	"get_memory_context",
	"Returns the messages around a recalled message in the same session, oldest first, so a search hit can be read in context without loading the whole session.",
	func(ctx context.Context, input *GetMemoryContextInput) (GetMemoryContextOutput, error) {
		if strings.TrimSpace(input.MessageID) == "" {
			return GetMemoryContextOutput{}, fmt.Errorf("message_id is required")
		}

		before, err := clampMemoryWindow("before", input.Before)
		if err != nil {
			return GetMemoryContextOutput{}, err
		}
		after, err := clampMemoryWindow("after", input.After)
		if err != nil {
			return GetMemoryContextOutput{}, err
		}

		mgr, err := shared.ResolveMemoryManager(ctx)
		if err != nil {
			return GetMemoryContextOutput{}, err
		}

		messages, err := mgr.GetContextAround(ctx, input.MessageID, before, after)
		if err != nil {
			return GetMemoryContextOutput{}, err
		}

		entries := make([]shared.MemoryContextEntry, len(messages))
		for i, msg := range messages {
			entries[i] = shared.ToMemoryContextEntry(msg)
		}

		return GetMemoryContextOutput{Messages: entries}, nil
	},
	[]base.ToolCategory{base.Memory},
)
