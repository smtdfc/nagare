package conversation

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newConversationTestManager(t *testing.T) (*ConversationManager, *SessionManager) {
	t.Helper()
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	sessionRepo := repositories.NewSessionRepository(db)
	messageRepo := repositories.NewMessageRepository(db)
	providerMgr := modelprovider.NewModelProviderManager(logger.NewLogger(), repositories.NewModelProviderRepository(db))
	sessionMgr := NewSessionManager(
		logger.NewLogger(),
		sessionRepo,
		messageRepo,
		repositories.NewPluginRepository(db),
		repositories.NewChannelRepository(db),
		providerMgr,
		nil,
	)
	conversationMgr := NewConversationManager(logger.NewLogger(), messageRepo, sessionMgr)
	return conversationMgr, sessionMgr
}

func TestConversationManager_AddBatchMessagesAndGetHistory(t *testing.T) {
	manager, sessionMgr := newConversationTestManager(t)
	ctx := context.Background()
	session, err := sessionMgr.CreateUserSession(ctx, &domains.Session{Title: "Chat"})
	require.NoError(t, err)
	messages := []message.Message{
		message.NewTextMessage("hello", message.User),
		message.NewTextMessage("world", message.Agent),
		message.NewReasoningMessage("thinking"),
	}

	require.NoError(t, manager.AddBatchMessages(ctx, session.ID, messages))

	history, err := manager.GetUserHistory(ctx, session.ID, nil)
	require.NoError(t, err)
	require.NotNil(t, history)
	assert.Equal(t, session.ID, history.Session.ID)
	require.Len(t, history.Messages, 3)
	assert.Equal(t, "hello", history.Messages[0].(*message.TextMessage).Content)
	assert.Equal(t, "world", history.Messages[1].(*message.TextMessage).Content)
	assert.Equal(t, message.Reasoning, history.Messages[2].GetType())

	cursor := messages[2].GetID()
	history, err = manager.GetUserHistory(ctx, session.ID, &cursor)
	require.NoError(t, err)
	require.Len(t, history.Messages, 2)
	assert.Equal(t, "hello", history.Messages[0].(*message.TextMessage).Content)
}

func TestConversationManager_Errors(t *testing.T) {
	manager, _ := newConversationTestManager(t)
	ctx := context.Background()

	assert.Equal(t, apperrors.ErrSessionNotFound, manager.AddBatchMessages(ctx, "missing", []message.Message{message.NewTextMessage("x", message.User)}))
	_, err := manager.GetUserHistory(ctx, "missing", nil)
	assert.Equal(t, apperrors.ErrSessionNotFound, err)

	sessionManagerOnly := NewConversationManager(logger.NewLogger(), nil, nil)
	_, err = sessionManagerOnly.GetUserHistory(ctx, "session", nil)
	assert.Equal(t, apperrors.ErrGetSessionFailed, err)
}

func TestConversationManager_GetHistory_MissingCursor(t *testing.T) {
	manager, sessionMgr := newConversationTestManager(t)
	ctx := context.Background()
	session, err := sessionMgr.CreateUserSession(ctx, &domains.Session{Title: "Chat"})
	require.NoError(t, err)
	require.NoError(t, manager.AddBatchMessages(ctx, session.ID, []message.Message{message.NewTextMessage("hello", message.User)}))

	cursor := "missing-message"
	_, err = manager.GetUserHistory(ctx, session.ID, &cursor)
	assert.Equal(t, apperrors.ErrMessageNotFound, err)
}
