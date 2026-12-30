package conversation

import (
	"context"
	"fmt"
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
	"github.com/uptrace/bun"
)

func newSessionTestManager(t *testing.T) (*SessionManager, *bun.DB) {
	t.Helper()
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := repositories.NewSessionRepository(db)
	providerMgr := modelprovider.NewModelProviderManager(
		logger.NewLogger(),
		repositories.NewModelProviderRepository(db),
	)
	return NewSessionManager(
		logger.NewLogger(),
		repo,
		repositories.NewMessageRepository(db),
		repositories.NewPluginRepository(db),
		repositories.NewChannelRepository(db),
		providerMgr,
		nil,
	), db
}

func TestSessionManager_CreateGetListUpdateDelete(t *testing.T) {
	manager, db := newSessionTestManager(t)
	ctx := context.Background()

	providerRepo := repositories.NewModelProviderRepository(db)
	first := &domains.ModelProvider{Name: "OpenAI", BaseURL: "https://api.openai.com/v1", Compatible: domains.OpenAI}
	second := &domains.ModelProvider{Name: "Anthropic", BaseURL: "https://api.anthropic.com/v1", Compatible: domains.OpenAI}
	require.NoError(t, providerRepo.Create(ctx, first))
	require.NoError(t, providerRepo.Create(ctx, second))

	created, err := manager.CreateUserSession(ctx, &domains.Session{Title: "Chat", CurrentModel: "gpt-4", CurrentProviderID: first.ID})
	require.NoError(t, err)
	assert.NotEmpty(t, created.ID)
	assert.Equal(t, domains.UserSession, created.Type)
	assert.Equal(t, "", created.PluginID)
	assert.Equal(t, "gpt-4", created.CurrentModel)
	assert.Equal(t, first.ID, created.CurrentProviderID)

	got, err := manager.GetUserSession(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, got.ID)

	listed, err := manager.ListUserSessions(ctx)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, created.ID, listed[0].ID)

	updated, err := manager.UpdateUserSession(ctx, &domains.Session{ID: created.ID, Title: "Renamed", CurrentModel: "gpt-4o", CurrentProviderID: second.ID})
	require.NoError(t, err)
	assert.Equal(t, "Renamed", updated.Title)
	assert.Equal(t, "gpt-4o", updated.CurrentModel)
	assert.Equal(t, second.ID, updated.CurrentProviderID)

	deleted, err := manager.DeleteUserSession(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, deleted.ID)

	_, err = manager.GetUserSession(ctx, created.ID)
	assert.Equal(t, apperrors.ErrSessionNotFound, err)
}

func TestSessionManager_CreateRejectsMissingCurrentProvider(t *testing.T) {
	manager, _ := newSessionTestManager(t)

	created, err := manager.CreateUserSession(context.Background(), &domains.Session{
		Title:             "Chat",
		CurrentProviderID: "missing-provider",
	})

	assert.Nil(t, created)
	assert.Equal(t, apperrors.ErrCurrentProviderNotFound, err)
}

func TestSessionManager_UpdateRejectsMissingCurrentProvider(t *testing.T) {
	manager, db := newSessionTestManager(t)
	ctx := context.Background()
	providerRepo := repositories.NewModelProviderRepository(db)
	provider := &domains.ModelProvider{Name: "OpenAI", BaseURL: "https://api.openai.com/v1", Compatible: domains.OpenAI}
	require.NoError(t, providerRepo.Create(ctx, provider))
	session, err := manager.CreateUserSession(ctx, &domains.Session{Title: "Chat", CurrentProviderID: provider.ID})
	require.NoError(t, err)

	updated, err := manager.UpdateUserSession(ctx, &domains.Session{
		ID:                session.ID,
		Title:             "Changed",
		CurrentProviderID: "missing-provider",
	})

	assert.Nil(t, updated)
	assert.Equal(t, apperrors.ErrCurrentProviderNotFound, err)
	unchanged, err := manager.GetUserSession(ctx, session.ID)
	require.NoError(t, err)
	assert.Equal(t, "Chat", unchanged.Title)
	assert.Equal(t, provider.ID, unchanged.CurrentProviderID)
}

