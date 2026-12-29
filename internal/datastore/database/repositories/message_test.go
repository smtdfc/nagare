package repositories

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/models"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newMessageTestRepository(t *testing.T) (*MessageRepository, *SessionRepository, string) {
	t.Helper()
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	sessionRepo := NewSessionRepository(db)
	session := &domains.Session{Title: "Chat", Type: domains.UserSession}
	require.NoError(t, sessionRepo.Create(context.Background(), session))
	return NewMessageRepository(db), sessionRepo, session.ID
}

func TestMessageRepository_CreateBatchAndDecode(t *testing.T) {
	repo, _, sessionID := newMessageTestRepository(t)
	ctx := context.Background()
	messages := []message.Message{
		message.NewTextMessage("hello", message.User),
		message.NewReasoningMessage("thinking"),
	}

	require.NoError(t, repo.CreateBatch(ctx, sessionID, messages))
	rows := []*models.Message{}
	err := repo.db.NewSelect().Model(&rows).Where("session = ?", sessionID).OrderExpr("created_at ASC").Scan(ctx)
	require.NoError(t, err)
	decoded, err := DecodeMessages(rows)
	require.NoError(t, err)
	require.Len(t, decoded, 2)
	assert.Equal(t, message.Text, decoded[0].GetType())
	assert.Equal(t, "hello", decoded[0].(*message.TextMessage).Content)
	assert.Equal(t, message.Reasoning, decoded[1].GetType())
	assert.Equal(t, "thinking", decoded[1].(*message.ReasoningMessage).Content)
}

func TestMessageRepository_InterleavedWritesKeepCreationOrder(t *testing.T) {
	repo, sessionRepo, sessionID := newMessageTestRepository(t)
	ctx := context.Background()

	question := message.NewTextMessage("question", message.User)
	time.Sleep(time.Millisecond)
	notice := message.NewCronJobCreatedMessage("Morning report", "0 9 * * *", nil)
	time.Sleep(time.Millisecond)
	reply := message.NewTextMessage("scheduled", message.Agent)

	// The notice is persisted while the invocation still runs, while the
	// question and the reply are only persisted once it finishes.
	require.NoError(t, repo.CreateBatch(ctx, sessionID, []message.Message{notice}))
	require.NoError(t, repo.CreateBatch(ctx, sessionID, []message.Message{question, reply}))

	_, history, err := sessionRepo.GetByIDWithMessages(ctx, sessionID, nil, domains.UserSession)
	require.NoError(t, err)
	require.Len(t, history, 3)
	assert.Equal(t, "question", history[0].(*message.TextMessage).Content)
	assert.Equal(t, message.CronJobCreated, history[1].GetType())
	assert.Equal(t, "scheduled", history[2].(*message.TextMessage).Content)
}

func TestMessageRepository_RoundTripsToolCallAndResult(t *testing.T) {
	repo, _, sessionID := newMessageTestRepository(t)
	ctx := context.Background()
	call := message.NewToolCallMessage("call-1", "lookup", `{"q":"x"}`)
	result := message.NewToolCallResultMessage("call-1", "lookup", `{"answer":"42"}`, false)

	require.NoError(t, repo.CreateBatch(ctx, sessionID, []message.Message{call, result}))
	rows := []*models.Message{}
	err := repo.db.NewSelect().Model(&rows).Where("session = ?", sessionID).OrderExpr("created_at ASC").Scan(ctx)
	require.NoError(t, err)
	decoded, err := DecodeMessages(rows)
	require.NoError(t, err)
	require.Len(t, decoded, 2)

	gotCall, ok := decoded[0].(*message.ToolCallMessage)
	require.True(t, ok)
	assert.Equal(t, "call-1", gotCall.CallID)
	assert.Equal(t, `{"q":"x"}`, gotCall.RawArguments)

	gotResult, ok := decoded[1].(*message.ToolCallResultMessage)
	require.True(t, ok)
	assert.Equal(t, "call-1", gotResult.CallID)
	assert.Equal(t, `{"answer":"42"}`, gotResult.Result)
	assert.False(t, gotResult.IsError)
}

