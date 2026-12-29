package builtins

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/internal/tool/builtins/shared"
)

type DeleteCronJobInput struct {
	ID string `json:"id" jsonschema_description:"ID of the cronjob to delete, from list_cronjobs"`
}

type DeleteCronJobOutput struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

var DeleteCronJobTool = DefineTool(
	"delete_cronjob",
	"Deletes a cronjob scheduled in the current session",
	func(ctx context.Context, input *DeleteCronJobInput) (DeleteCronJobOutput, error) {
		mgr, sessionID, err := shared.ResolveCronJobManager(ctx)
		if err != nil {
			return DeleteCronJobOutput{}, err
		}

		if err := shared.FindSessionCronJob(ctx, mgr, sessionID, input.ID); err != nil {
			return DeleteCronJobOutput{}, err
		}

		if err := mgr.Delete(ctx, input.ID); err != nil {
			return DeleteCronJobOutput{}, err
		}

		return DeleteCronJobOutput{ID: input.ID, Deleted: true}, nil
	},
	[]base.ToolCategory{base.Automation},
)
