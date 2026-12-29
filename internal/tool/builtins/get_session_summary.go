package builtins

import (
	"context"
	"fmt"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/internal/tool/builtins/shared"
)

type GetSessionSummaryInput struct {
	SessionID string `json:"session_id" jsonschema_description:"Session to read the latest compaction summary from"`
}

type GetSessionSummaryOutput struct {
	Summary string `json:"summary"`
}

var GetSessionSummaryTool = DefineTool(
	"get_session_summary",
	"Returns the latest compaction summary of a session, or an empty string when the session was never compacted.",
	func(ctx context.Context, input *GetSessionSummaryInput) (GetSessionSummaryOutput, error) {
		if strings.TrimSpace(input.SessionID) == "" {
			return GetSessionSummaryOutput{}, fmt.Errorf("session_id is required")
		}

		mgr, err := shared.ResolveMemoryManager(ctx)
		if err != nil {
			return GetSessionSummaryOutput{}, err
		}

		summary, err := mgr.GetLatestSummary(ctx, input.SessionID)
		if err != nil {
			return GetSessionSummaryOutput{}, err
		}

		return GetSessionSummaryOutput{Summary: summary}, nil
	},
	[]base.ToolCategory{base.Memory},
)