func TestMessageRepository_CreateBatch_EmptyAndInvalid(t *testing.T) {
	repo, _, sessionID := newMessageTestRepository(t)
	ctx := context.Background()

	assert.NoError(t, repo.CreateBatch(ctx, sessionID, nil))
	assert.Error(t, repo.CreateBatch(ctx, sessionID, []message.Message{nil}))
	assert.Error(t, repo.CreateBatch(ctx, sessionID, []message.Message{&message.TextMessage{Content: "missing id"}}))
}

func TestDecodeMessages_AgentInvocationError(t *testing.T) {
	original := message.NewAgentInvocationErrorMessage("failed")
	rows := []*models.Message{{ID: original.ID, Type: string(original.GetType()), Content: `{"ID":"` + original.ID + `","Type":"AgentInvocationError","Error":"failed"}`}}

	decoded, err := DecodeMessages(rows)
	require.NoError(t, err)
	require.Len(t, decoded, 1)
	got, ok := decoded[0].(*message.AgentInvocationErrorMessage)
	require.True(t, ok)
	assert.Equal(t, "failed", got.Error)
}

func TestDecodeMessages_RejectsUnknownAndMalformedRows(t *testing.T) {
	_, _, _ = newMessageTestRepository(t)

	_, err := DecodeMessages([]*models.Message{{Type: "unknown", Content: `{}`}})
	assert.ErrorContains(t, err, "unknown message type")

	_, err = DecodeMessages([]*models.Message{{Type: string(message.Text), Content: `{`}})
	assert.Error(t, err)
}

func TestMessageRepository_ArchiveByIDs(t *testing.T) {
	repo, sessionRepo, sessionID := newMessageTestRepository(t)
	ctx := context.Background()

	first := message.NewTextMessage("one", message.User)
	second := message.NewTextMessage("two", message.Agent)
	third := message.NewTextMessage("three", message.Agent)
	require.NoError(t, repo.CreateBatch(ctx, sessionID, []message.Message{first, second, third}))

	require.NoError(t, repo.ArchiveByIDs(ctx, []string{first.GetID()}))
	require.NoError(t, repo.ArchiveByIDs(ctx, nil))

	_, history, err := sessionRepo.GetByIDWithMessages(ctx, sessionID, nil, domains.UserSession)
	require.NoError(t, err)
	require.Len(t, history, 2)
	assert.Equal(t, "two", history[0].(*message.TextMessage).Content)
	assert.Equal(t, "three", history[1].(*message.TextMessage).Content)
}

func TestMessageRepository_DeleteBySessionID(t *testing.T) {
	repo, sessionRepo, sessionID := newMessageTestRepository(t)
	ctx := context.Background()

	other := &domains.Session{Title: "Other", Type: domains.UserSession}
	require.NoError(t, sessionRepo.Create(ctx, other))

	require.NoError(t, repo.CreateBatch(ctx, sessionID, []message.Message{
		message.NewTextMessage("one", message.User),
		message.NewTextMessage("two", message.Agent),
	}))
	require.NoError(t, repo.CreateBatch(ctx, other.ID, []message.Message{
		message.NewTextMessage("kept", message.Agent),
	}))

	require.NoError(t, repo.DeleteBySessionID(ctx, sessionID))

	_, history, err := sessionRepo.GetByIDWithMessages(ctx, sessionID, nil, domains.UserSession)
	require.NoError(t, err)
	assert.Len(t, history, 0)

	_, otherHistory, err := sessionRepo.GetByIDWithMessages(ctx, other.ID, nil, domains.UserSession)
	require.NoError(t, err)
	require.Len(t, otherHistory, 1)
	assert.Equal(t, "kept", otherHistory[0].(*message.TextMessage).Content)
}
