package builtins

import (
	"context"

	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/internal/tool/builtins/shared"
)

type CreateCronJobInput struct {
	Name     string `json:"name" jsonschema_description:"Short name that identifies the scheduled job."`
	Prompt   string `json:"prompt" jsonschema_description:"Self-contained instruction to execute when the job fires. Write the task itself, never a request to create or schedule another job."`
	CronExpr string `json:"cron_expr" jsonschema_description:"Standard 5-field cron expression (minute hour day-of-month month day-of-week), for example '0 9 * * *' or '*/30 * * * *'. Macros like @daily and @hourly are accepted."`
}

type CreateCronJobOutput struct {
	CronJobID string `json:"cronjob_id"`
}

var CreateCronjobTool = DefineTool(
	"create_cronjob",
	"Creates a recurring job that runs a prompt as a new turn in the current session on a schedule.",
	func(ctx context.Context, input *CreateCronJobInput) (CreateCronJobOutput, error) {
		scoped, ok := ctx.(shared.CronJobContext)
		if !ok {
			return CreateCronJobOutput{}, apperrors.ErrCronJobSessionMissing
		}

		sessionID := scoped.GetSessionID()
		if sessionID == "" {
			return CreateCronJobOutput{}, apperrors.ErrCronJobSessionMissing
		}

		mgr := scoped.GetCronJobMgr()
		if mgr == nil {
			return CreateCronJobOutput{}, apperrors.ErrCreateCronJobFailed
		}

		job, err := mgr.Create(ctx, sessionID, input.Name, input.Prompt, input.CronExpr)
		if err != nil {
			return CreateCronJobOutput{}, err
		}

		if notifier := scoped.GetCronJobNotifier(); notifier != nil {
			notifier.NotifyCreated(ctx, sessionID, scoped.GetInvokeID(), job)
		}

		return CreateCronJobOutput{CronJobID: job.ID}, nil
	},
	[]base.ToolCategory{base.Automation},
)
