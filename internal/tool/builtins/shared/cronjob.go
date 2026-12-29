package shared

import (
	"context"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/cronjob"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
)

type CronJobContext interface {
	GetSessionID() string
	GetInvokeID() string
	GetCronJobMgr() *cronjob.Manager
	GetCronJobNotifier() *cronjob.Notifier
}

func ResolveCronJobManager(ctx context.Context) (*cronjob.Manager, string, error) {
	scoped, ok := ctx.(CronJobContext)
	if !ok {
		return nil, "", apperrors.ErrCronJobSessionMissing
	}

	sessionID := scoped.GetSessionID()
	if sessionID == "" {
		return nil, "", apperrors.ErrCronJobSessionMissing
	}

	mgr := scoped.GetCronJobMgr()
	if mgr == nil {
		return nil, "", apperrors.ErrCreateCronJobFailed
	}

	return mgr, sessionID, nil
}

type CronJobSummary struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Prompt      string     `json:"prompt"`
	CronExpr    string     `json:"cron_expr"`
	IsActive    bool       `json:"is_active"`
	Status      string     `json:"status"`
	NextRunTime *time.Time `json:"next_run_time"`
	LastRunTime *time.Time `json:"last_run_time"`
}

func ToCronJobSummary(job *domains.CronJob) CronJobSummary {
	return CronJobSummary{
		ID:          job.ID,
		Name:        job.Name,
		Prompt:      job.Prompt,
		CronExpr:    job.CronExpr,
		IsActive:    job.IsActive,
		Status:      string(job.Status()),
		NextRunTime: job.NextRunTime,
		LastRunTime: job.LastRunTime,
	}
}

func FindSessionCronJob(ctx context.Context, mgr *cronjob.Manager, sessionID, id string) error {
	jobs, err := mgr.List(ctx, sessionID)
	if err != nil {
		return err
	}

	for _, job := range jobs {
		if job.ID == id {
			return nil
		}
	}

	return apperrors.ErrCronJobNotFound
}
