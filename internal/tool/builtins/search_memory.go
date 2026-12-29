package builtins

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/internal/tool/builtins/shared"
)

type SearchMemoryInput struct {
	Query     string `json:"query" jsonschema_description:"Keywords to search for in past conversations. All words must match; diacritics are optional."`
	SessionID string `json:"session_id,omitempty" jsonschema_description:"Restrict the search to one session"`
	Limit     int    `json:"limit,omitempty" jsonschema_description:"Maximum hits to return (default 10, max 50)"`
	After     string `json:"after,omitempty" jsonschema_description:"Only messages after this RFC3339 timestamp"`
	Before    string `json:"before,omitempty" jsonschema_description:"Only messages before this RFC3339 timestamp"`
}

type MemoryHitOutput struct {
	MessageID    string    `json:"message_id"`
	SessionID    string    `json:"session_id"`
	SessionTitle string    `json:"session_title,omitempty"`
	Type         string    `json:"type"`
	Role         string    `json:"role,omitempty"`
	Snippet      string    `json:"snippet"`
	CreatedAt    time.Time `json:"created_at"`
}

type SearchMemoryOutput struct {
	Hits []MemoryHitOutput `json:"hits"`
}

var SearchMemoryTool = DefineTool(
	"search_memory",
	"Searches past conversations (including compacted-away messages) by keywords and returns ranked snippets with their session and time.",
	func(ctx context.Context, input *SearchMemoryInput) (SearchMemoryOutput, error) {
		if strings.TrimSpace(input.Query) == "" {
			return SearchMemoryOutput{}, fmt.Errorf("query is required")
		}

		mgr, err := shared.ResolveMemoryManager(ctx)
		if err != nil {
			return SearchMemoryOutput{}, err
		}

		after, err := parseMemoryTime(input.After)
		if err != nil {
			return SearchMemoryOutput{}, err
		}
		before, err := parseMemoryTime(input.Before)
		if err != nil {
			return SearchMemoryOutput{}, err
		}

		hits, err := mgr.SearchMemory(ctx, domains.MemoryFilter{
			Query:     input.Query,
			SessionID: input.SessionID,
			Limit:     input.Limit,
			After:     after,
			Before:    before,
		})
		if err != nil {
			return SearchMemoryOutput{}, err
		}

		output := make([]MemoryHitOutput, len(hits))
		for i, hit := range hits {
			output[i] = MemoryHitOutput{
				MessageID:    hit.MessageID,
				SessionID:    hit.SessionID,
				SessionTitle: hit.SessionTitle,
				Type:         hit.Type,
				Role:         hit.Role,
				Snippet:      hit.Snippet,
				CreatedAt:    hit.CreatedAt,
			}
		}

		return SearchMemoryOutput{Hits: output}, nil
	},
	[]base.ToolCategory{base.Memory},
)

func parseMemoryTime(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, fmt.Errorf("invalid timestamp %q: use RFC3339", value)
	}

	return &parsed, nil
}
