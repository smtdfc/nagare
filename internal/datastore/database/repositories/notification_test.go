package repositories

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newNotificationTestRepository(t *testing.T) *NotificationRepository {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	return NewNotificationRepository(db)
}

func TestNotificationRepository_CreateListMarkAndDelete(t *testing.T) {
	repo := newNotificationTestRepository(t)
	ctx := context.Background()

	first := &domains.Notification{
		Type:   "conversation.compacted",
		Title:  "Conversation compacted",
		Body:   "Archived",
		Level:  domains.NotificationLevelSuccess,
		Sender: "Nagare",
	}
	require.NoError(t, repo.Create(ctx, first))
	require.NotEmpty(t, first.ID)

	second := &domains.Notification{
		Type:  "cronjob.created",
		Title: "Cronjob created",
		Body:  "Morning report",
		Level: domains.NotificationLevelInfo,
	}
	require.NoError(t, repo.Create(ctx, second))

	all, err := repo.List(ctx, domains.NotificationFilter{})
	require.NoError(t, err)
	require.Len(t, all, 2)
	assert.Equal(t, second.ID, all[0].ID, "newest first")

	count, err := repo.UnreadCount(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)

	require.NoError(t, repo.MarkRead(ctx, first.ID))
	count, err = repo.UnreadCount(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	unread, err := repo.List(ctx, domains.NotificationFilter{UnreadOnly: true})
	require.NoError(t, err)
	require.Len(t, unread, 1)
	assert.Equal(t, second.ID, unread[0].ID)

	updated, err := repo.MarkAllRead(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), updated)

	count, err = repo.UnreadCount(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)

	require.NoError(t, repo.Delete(ctx, second.ID))
	remaining, err := repo.List(ctx, domains.NotificationFilter{})
	require.NoError(t, err)
	require.Len(t, remaining, 1)
	assert.Equal(t, first.ID, remaining[0].ID)
	assert.True(t, remaining[0].IsRead)
}

func TestNotificationRepository_NotFound(t *testing.T) {
	repo := newNotificationTestRepository(t)
	ctx := context.Background()

	assert.ErrorIs(t, repo.MarkRead(ctx, "missing"), ErrNotFound)
	assert.ErrorIs(t, repo.Delete(ctx, "missing"), ErrNotFound)
}
