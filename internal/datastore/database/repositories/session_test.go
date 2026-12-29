package repositories

import (
	"context"
	"fmt"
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
	"github.com/uptrace/bun"
)

func newSessionTestRepository(t *testing.T) (*SessionRepository, *bun.DB) {
	t.Helper()
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return NewSessionRepository(db), db
}

func TestSessionRepository_CreateGetUpdateDelete(t *testing.T) {
	repo, _ := newSessionTestRepository(t)
	session := &domains.Session{Title: "Chat", Type: domains.UserSession, CurrentModel: "gpt-4", CurrentProviderID: "provider-1"}

	require.NoError(t, repo.Create(context.Background(), session))
	assert.NotEmpty(t, session.ID)

	got, err := repo.GetByID(context.Background(), session.ID)
	require.NoError(t, err)
	assert.Equal(t, session.ID, got.ID)
	assert.Equal(t, "Chat", got.Title)
	assert.Equal(t, domains.UserSession, got.Type)
	assert.Equal(t, "gpt-4", got.CurrentModel)
	assert.Equal(t, "provider-1", got.CurrentProviderID)

	got.Title = "Renamed"
	got.CurrentModel = "gpt-4o"
	got.CurrentProviderID = "provider-2"
	require.NoError(t, repo.Update(context.Background(), got))
	updated, err := repo.GetByID(context.Background(), session.ID)
	require.NoError(t, err)
	assert.Equal(t, "Renamed", updated.Title)
	assert.Equal(t, "gpt-4o", updated.CurrentModel)
	assert.Equal(t, "provider-2", updated.CurrentProviderID)

	require.NoError(t, repo.Delete(context.Background(), session.ID))
	_, err = repo.GetByID(context.Background(), session.ID)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestSessionRepository_ListByType(t *testing.T) {
	repo, _ := newSessionTestRepository(t)
	ctx := context.Background()

	for _, session := range []*domains.Session{
		{Title: "User one", Type: domains.UserSession},
		{Title: "User two", Type: domains.UserSession},
		{Title: "Plugin", Type: domains.PluginSession, PluginID: "plugin-1"},
	} {
		require.NoError(t, repo.Create(ctx, session))
	}

	users, err := repo.ListByType(ctx, domains.UserSession)
	require.NoError(t, err)
	require.Len(t, users, 2)
	assert.Equal(t, "User one", users[0].Title)
	assert.Equal(t, "User two", users[1].Title)

	plugins, err := repo.ListByType(ctx, domains.PluginSession)
	require.NoError(t, err)
	require.Len(t, plugins, 1)
	assert.Equal(t, "Plugin", plugins[0].Title)
	assert.Equal(t, "plugin-1", plugins[0].PluginID)

	all, err := repo.ListByType(ctx, "")
	require.NoError(t, err)
	assert.Len(t, all, 3)
}

func TestSessionRepository_GetByIDWithMessages_CursorAndType(t *testing.T) {
	sessionRepo, db := newSessionTestRepository(t)
	ctx := context.Background()
	user := &domains.Session{Title: "User", Type: domains.UserSession}
	plugin := &domains.Session{Title: "Plugin", Type: domains.PluginSession}
	require.NoError(t, sessionRepo.Create(ctx, user))
	require.NoError(t, sessionRepo.Create(ctx, plugin))

	messageRepo := NewMessageRepository(db)
	messages := []message.Message{
		message.NewTextMessage("first", message.User),
		message.NewTextMessage("second", message.Agent),
		message.NewTextMessage("third", message.User),
	}
	require.NoError(t, messageRepo.CreateBatch(ctx, user.ID, messages))

	gotSession, gotMessages, err := sessionRepo.GetByIDWithMessages(ctx, user.ID, nil, domains.UserSession)
	require.NoError(t, err)
	assert.Equal(t, user.ID, gotSession.ID)
	require.Len(t, gotMessages, 3)
	assert.Equal(t, "first", gotMessages[0].(*message.TextMessage).Content)

	cursor := messages[2].GetID()
	_, beforeCursor, err := sessionRepo.GetByIDWithMessages(ctx, user.ID, &cursor, domains.UserSession)
	require.NoError(t, err)
	require.Len(t, beforeCursor, 2)
	assert.Equal(t, "first", beforeCursor[0].(*message.TextMessage).Content)
	assert.Equal(t, "second", beforeCursor[1].(*message.TextMessage).Content)

	firstCursor := messages[0].GetID()
	_, beforeFirst, err := sessionRepo.GetByIDWithMessages(ctx, user.ID, &firstCursor, domains.UserSession)
	require.NoError(t, err)
	assert.Len(t, beforeFirst, 0)

	_, _, err = sessionRepo.GetByIDWithMessages(ctx, user.ID, nil, domains.PluginSession)
	assert.ErrorIs(t, err, ErrNotFound)

	invalidCursor := "missing-message"
	_, _, err = sessionRepo.GetByIDWithMessages(ctx, user.ID, &invalidCursor, domains.UserSession)
	assert.ErrorIs(t, err, ErrMessageCursorNotFound)
}

func TestSessionRepository_GetRecentMessagesReturnsChronologicalTail(t *testing.T) {
	sessionRepo, db := newSessionTestRepository(t)
	ctx := context.Background()
	session := &domains.Session{Title: "Chat", Type: domains.UserSession}
	require.NoError(t, sessionRepo.Create(ctx, session))

	messages := make([]message.Message, 5)
	for i := range messages {
		messages[i] = message.NewTextMessage(fmt.Sprintf("message-%d", i), message.User)
	}
	require.NoError(t, NewMessageRepository(db).CreateBatch(ctx, session.ID, messages))

	got, err := sessionRepo.GetRecentMessages(ctx, session.ID, 3)
	require.NoError(t, err)
	require.Len(t, got, 3)
	assert.Equal(t, "message-2", got[0].(*message.TextMessage).Content)
	assert.Equal(t, "message-3", got[1].(*message.TextMessage).Content)
	assert.Equal(t, "message-4", got[2].(*message.TextMessage).Content)

	empty, err := sessionRepo.GetRecentMessages(ctx, session.ID, 0)
	require.NoError(t, err)
	assert.Nil(t, empty)
}

func TestSessionRepository_GetRecentMessagesKeepsPromotedTools(t *testing.T) {
	sessionRepo, db := newSessionTestRepository(t)
	ctx := context.Background()
	session := &domains.Session{Title: "Chat", Type: domains.UserSession}
	require.NoError(t, sessionRepo.Create(ctx, session))

	messageRepo := NewMessageRepository(db)
	promoted := []message.Message{
		message.NewTextMessage("old", message.User),
		message.NewToolPromoteMessage([]string{"read_file"}),
	}
	require.NoError(t, messageRepo.CreateBatch(ctx, session.ID, promoted))

	time.Sleep(time.Millisecond)

	recent := make([]message.Message, 5)
	for i := range recent {
		recent[i] = message.NewTextMessage(fmt.Sprintf("message-%d", i), message.User)
	}
	require.NoError(t, messageRepo.CreateBatch(ctx, session.ID, recent))

	got, err := sessionRepo.GetRecentMessages(ctx, session.ID, 3)
	require.NoError(t, err)
	require.Len(t, got, 4, "promoted tools must survive the recent window")

	promote, ok := got[0].(*message.ToolPromoteMessage)
	require.True(t, ok)
	assert.Equal(t, []string{"read_file"}, promote.Tools)
	assert.Equal(t, "message-2", got[1].(*message.TextMessage).Content)
	assert.Equal(t, "message-4", got[3].(*message.TextMessage).Content)
}

func TestSessionRepository_GetRecentMessagesSkipsEphemeralTypes(t *testing.T) {
	sessionRepo, db := newSessionTestRepository(t)
	ctx := context.Background()
	session := &domains.Session{Title: "Chat", Type: domains.UserSession}
	require.NoError(t, sessionRepo.Create(ctx, session))

	batch := []message.Message{
		message.NewTextMessage("m0", message.User),
		message.NewReasoningMessage("big thinking"),
		message.NewToolCallMessage("call-1", "lookup", "{}"),
		message.NewToolCallResultMessage("call-1", "lookup", "result", false),
		message.NewCronJobCreatedMessage("Ping", "* * * * *", nil),
		message.NewTextMessage("m1", message.Agent),
		message.NewReasoningMessage("more thinking"),
		message.NewTextMessage("m2", message.User),
		message.NewReasoningMessage("newest thinking"),
	}
	require.NoError(t, NewMessageRepository(db).CreateBatch(ctx, session.ID, batch))

	got, err := sessionRepo.GetRecentMessages(ctx, session.ID, 10)
	require.NoError(t, err)
	require.Len(t, got, 5)
	assert.Equal(t, "m0", got[0].(*message.TextMessage).Content)
	assert.IsType(t, &message.ToolCallMessage{}, got[1])
	assert.IsType(t, &message.ToolCallResultMessage{}, got[2])
	assert.Equal(t, "m1", got[3].(*message.TextMessage).Content)
	assert.Equal(t, "m2", got[4].(*message.TextMessage).Content)

	tail, err := sessionRepo.GetRecentMessages(ctx, session.ID, 2)
	require.NoError(t, err)
	require.Len(t, tail, 2)
	assert.Equal(t, "m1", tail[0].(*message.TextMessage).Content)
	assert.Equal(t, "m2", tail[1].(*message.TextMessage).Content)
}

func TestSessionRepository_MapTypes(t *testing.T) {
	repo := &SessionRepository{}
	assert.Equal(t, models.PluginSession, repo.mapTypeToModel(domains.PluginSession))
	assert.Equal(t, models.UserSession, repo.mapTypeToModel(domains.SessionType("unknown")))
	assert.Equal(t, domains.PluginSession, repo.mapTypeToDomain(models.PluginSession))
	assert.Equal(t, domains.UserSession, repo.mapTypeToDomain(models.SessionType(99)))
}

func TestSessionRepository_UpdateDeleteMissingRows(t *testing.T) {
	repo, _ := newSessionTestRepository(t)

	assert.ErrorIs(t, repo.Update(context.Background(), &domains.Session{ID: "missing", Title: "Nope"}), ErrNotFound)
	assert.ErrorIs(t, repo.Delete(context.Background(), "missing"), ErrNotFound)
}

func TestSessionRepository_GetByIDWithMessages_LatestPage(t *testing.T) {
	sessionRepo, db := newSessionTestRepository(t)
	ctx := context.Background()
	user := &domains.Session{Title: "User", Type: domains.UserSession}
	require.NoError(t, sessionRepo.Create(ctx, user))

	messageRepo := NewMessageRepository(db)
	batch := make([]message.Message, 0, 55)
	for i := 0; i < 55; i++ {
		batch = append(batch, message.NewTextMessage(fmt.Sprintf("message-%d", i), message.User))
	}
	require.NoError(t, messageRepo.CreateBatch(ctx, user.ID, batch))

	_, latest, err := sessionRepo.GetByIDWithMessages(ctx, user.ID, nil, domains.UserSession)
	require.NoError(t, err)
	require.Len(t, latest, 50)
	assert.Equal(t, "message-5", latest[0].(*message.TextMessage).Content)
	assert.Equal(t, "message-54", latest[49].(*message.TextMessage).Content)

	cursor := batch[5].GetID()
	_, older, err := sessionRepo.GetByIDWithMessages(ctx, user.ID, &cursor, domains.UserSession)
	require.NoError(t, err)
	require.Len(t, older, 5)
	assert.Equal(t, "message-0", older[0].(*message.TextMessage).Content)
	assert.Equal(t, "message-4", older[4].(*message.TextMessage).Content)

	_, all, err := sessionRepo.GetAllMessages(ctx, user.ID, domains.UserSession)
	require.NoError(t, err)
	assert.Len(t, all, 55)
}
