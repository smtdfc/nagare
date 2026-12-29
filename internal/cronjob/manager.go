package cronjob

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/notification"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

var cronParser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)

type Manager struct {
	logger      *logger.Logger
	cronJobRepo *repositories.CronJobRepository
	notifier    *notification.Manager
}

func (m *Manager) logError(message string, args ...any) {
	if m.logger == nil {
		return
	}
	m.logger.Error(message, args...)
}

func (m *Manager) Create(ctx context.Context, sessionID, name, prompt, cronExpr string) (*domains.CronJob, error) {
	sessionID = strings.TrimSpace(sessionID)
	name = strings.TrimSpace(name)
	prompt = strings.TrimSpace(prompt)
	cronExpr = strings.TrimSpace(cronExpr)

	switch {
	case sessionID == "":
		return nil, apperrors.ErrCronJobSessionMissing
	case name == "":
		return nil, apperrors.ErrCronJobNameEmpty
	case prompt == "":
		return nil, apperrors.ErrCronJobPromptEmpty
	}

	schedule, err := cronParser.Parse(cronExpr)
	if err != nil {
		m.logError("parse cron expression failed", "err", err, "cron_expr", cronExpr)
		return nil, apperrors.ErrCronJobExpressionInvalid
	}

	nextRun := schedule.Next(time.Now())
	job := &domains.CronJob{
		Name:        name,
		SessionID:   sessionID,
		Prompt:      prompt,
		CronExpr:    cronExpr,
		IsActive:    true,
		NextRunTime: &nextRun,
	}
	if err := m.cronJobRepo.Create(ctx, job); err != nil {
		m.logError("create cronjob failed", "err", err, "session_id", sessionID)
		return nil, apperrors.ErrCreateCronJobFailed
	}

	m.notifier.Notify(ctx, &domains.Notification{
		Type:   "cronjob.created",
		Title:  "Cronjob created",
		Body:   job.Name,
		Level:  domains.NotificationLevelInfo,
		Sender: "System",
	})

	return job, nil
}

// List returns cronjobs of one session, or all of them when sessionID is empty.
func (m *Manager) List(ctx context.Context, sessionID string) ([]*domains.CronJob, error) {
	sessionID = strings.TrimSpace(sessionID)

	jobs, err := m.cronJobRepo.List(ctx, sessionID)
	if err != nil {
		m.logError("list cronjobs failed", "err", err, "session_id", sessionID)
		return nil, apperrors.ErrListCronJobsFailed
	}

	return jobs, nil
}

func (m *Manager) Delete(ctx context.Context, id string) error {
	if err := m.cronJobRepo.Delete(ctx, id); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrCronJobNotFound
		}
		m.logError("delete cronjob failed", "err", err, "cronjob_id", id)
		return apperrors.ErrDeleteCronJobFailed
	}

	return nil
}

func (m *Manager) SetActive(ctx context.Context, id string, active bool) (*domains.CronJob, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, apperrors.ErrBadRequest
	}

	job, err := m.cronJobRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrCronJobNotFound
		}
		m.logError("get cronjob failed", "err", err, "cronjob_id", id)
		return nil, apperrors.ErrUpdateCronJobFailed
	}

	if job.IsActive == active {
		return job, nil
	}

	if active {
		schedule, err := cronParser.Parse(job.CronExpr)
		if err != nil {
			m.logError("parse cron expression failed", "err", err, "cron_expr", job.CronExpr)
			return nil, apperrors.ErrCronJobExpressionInvalid
		}

		nextRun := schedule.Next(time.Now())
		job.NextRunTime = &nextRun
	} else {
		job.NextRunTime = nil
	}
	job.IsActive = active

	if err := m.cronJobRepo.Update(ctx, job); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrCronJobNotFound
		}
		m.logError("update cronjob status failed", "err", err, "cronjob_id", id)
		return nil, apperrors.ErrUpdateCronJobFailed
	}

	return job, nil
}

func (m *Manager) Due(ctx context.Context, at time.Time) ([]*domains.CronJob, error) {
	jobs, err := m.cronJobRepo.ListDue(ctx, at)
	if err != nil {
		m.logError("list due cronjobs failed", "err", err)
		return nil, apperrors.ErrListCronJobsFailed
	}

	return jobs, nil
}

func (m *Manager) Advance(ctx context.Context, job *domains.CronJob, now time.Time) error {
	schedule, err := cronParser.Parse(job.CronExpr)
	if err != nil {
		m.logError("parse cron expression failed", "err", err, "cron_expr", job.CronExpr)
		return apperrors.ErrCronJobExpressionInvalid
	}

	nextRun := schedule.Next(now)
	job.NextRunTime = &nextRun
	job.LastRunTime = &now

	if err := m.cronJobRepo.Update(ctx, job); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrCronJobNotFound
		}
		m.logError("advance cronjob failed", "err", err, "cronjob_id", job.ID)
		return apperrors.ErrAdvanceCronJobFailed
	}

	return nil
}

// @Injectable
func NewCronJobManager(logger *logger.Logger, cronJobRepo *repositories.CronJobRepository, notifier *notification.Manager) *Manager {
	return &Manager{
		logger:      logger,
		cronJobRepo: cronJobRepo,
		notifier:    notifier,
	}
}