func TestSessionManager_GetWrongType(t *testing.T) {
	manager, _ := newSessionTestManager(t)
	ctx := context.Background()

	plugin, err := manager.createSession(ctx, &domains.Session{Title: "Plugin chat"}, domains.PluginSession, "plugin-1", "telegram:1")
	require.NoError(t, err)

	_, err = manager.GetUserSession(ctx, plugin.ID)
	assert.Equal(t, apperrors.ErrSessionNotFound, err)
}

func TestSessionManager_MissingRecords(t *testing.T) {
	manager, _ := newSessionTestManager(t)
	ctx := context.Background()

	_, err := manager.GetUserSession(ctx, "missing")
	assert.Equal(t, apperrors.ErrSessionNotFound, err)

	_, err = manager.UpdateUserSession(ctx, &domains.Session{ID: "missing", Title: "Nope"})
	assert.Equal(t, apperrors.ErrSessionNotFound, err)

	_, err = manager.DeleteUserSession(ctx, "missing")
	assert.Equal(t, apperrors.ErrSessionNotFound, err)
}

func TestSessionManager_UpdateNil(t *testing.T) {
	manager, _ := newSessionTestManager(t)

	got, err := manager.UpdateUserSession(context.Background(), nil)

	assert.Nil(t, got)
	assert.Equal(t, apperrors.ErrBadRequest, err)
}

func TestSessionManager_CreateNilDoesNotPanic(t *testing.T) {
	manager, _ := newSessionTestManager(t)

	assert.NotPanics(t, func() {
		_, _ = manager.CreateUserSession(context.Background(), nil)
	})
}

func TestSessionManager_MissingDatabaseMapsErrors(t *testing.T) {
	manager, db := newSessionTestManager(t)
	require.NoError(t, db.Close())

	_, err := manager.CreateUserSession(context.Background(), &domains.Session{Title: "Chat"})
	assert.Equal(t, apperrors.ErrCreateSessionFailed, err)

	_, err = manager.ListUserSessions(context.Background())
	assert.Equal(t, apperrors.ErrListSessionsFailed, err)
}

func TestSessionManager_PrepareConversationReturnsRecentMessages(t *testing.T) {
	manager, db := newSessionTestManager(t)
	ctx := context.Background()

	session, err := manager.CreateUserSession(ctx, &domains.Session{Title: "Chat"})
	require.NoError(t, err)

	messageRepo := repositories.NewMessageRepository(db)
	batch := make([]message.Message, 0, prepareMessageLimit+5)
	for i := 0; i < prepareMessageLimit+5; i++ {
		batch = append(batch, message.NewTextMessage(fmt.Sprintf("message-%d", i), message.User))
	}
	require.NoError(t, messageRepo.CreateBatch(ctx, session.ID, batch))

	conversation, err := manager.prepareConversation(ctx, session.ID)
	require.NoError(t, err)
	require.NotNil(t, conversation)
	assert.Equal(t, session.ID, conversation.Session.ID)
	require.Len(t, conversation.Messages, prepareMessageLimit)
	assert.Equal(t, "message-5", conversation.Messages[0].(*message.TextMessage).Content)
	assert.Equal(t, "message-44", conversation.Messages[prepareMessageLimit-1].(*message.TextMessage).Content)
}

func TestSessionManager_PrepareConversationMissingSession(t *testing.T) {
	manager, _ := newSessionTestManager(t)

	_, err := manager.prepareConversation(context.Background(), "missing")

	assert.Equal(t, apperrors.ErrSessionNotFound, err)
}

func TestSessionManager_UserSessionHasNoChannel(t *testing.T) {
	manager, _ := newSessionTestManager(t)
	ctx := context.Background()

	session, err := manager.CreateUserSession(ctx, &domains.Session{Title: "Chat"})
	require.NoError(t, err)

	_, err = manager.GetChannelBySessionID(ctx, session.ID)
	assert.Equal(t, apperrors.ErrChannelNotFound, err)
}

