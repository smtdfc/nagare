package rest

import "time"

type CronJob struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	SessionID   string     `json:"sessionId"`
	Prompt      string     `json:"prompt"`
	CronExpr    string     `json:"cronExpr"`
	Status      string     `json:"status"`
	NextRunTime *time.Time `json:"nextRunTime"`
	LastRunTime *time.Time `json:"lastRunTime"`
}

// List cronjobs, optionally filtered by the sessionId query parameter
const (
	ListCronJobsEndpoint = "/api/v1/cronjobs"
	ListCronJobsMethod   = GET
)

type ListCronJobsResponse struct {
	CronJobs []*CronJob `json:"cronjobs"`
}

// Update a cronjob status
const (
	UpdateCronJobStatusEndpoint = "/api/v1/cronjobs/:id/status"
	UpdateCronJobStatusMethod   = PATCH
)

type UpdateCronJobStatusRequest struct {
	ID       string `json:"-"`
	IsActive bool   `json:"is_active"`
}

type UpdateCronJobStatusResponse struct {
	CronJob *CronJob `json:"cronjob"`
}

// Delete a cronjob
const (
	DeleteCronJobEndpoint = "/api/v1/cronjobs/:id"
	DeleteCronJobMethod   = DELETE
)
