package cronjob

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/core/datastore/database"
	"github.com/nagare-agent/nagare/core/datastore/database/models"
	"github.com/nagare-agent/nagare/core/datastore/database/repositories"
	"github.com/nagare-agent/nagare/core/datastore/filesystem"
	"github.com/nagare-agent/nagare/core/domains"
	"github.com/nagare-agent/nagare/core/queues"
	"github.com/nagare-agent/nagare/pkgs/logger"
	"github.com/nagare-agent/nagare/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCronJobNotifier_NotifyCreated(t *testing.T) {
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	session := &domains.Session{Title: "Scheduled", Type: domains.UserSession}
	require.NoError(t, repositories.NewSessionRepository(db).Create(ctx, session))

	notifier := NewCronJobNotifier(
		logger.NewLogger(),
		repositories.NewMessageRepository(db),
		queues.NewConversationMessageQueue(),
	)
	nextRun := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	job := &domains.CronJob{
		ID:          "cronjob-1",
		Name:        "Morning report",
		CronExpr:    "0 9 * * *",
		NextRunTime: &nextRun,
	}

	notifier.NotifyCreated(ctx, session.ID, "invoke-1", job)

	chunk, err := notifier.queue.Pop(ctx)
	require.NoError(t, err)
	assert.Equal(t, "invoke-1", chunk.InvokeID)
	assert.Equal(t, session.ID, chunk.SessionID)

	notice, ok := chunk.Chunk.(*message.CronJobCreatedMessage)
	require.True(t, ok)
	assert.Equal(t, "invoke-1", notice.GetInvokeID())
	assert.Equal(t, "Morning report", notice.Name)
	assert.Equal(t, "0 9 * * *", notice.CronExpr)

	rows := []*models.Message{}
	require.NoError(t, db.NewSelect().Model(&rows).Where("session = ?", session.ID).Scan(ctx))
	decoded, err := repositories.DecodeMessages(rows)
	require.NoError(t, err)
	require.Len(t, decoded, 1)
	assert.Equal(t, message.CronJobCreated, decoded[0].GetType())
}
