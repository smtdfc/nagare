package services

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/cronjob"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestCronJobService(t *testing.T) (*CronJobService, *cronjob.Manager, *repositories.SessionRepository) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	manager := cronjob.NewCronJobManager(logger.NewLogger(), repositories.NewCronJobRepository(db), nil)
	return NewCronJobService(manager, mappers.NewCronJobMapper()), manager, repositories.NewSessionRepository(db)
}

func TestCronJobService_List(t *testing.T) {
	service, manager, sessions := newTestCronJobService(t)
	ctx := context.Background()

	session := &domains.Session{Title: "Scheduled", Type: domains.UserSession}
	require.NoError(t, sessions.Create(ctx, session))
	other := &domains.Session{Title: "Other", Type: domains.UserSession}
	require.NoError(t, sessions.Create(ctx, other))

	created, err := manager.Create(ctx, session.ID, "Hourly", "Ping", "0 * * * *")
	require.NoError(t, err)
	_, err = manager.Create(ctx, other.ID, "Daily", "Pong", "0 9 * * *")
	require.NoError(t, err)

	response, err := service.List(ctx, session.ID)
	require.NoError(t, err)
	require.Len(t, response.CronJobs, 1)
	assert.Equal(t, created.ID, response.CronJobs[0].ID)
	assert.Equal(t, string(domains.CronJobStatusScheduled), response.CronJobs[0].Status)

	all, err := service.List(ctx, "")
	require.NoError(t, err)
	assert.Len(t, all.CronJobs, 2)
}

func TestCronJobService_UpdateStatus(t *testing.T) {
	service, manager, sessions := newTestCronJobService(t)
	ctx := context.Background()

	session := &domains.Session{Title: "Scheduled", Type: domains.UserSession}
	require.NoError(t, sessions.Create(ctx, session))
	created, err := manager.Create(ctx, session.ID, "Hourly", "Ping", "0 * * * *")
	require.NoError(t, err)

	response, err := service.UpdateStatus(ctx, &rest.UpdateCronJobStatusRequest{
		ID:       created.ID,
		IsActive: false,
	})
	require.NoError(t, err)
	require.NotNil(t, response.CronJob)
	assert.Equal(t, string(domains.CronJobStatusPaused), response.CronJob.Status)
	assert.Nil(t, response.CronJob.NextRunTime)

	response, err = service.UpdateStatus(ctx, &rest.UpdateCronJobStatusRequest{
		ID:       created.ID,
		IsActive: true,
	})
	require.NoError(t, err)
	assert.Equal(t, string(domains.CronJobStatusScheduled), response.CronJob.Status)
	assert.NotNil(t, response.CronJob.NextRunTime)
}

func TestCronJobService_UpdateStatusRejectsInvalidRequest(t *testing.T) {
	service, _, _ := newTestCronJobService(t)

	response, err := service.UpdateStatus(context.Background(), nil)
	assert.Nil(t, response)
	assert.Equal(t, apperrors.ErrBadRequest, err)

	response, err = service.UpdateStatus(context.Background(), &rest.UpdateCronJobStatusRequest{})
	assert.Nil(t, response)
	assert.Equal(t, apperrors.ErrBadRequest, err)
}

func TestCronJobService_Delete(t *testing.T) {
	service, manager, sessions := newTestCronJobService(t)
	ctx := context.Background()

	session := &domains.Session{Title: "Scheduled", Type: domains.UserSession}
	require.NoError(t, sessions.Create(ctx, session))
	created, err := manager.Create(ctx, session.ID, "Hourly", "Ping", "0 * * * *")
	require.NoError(t, err)

	require.NoError(t, service.Delete(ctx, created.ID))
	assert.Equal(t, apperrors.ErrCronJobNotFound, service.Delete(ctx, created.ID))
}
