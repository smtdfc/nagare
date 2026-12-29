package repositories

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/models"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func newInvocationTestDB(t *testing.T) (*bun.DB, *InvocationRepository, *MessageRepository, *SessionRepository, string) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	sessionRepo := NewSessionRepository(db)
	session := &domains.Session{Title: "Chat", Type: domains.UserSession}
	require.NoError(t, sessionRepo.Create(context.Background(), session))

	return db, NewInvocationRepository(db), NewMessageRepository(db), sessionRepo, session.ID
}

func TestInvocationRepository_CreateFinalizeActive(t *testing.T) {
	_, repo, _, _, sessionID := newInvocationTestDB(t)
	ctx := context.Background()

	ledger := &domains.Invocation{
		ID:         "invoke-1",
		SessionID:  sessionID,
		Kind:       domains.InvocationKindChat,
		Model:      "test-model",
		ProviderID: "11111111-1111-1111-1111-111111111111",
	}
	require.NoError(t, repo.CreateRunning(ctx, ledger))
	assert.Equal(t, domains.InvocationStatusRunning, ledger.Status)
	require.NotNil(t, ledger.StartedAt)

	active, err := repo.GetActiveBySession(ctx, sessionID)
	require.NoError(t, err)
	assert.Equal(t, "invoke-1", active.ID)
	assert.Equal(t, "test-model", active.Model)

	require.NoError(t, repo.Finalize(ctx, "invoke-1", domains.InvocationStatusSucceeded, ""))
	_, err = repo.GetActiveBySession(ctx, sessionID)
	assert.ErrorIs(t, err, ErrNotFound)

	assert.ErrorIs(t, repo.Finalize(ctx, "missing", domains.InvocationStatusFailed, "boom"), ErrNotFound)
}

func TestInvocationRepository_MarkRunningInterrupted(t *testing.T) {
	_, repo, _, _, sessionID := newInvocationTestDB(t)
	ctx := context.Background()

	require.NoError(t, repo.CreateRunning(ctx, &domains.Invocation{ID: "invoke-1", SessionID: sessionID, Kind: domains.InvocationKindChat}))
	require.NoError(t, repo.CreateRunning(ctx, &domains.Invocation{ID: "invoke-2", SessionID: sessionID, Kind: domains.InvocationKindChat}))
	require.NoError(t, repo.Finalize(ctx, "invoke-2", domains.InvocationStatusSucceeded, ""))

	updated, err := repo.MarkRunningInterrupted(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), updated)

	_, err = repo.GetActiveBySession(ctx, sessionID)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestMessageRepository_AppendMessageIdempotentAndSearchable(t *testing.T) {
	db, invocations, messages, _, sessionID := newInvocationTestDB(t)
	ctx := context.Background()

	require.NoError(t, invocations.CreateRunning(ctx, &domains.Invocation{ID: "invoke-1", SessionID: sessionID, Kind: domains.InvocationKindChat}))

	first := message.NewTextMessage("first quasar message", message.User)
	second := message.NewTextMessage("second reply", message.Agent)
	require.NoError(t, messages.AppendMessage(ctx, sessionID, "invoke-1", 1, first))
	require.NoError(t, messages.AppendMessage(ctx, sessionID, "invoke-1", 2, second))
	// Retry of the same (invoke, seq) must not duplicate the row.
	require.NoError(t, messages.AppendMessage(ctx, sessionID, "invoke-1", 1, first))

	var rows []*models.Message
	require.NoError(t, db.NewSelect().Model(&rows).Where("invoke_id = ?", "invoke-1").OrderExpr("seq ASC").Scan(ctx))
	require.Len(t, rows, 2)
	require.NotNil(t, rows[0].Seq)
	assert.Equal(t, int64(1), *rows[0].Seq)
	assert.Equal(t, int64(2), *rows[1].Seq)

	var ledger models.Invocation
	require.NoError(t, db.NewSelect().Model(&ledger).Where("id = ?", "invoke-1").Scan(ctx))
	assert.Equal(t, int64(2), ledger.LastSeq)

	hits, err := messages.SearchMemory(ctx, domains.MemoryFilter{Query: "quasar"})
	require.NoError(t, err)
	require.Len(t, hits, 1)
	assert.Equal(t, first.GetID(), hits[0].MessageID)
}

func TestSessionRepository_GetChatSnapshotAfterSeq(t *testing.T) {
	_, invocations, messages, sessions, sessionID := newInvocationTestDB(t)
	ctx := context.Background()

	require.NoError(t, invocations.CreateRunning(ctx, &domains.Invocation{ID: "invoke-1", SessionID: sessionID, Kind: domains.InvocationKindChat}))
	require.NoError(t, messages.AppendMessage(ctx, sessionID, "invoke-1", 1, message.NewTextMessage("one", message.User)))
	require.NoError(t, messages.AppendMessage(ctx, sessionID, "invoke-1", 2, message.NewTextMessage("two", message.Agent)))

	window, active, err := sessions.GetChatSnapshot(ctx, sessionID, nil)
	require.NoError(t, err)
	require.NotNil(t, active)
	assert.Equal(t, "invoke-1", active.ID)
	assert.Equal(t, int64(2), active.LastSeq)
	require.Len(t, window, 2)

	after := int64(1)
	delta, active, err := sessions.GetChatSnapshot(ctx, sessionID, &after)
	require.NoError(t, err)
	require.NotNil(t, active)
	require.Len(t, delta, 1)
	assert.Equal(t, "two", delta[0].(*message.TextMessage).Content)

	require.NoError(t, invocations.Finalize(ctx, "invoke-1", domains.InvocationStatusSucceeded, ""))

	after = int64(2)
	delta, active, err = sessions.GetChatSnapshot(ctx, sessionID, &after)
	require.NoError(t, err)
	assert.Nil(t, active)
	assert.Empty(t, delta)
}
