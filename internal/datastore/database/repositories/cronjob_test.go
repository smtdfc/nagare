package repositories

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCronJobTestRepository(t *testing.T) (*CronJobRepository, *SessionRepository) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	return NewCronJobRepository(db), NewSessionRepository(db)
}

func newCronJobTestSession(t *testing.T, sessions *SessionRepository) *domains.Session {
	t.Helper()

	session := &domains.Session{Title: "Scheduled", Type: domains.UserSession}
	require.NoError(t, sessions.Create(context.Background(), session))
	return session
}

func TestCronJobRepository_CreateGetListDelete(t *testing.T) {
	repo, sessions := newCronJobTestRepository(t)
	ctx := context.Background()
	session := newCronJobTestSession(t, sessions)

	nextRun := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	entity := &domains.CronJob{
		Name:        "Morning report",
		SessionID:   session.ID,
		Prompt:      "Summarize yesterday",
		CronExpr:    "0 9 * * *",
		IsActive:    true,
		NextRunTime: &nextRun,
	}
	require.NoError(t, repo.Create(ctx, entity))
	require.NotEmpty(t, entity.ID)

	stored, err := repo.GetByID(ctx, entity.ID)
	require.NoError(t, err)
	require.NotNil(t, stored)
	assert.Equal(t, entity.Name, stored.Name)
	assert.Equal(t, entity.SessionID, stored.SessionID)
	assert.True(t, stored.IsActive)
	require.NotNil(t, stored.NextRunTime)
	assert.True(t, stored.NextRunTime.Equal(nextRun))

	listed, err := repo.List(ctx, session.ID)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, entity.ID, listed[0].ID)

	all, err := repo.List(ctx, "")
	require.NoError(t, err)
	require.Len(t, all, 1)
	assert.Equal(t, entity.ID, all[0].ID)

	require.NoError(t, repo.Delete(ctx, entity.ID))
	_, err = repo.GetByID(ctx, entity.ID)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestCronJobRepository_ListDue(t *testing.T) {
	repo, sessions := newCronJobTestRepository(t)
	ctx := context.Background()
	session := newCronJobTestSession(t, sessions)

	now := time.Now().UTC()
	due := now.Add(-time.Minute)
	future := now.Add(time.Hour)
	past := now.Add(-time.Hour)

	create := func(name string, nextRun *time.Time, active bool) {
		job := &domains.CronJob{
			Name:        name,
			SessionID:   session.ID,
			Prompt:      name,
			CronExpr:    "* * * * *",
			IsActive:    active,
			NextRunTime: nextRun,
		}
		require.NoError(t, repo.Create(ctx, job))
	}

	create("due", &due, true)
	create("future", &future, true)
	create("inactive", &past, false)

	jobs, err := repo.ListDue(ctx, now)
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	assert.Equal(t, "due", jobs[0].Name)
}

func TestCronJobRepository_Update(t *testing.T) {
	repo, sessions := newCronJobTestRepository(t)
	ctx := context.Background()
	session := newCronJobTestSession(t, sessions)

	nextRun := time.Now().Add(time.Minute).UTC().Truncate(time.Second)
	entity := &domains.CronJob{
		Name:        "Ping",
		SessionID:   session.ID,
		Prompt:      "Ping",
		CronExpr:    "* * * * *",
		IsActive:    true,
		NextRunTime: &nextRun,
	}
	require.NoError(t, repo.Create(ctx, entity))

	lastRun := time.Now().UTC().Truncate(time.Second)
	entity.IsActive = false
	entity.LastRunTime = &lastRun
	require.NoError(t, repo.Update(ctx, entity))

	stored, err := repo.GetByID(ctx, entity.ID)
	require.NoError(t, err)
	assert.False(t, stored.IsActive)
	require.NotNil(t, stored.LastRunTime)
	assert.True(t, stored.LastRunTime.Equal(lastRun))
}

func TestCronJobRepository_NotFound(t *testing.T) {
	repo, _ := newCronJobTestRepository(t)
	ctx := context.Background()

	_, err := repo.GetByID(ctx, "missing")
	assert.ErrorIs(t, err, ErrNotFound)
	assert.ErrorIs(t, repo.Update(ctx, &domains.CronJob{ID: "missing"}), ErrNotFound)
	assert.ErrorIs(t, repo.Delete(ctx, "missing"), ErrNotFound)
}
