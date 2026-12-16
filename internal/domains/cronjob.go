package domains

import "time"

type CronJobStatus string

const (
	CronJobStatusScheduled CronJobStatus = "scheduled"
	CronJobStatusPaused    CronJobStatus = "paused"
)

type CronJob struct {
	ID          string
	Name        string
	SessionID   string
	Prompt      string
	CronExpr    string
	IsActive    bool
	NextRunTime *time.Time
	LastRunTime *time.Time
}

func (j *CronJob) Status() CronJobStatus {
	if !j.IsActive {
		return CronJobStatusPaused
	}

	return CronJobStatusScheduled
}
