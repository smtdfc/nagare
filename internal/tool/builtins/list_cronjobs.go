package builtins

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/internal/tool/builtins/shared"
)

type ListCronJobsInput struct{}

type ListCronJobsOutput struct {
	CronJobs []shared.CronJobSummary `json:"cronjobs"`
}

var ListCronJobsTool = DefineTool(
	"list_cronjobs",
	"Lists the cronjobs scheduled in the current session",
	func(ctx context.Context, _ *ListCronJobsInput) (ListCronJobsOutput, error) {
		mgr, sessionID, err := shared.ResolveCronJobManager(ctx)
		if err != nil {
			return ListCronJobsOutput{}, err
		}

		jobs, err := mgr.List(ctx, sessionID)
		if err != nil {
			return ListCronJobsOutput{}, err
		}

		summaries := make([]shared.CronJobSummary, 0, len(jobs))
		for _, job := range jobs {
			summaries = append(summaries, shared.ToCronJobSummary(job))
		}

		return ListCronJobsOutput{CronJobs: summaries}, nil
	},
	[]base.ToolCategory{base.Automation},
)
