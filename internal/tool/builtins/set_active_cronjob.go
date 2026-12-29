package builtins

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/internal/tool/builtins/shared"
)

type SetActiveCronJobInput struct {
	ID       string `json:"id" jsonschema_description:"ID of the cronjob to pause or resume, from list_cronjobs"`
	IsActive bool   `json:"is_active" jsonschema_description:"true to resume the cronjob, false to pause it"`
}

type SetActiveCronJobOutput struct {
	ID       string `json:"id"`
	IsActive bool   `json:"is_active"`
}

var SetActiveCronJobTool = DefineTool(
	"set_active_cronjob",
	"Pauses or resumes a cronjob scheduled in the current session",
	func(ctx context.Context, input *SetActiveCronJobInput) (SetActiveCronJobOutput, error) {
		mgr, sessionID, err := shared.ResolveCronJobManager(ctx)
		if err != nil {
			return SetActiveCronJobOutput{}, err
		}

		if err := shared.FindSessionCronJob(ctx, mgr, sessionID, input.ID); err != nil {
			return SetActiveCronJobOutput{}, err
		}

		updated, err := mgr.SetActive(ctx, input.ID, input.IsActive)
		if err != nil {
			return SetActiveCronJobOutput{}, err
		}

		return SetActiveCronJobOutput{ID: updated.ID, IsActive: updated.IsActive}, nil
	},
	[]base.ToolCategory{base.Automation},
)
