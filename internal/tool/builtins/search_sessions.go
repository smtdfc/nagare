package builtins

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/internal/tool/builtins/shared"
)

type SearchSessionsInput struct {
	Query string `json:"query" jsonschema_description:"Keywords matching session titles or recent message content"`
	Limit int    `json:"limit,omitempty" jsonschema_description:"Maximum sessions to return (default 10, max 50)"`
}

type SessionSearchHitOutput struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SearchSessionsOutput struct {
	Sessions []SessionSearchHitOutput `json:"sessions"`
}

var SearchSessionsTool = DefineTool(
	"search_sessions",
	"Finds sessions whose title or message content matches keywords, most recently updated first.",
	func(ctx context.Context, input *SearchSessionsInput) (SearchSessionsOutput, error) {
		if strings.TrimSpace(input.Query) == "" {
			return SearchSessionsOutput{}, fmt.Errorf("query is required")
		}

		mgr, err := shared.ResolveMemoryManager(ctx)
		if err != nil {
			return SearchSessionsOutput{}, err
		}

		hits, err := mgr.SearchSessions(ctx, input.Query, input.Limit)
		if err != nil {
			return SearchSessionsOutput{}, err
		}

		output := make([]SessionSearchHitOutput, len(hits))
		for i, hit := range hits {
			output[i] = SessionSearchHitOutput{
				ID:        hit.ID,
				Title:     hit.Title,
				UpdatedAt: hit.UpdatedAt,
			}
		}

		return SearchSessionsOutput{Sessions: output}, nil
	},
	[]base.ToolCategory{base.Memory},
)