func TestSessionManager_PreparePluginSessionChannelLifecycle(t *testing.T) {
	manager, db := newSessionTestManager(t)
	ctx := context.Background()

	plugin := &domains.Plugin{
		PackageName:     "com.example.telegram",
		Name:            "Telegram",
		Features:        []domains.Feature{domains.ChatFeature},
		Version:         "1.0.0",
		SignatureStatus: domains.SignatureStatusUnsigned,
		IsActive:        true,
	}
	require.NoError(t, repositories.NewPluginRepository(db).Create(ctx, plugin))
	provider := &domains.ModelProvider{Name: "OpenAI", BaseURL: "https://api.openai.com/v1", Compatible: domains.OpenAI}
	require.NoError(t, repositories.NewModelProviderRepository(db).Create(ctx, provider))

	session, err := manager.PreparePluginSession(ctx, "telegram:42", "Telegram Group", plugin.ID)
	require.NoError(t, err)
	assert.Equal(t, "telegram:42 (Telegram Group)", session.Title)

	again, err := manager.PreparePluginSession(ctx, "telegram:42", "Telegram Group", plugin.ID)
	require.NoError(t, err)
	assert.Equal(t, session.ID, again.ID)

	renamed, err := manager.PreparePluginSession(ctx, "telegram:42", "Renamed Group", plugin.ID)
	require.NoError(t, err)
	assert.Equal(t, "telegram:42 (Renamed Group)", renamed.Title)

	resolved, err := manager.GetPluginSessionByChannel(ctx, "telegram:42", plugin.ID)
	require.NoError(t, err)
	assert.Equal(t, session.ID, resolved.ID)

	channel, err := manager.GetChannelBySessionID(ctx, session.ID)
	require.NoError(t, err)
	assert.Equal(t, plugin.ID, channel.PluginID)
	assert.Equal(t, "telegram:42", channel.ExternalID)
	assert.True(t, channel.IsActive)
	assert.True(t, channel.AllowMessages)
	require.NoError(t, manager.EnsureChannelAllowsMessages(ctx, session.ID))

	inactive := false
	updated, err := manager.UpdateChannel(ctx, channel.ID, domains.ChannelUpdate{IsActive: &inactive})
	require.NoError(t, err)
	assert.False(t, updated.IsActive)
	assert.True(t, updated.AllowMessages)
	assert.Equal(t, apperrors.ErrChannelDisabled, manager.EnsureChannelAllowsMessages(ctx, session.ID))

	active := true
	allow := false
	updated, err = manager.UpdateChannel(ctx, channel.ID, domains.ChannelUpdate{IsActive: &active, AllowMessages: &allow})
	require.NoError(t, err)
	assert.True(t, updated.IsActive)
	assert.False(t, updated.AllowMessages)
	assert.Equal(t, apperrors.ErrChannelMessagesNotAllowed, manager.EnsureChannelAllowsMessages(ctx, session.ID))

	providerID := provider.ID
	model := "gpt-4o"
	updated, err = manager.UpdateChannel(ctx, channel.ID, domains.ChannelUpdate{
		CurrentProviderID: &providerID,
		CurrentModel:      &model,
	})
	require.NoError(t, err)
	assert.Equal(t, provider.ID, updated.CurrentProviderID)
	assert.Equal(t, "gpt-4o", updated.CurrentModel)

	storedSession, err := manager.GetSession(ctx, session.ID)
	require.NoError(t, err)
	assert.Equal(t, provider.ID, storedSession.CurrentProviderID)
	assert.Equal(t, "gpt-4o", storedSession.CurrentModel)

	missingProvider := "missing"
	_, err = manager.UpdateChannel(ctx, channel.ID, domains.ChannelUpdate{CurrentProviderID: &missingProvider})
	assert.Equal(t, apperrors.ErrCurrentProviderNotFound, err)

	_, err = manager.UpdateChannel(ctx, "missing", domains.ChannelUpdate{IsActive: &active})
	assert.Equal(t, apperrors.ErrChannelNotFound, err)

	require.NoError(t, manager.DeleteChannel(ctx, channel.ID))
	_, err = manager.GetChannelBySessionID(ctx, session.ID)
	assert.Equal(t, apperrors.ErrChannelNotFound, err)
	_, err = manager.GetSession(ctx, session.ID)
	assert.Equal(t, apperrors.ErrSessionNotFound, err)
	assert.Equal(t, apperrors.ErrChannelNotFound, manager.DeleteChannel(ctx, "missing"))
}
