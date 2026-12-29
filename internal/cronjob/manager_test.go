package cronjob

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/notification"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCronJobTestManager(t *testing.T) (*Manager, *repositories.SessionRepository) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	return NewCronJobManager(logger.NewLogger(), repositories.NewCronJobRepository(db), nil), repositories.NewSessionRepository(db)
}

func newCronJobTestSession(t *testing.T, sessions *repositories.SessionRepository) *domains.Session {
	t.Helper()

	session := &domains.Session{Title: "Scheduled", Type: domains.UserSession}
	require.NoError(t, sessions.Create(context.Background(), session))
	return session
}

func TestCronJobManager_Create(t *testing.T) {
	manager, sessions := newCronJobTestManager(t)
	ctx := context.Background()
	session := newCronJobTestSession(t, sessions)

	job, err := manager.Create(ctx, session.ID, "Morning report", "Summarize yesterday", "0 9 * * *")
	require.NoError(t, err)
	require.NotNil(t, job)

	assert.NotEmpty(t, job.ID)
	assert.Equal(t, session.ID, job.SessionID)
	assert.True(t, job.IsActive)
	assert.Equal(t, domains.CronJobStatusScheduled, job.Status())
	require.NotNil(t, job.NextRunTime)
	assert.True(t, job.NextRunTime.After(time.Now().Add(-time.Minute)))
}

func TestCronJobManager_CreateRejectsInvalidInput(t *testing.T) {
	manager, sessions := newCronJobTestManager(t)
	ctx := context.Background()
	session := newCronJobTestSession(t, sessions)

	_, err := manager.Create(ctx, "", "name", "prompt", "0 9 * * *")
	assert.Equal(t, apperrors.ErrCronJobSessionMissing, err)

	_, err = manager.Create(ctx, session.ID, "  ", "prompt", "0 9 * * *")
	assert.Equal(t, apperrors.ErrCronJobNameEmpty, err)

	_, err = manager.Create(ctx, session.ID, "name", "  ", "0 9 * * *")
	assert.Equal(t, apperrors.ErrCronJobPromptEmpty, err)

	_, err = manager.Create(ctx, session.ID, "name", "prompt", "not-a-cron")
	assert.Equal(t, apperrors.ErrCronJobExpressionInvalid, err)
}

func TestCronJobManager_ListAndDelete(t *testing.T) {
	manager, sessions := newCronJobTestManager(t)
	ctx := context.Background()
	session := newCronJobTestSession(t, sessions)
	other := newCronJobTestSession(t, sessions)

	job, err := manager.Create(ctx, session.ID, "Hourly", "Ping", "0 * * * *")
	require.NoError(t, err)
	_, err = manager.Create(ctx, other.ID, "Daily", "Pong", "0 9 * * *")
	require.NoError(t, err)

	jobs, err := manager.List(ctx, session.ID)
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	assert.Equal(t, job.ID, jobs[0].ID)

	require.NoError(t, manager.Delete(ctx, job.ID))
	assert.Equal(t, apperrors.ErrCronJobNotFound, manager.Delete(ctx, job.ID))
}

func TestCronJobManager_SetActive(t *testing.T) {
	manager, sessions := newCronJobTestManager(t)
	ctx := context.Background()
	session := newCronJobTestSession(t, sessions)

	job, err := manager.Create(ctx, session.ID, "Hourly", "Ping", "0 * * * *")
	require.NoError(t, err)

	paused, err := manager.SetActive(ctx, job.ID, false)
	require.NoError(t, err)
	assert.False(t, paused.IsActive)
	assert.Equal(t, domains.CronJobStatusPaused, paused.Status())
	assert.Nil(t, paused.NextRunTime)

	due, err := manager.Due(ctx, time.Now().Add(2*time.Hour))
	require.NoError(t, err)
	assert.Empty(t, due)

	resumed, err := manager.SetActive(ctx, job.ID, true)
	require.NoError(t, err)
	assert.True(t, resumed.IsActive)
	assert.Equal(t, domains.CronJobStatusScheduled, resumed.Status())
	require.NotNil(t, resumed.NextRunTime)
	assert.True(t, resumed.NextRunTime.After(time.Now()))

	due, err = manager.Due(ctx, time.Now().Add(2*time.Hour))
	require.NoError(t, err)
	require.Len(t, due, 1)
	assert.Equal(t, job.ID, due[0].ID)
}

func TestCronJobManager_SetActiveRejectsUnknownJob(t *testing.T) {
	manager, _ := newCronJobTestManager(t)

	_, err := manager.SetActive(context.Background(), "", true)
	assert.Equal(t, apperrors.ErrBadRequest, err)

	_, err = manager.SetActive(context.Background(), "missing", true)
	assert.Equal(t, apperrors.ErrCronJobNotFound, err)
}

func TestCronJobManager_Advance(t *testing.T) {
	manager, sessions := newCronJobTestManager(t)
	ctx := context.Background()
	session := newCronJobTestSession(t, sessions)

	job, err := manager.Create(ctx, session.ID, "Hourly", "Ping", "0 * * * *")
	require.NoError(t, err)
	previousNext := *job.NextRunTime

	now := time.Now()
	require.NoError(t, manager.Advance(ctx, job, now))

	assert.True(t, job.NextRunTime.After(previousNext.Add(-time.Second)))
	require.NotNil(t, job.LastRunTime)

	jobs, err := manager.Due(ctx, now.Add(2*time.Hour))
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	assert.Equal(t, job.ID, jobs[0].ID)
}

func TestCronJobManager_CreateNotifies(t *testing.T) {
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	log := logger.NewLogger()
	notificationRepo := repositories.NewNotificationRepository(db)
	manager := NewCronJobManager(log, repositories.NewCronJobRepository(db), notification.NewManager(notificationRepo, log))
	sessions := repositories.NewSessionRepository(db)
	session := newCronJobTestSession(t, sessions)

	_, err = manager.Create(context.Background(), session.ID, "Morning report", "Summarize yesterday", "0 9 * * *")
	require.NoError(t, err)

	notifications, err := notificationRepo.List(context.Background(), domains.NotificationFilter{})
	require.NoError(t, err)
	require.Len(t, notifications, 1)
	assert.Equal(t, "cronjob.created", notifications[0].Type)
	assert.Equal(t, "System", notifications[0].Sender)
	assert.False(t, notifications[0].IsRead)
}
