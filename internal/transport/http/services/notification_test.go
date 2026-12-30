package services

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestNotificationService(t *testing.T) (*NotificationService, *repositories.NotificationRepository) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := repositories.NewNotificationRepository(db)
	return NewNotificationService(repo, mappers.NewNotificationMapper(), logger.NewLogger()), repo
}

func TestNotificationService_ListCountMarkRead(t *testing.T) {
	service, repo := newTestNotificationService(t)
	ctx := context.Background()

	notification := &domains.Notification{
		Type:  "conversation.failed",
		Title: "Conversation failed",
		Body:  "boom",
		Level: domains.NotificationLevelError,
	}
	require.NoError(t, repo.Create(ctx, notification))

	response, err := service.List(ctx, 10, 0, false)
	require.NoError(t, err)
	require.Len(t, response.Notifications, 1)
	assert.Equal(t, notification.ID, response.Notifications[0].ID)
	assert.Equal(t, domains.NotificationLevelError, response.Notifications[0].Level)
	assert.False(t, response.Notifications[0].IsRead)

	count, err := service.UnreadCount(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count.UnreadCount)

	require.NoError(t, service.MarkRead(ctx, notification.ID))
	count, err = service.UnreadCount(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count.UnreadCount)

	_, err = service.MarkAllRead(ctx)
	require.NoError(t, err)

	require.NoError(t, service.Delete(ctx, notification.ID))
	response, err = service.List(ctx, 10, 0, false)
	require.NoError(t, err)
	assert.Empty(t, response.Notifications)
}

func TestNotificationService_NotFound(t *testing.T) {
	service, _ := newTestNotificationService(t)
	ctx := context.Background()

	assert.ErrorIs(t, service.MarkRead(ctx, "missing"), apperrors.ErrNotificationNotFound)
	assert.ErrorIs(t, service.Delete(ctx, "missing"), apperrors.ErrNotificationNotFound)
}
