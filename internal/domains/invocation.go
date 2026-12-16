package domains

import "time"

const (
	InvocationKindChat       = "chat"
	InvocationKindCompaction = "compaction"
	InvocationKindCron       = "cron"
)

const (
	InvocationStatusRunning     = "running"
	InvocationStatusSucceeded   = "succeeded"
	InvocationStatusFailed      = "failed"
	InvocationStatusCancelled   = "cancelled"
	InvocationStatusInterrupted = "interrupted"
)

type Invocation struct {
	ID         string
	SessionID  string
	Kind       string
	Status     string
	Model      string
	ProviderID string
	Error      string
	CreatedAt  time.Time
	StartedAt  *time.Time
	FinishedAt *time.Time
	LastSeq    int64
}
