package services

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/conversation"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/internal/settings"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func newTestSessionService(t *testing.T) (*SessionService, *bun.DB) {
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
	manager := conversation.NewSessionManager(
		logger.NewLogger(),
		repo,
		repositories.NewMessageRepository(db),
		repositories.NewPluginRepository(db),
		repositories.NewChannelRepository(db),
		providerMgr,
		nil,
	)
	conversationMgr := conversation.NewConversationManager(
		logger.NewLogger(),
		repositories.NewMessageRepository(db),
		manager,
	)
	bus := eventbus.ProvideEventBus()
	t.Cleanup(bus.Close)
	settingMgr := settings.NewSettingManager(
		logger.NewLogger(),
		repositories.NewKVRepository(db),
		providerMgr,
	)
	return NewSessionService(mappers.NewSessionMapper(), manager, conversationMgr, bus, settingMgr, nil, nil, conversation.NewInvocationRegistry(nil, nil)), db
}

func TestNewSessionService(t *testing.T) {
	mapper := mappers.NewSessionMapper()
	manager := conversation.NewSessionManager(logger.NewLogger(), nil, nil, nil, nil, nil, nil)
	service := NewSessionService(mapper, manager, nil, eventbus.ProvideEventBus(), nil, nil, nil, nil)

	require.NotNil(t, service)
	assert.Same(t, mapper, service.sessionMapper)
	assert.Same(t, manager, service.sessionMgr)
}

func TestSessionService_CreateGetListUpdateDelete(t *testing.T) {
	service, db := newTestSessionService(t)
	ctx := context.Background()

	providerRepo := repositories.NewModelProviderRepository(db)
	first := &domains.ModelProvider{Name: "OpenAI", BaseURL: "https://api.openai.com/v1", Compatible: domains.OpenAI}
	second := &domains.ModelProvider{Name: "Anthropic", BaseURL: "https://api.anthropic.com/v1", Compatible: domains.OpenAI}
	require.NoError(t, providerRepo.Create(ctx, first))
	require.NoError(t, providerRepo.Create(ctx, second))

	created, err := service.CreateSession(ctx, &rest.CreateSessionRequest{
		Session: rest.SessionCreate{Title: "Chat", CurrentModel: "gpt-4", CurrentProviderID: first.ID},
	})
	require.NoError(t, err)
	require.NotNil(t, created.Session)
	assert.NotEmpty(t, created.Session.ID)
	assert.Equal(t, "gpt-4", created.Session.CurrentModel)
	assert.Equal(t, first.ID, created.Session.CurrentProviderID)

	got, err := service.GetSession(ctx, &rest.GetSessionRequest{ID: created.Session.ID})
	require.NoError(t, err)
	assert.Equal(t, created.Session.ID, got.Session.ID)

	listed, err := service.ListSessions(ctx)
	require.NoError(t, err)
	require.Len(t, listed.Sessions, 1)

	updated, err := service.UpdateSession(ctx, &rest.UpdateSessionRequest{
		ID:      created.Session.ID,
		Session: rest.SessionUpdate{Title: "Renamed", CurrentModel: "gpt-4o", CurrentProviderID: second.ID},
	})
	require.NoError(t, err)
	assert.Equal(t, "Renamed", updated.Session.Title)
	assert.Equal(t, "gpt-4o", updated.Session.CurrentModel)
	assert.Equal(t, second.ID, updated.Session.CurrentProviderID)

	deleted, err := service.DeleteSession(ctx, &rest.DeleteSessionRequest{ID: created.Session.ID})
	require.NoError(t, err)
	require.NotNil(t, deleted)
	assert.Equal(t, &rest.DeleteSessionResponse{}, deleted)

	_, err = service.GetSession(ctx, &rest.GetSessionRequest{ID: created.Session.ID})
	assert.Equal(t, apperrors.ErrSessionNotFound, err)
}

func TestSessionService_GetHistory_WithCursor(t *testing.T) {
	service, db := newTestSessionService(t)
	ctx := context.Background()
	created, err := service.CreateSession(ctx, &rest.CreateSessionRequest{Session: rest.SessionCreate{Title: "Chat"}})
	require.NoError(t, err)
	messages := []message.Message{
		message.NewTextMessage("first", message.User),
		message.NewTextMessage("second", message.Agent),
	}
	require.NoError(t, repositories.NewMessageRepository(db).CreateBatch(ctx, created.Session.ID, messages))

	cursor := messages[1].GetID()
	response, err := service.GetHistory(ctx, &rest.GetHistoryRequest{ID: created.Session.ID, Cursor: &cursor})

	require.NoError(t, err)
	require.Len(t, response.Messages, 1)
	assert.Equal(t, "first", response.Messages[0].(*message.TextMessage).Content)

	emptyCursor := ""
	response, err = service.GetHistory(ctx, &rest.GetHistoryRequest{ID: created.Session.ID, Cursor: &emptyCursor})
	require.NoError(t, err)
	assert.Len(t, response.Messages, 2)
}

func TestSessionService_GetHistory_BadRequestAndMissingSession(t *testing.T) {
	service, _ := newTestSessionService(t)
	ctx := context.Background()

	response, err := service.GetHistory(ctx, nil)
	assert.Nil(t, response)
	assert.Equal(t, apperrors.ErrBadRequest, err)

	response, err = service.GetHistory(ctx, &rest.GetHistoryRequest{})
	assert.Nil(t, response)
	assert.Equal(t, apperrors.ErrBadRequest, err)

	response, err = service.GetHistory(ctx, &rest.GetHistoryRequest{ID: "missing"})
	assert.Nil(t, response)
	assert.Equal(t, apperrors.ErrSessionNotFound, err)
}

func TestSessionService_SendMessagePublishesConversationEvent(t *testing.T) {
	service, _ := newTestSessionService(t)
	created, err := service.CreateSession(context.Background(), &rest.CreateSessionRequest{
		Session: rest.SessionCreate{Title: "Chat"},
	})
	require.NoError(t, err)

	var published eventbus.SendConversationMessage
	called := false
	subscription, err := service.eventBus.Subscribe(eventbus.SendConversationMessageEvent, func(payload any) {
		envelope, ok := payload.(eventbus.Payload)
		require.True(t, ok)
		data, decodeErr := eventbus.DecodePayload[eventbus.SendConversationMessage](envelope)
		require.NoError(t, decodeErr)
		published = data
		called = true
	})
	require.NoError(t, err)
	t.Cleanup(subscription.Unsubscribe)

	response, err := service.SendMessage(context.Background(), &rest.SendMessageRequest{
		ID:      created.Session.ID,
		Message: rest.InputMessage{Text: "hello"},
	})

	require.NoError(t, err)
	require.NotNil(t, response)
	assert.NotEmpty(t, response.InvokeID)
	assert.True(t, called)
	assert.Equal(t, response.InvokeID, published.InvokeID)
	assert.Equal(t, created.Session.ID, published.SessionID)
	assert.Equal(t, eventbus.ConversationRoleUser, published.Role)
	require.Len(t, published.Message, 1)
	assert.Equal(t, "hello", published.Message[0].(*message.TextMessage).Content)
}

func TestSessionService_SendMessageRejectsMissingSession(t *testing.T) {
	service, _ := newTestSessionService(t)

	response, err := service.SendMessage(context.Background(), &rest.SendMessageRequest{
		ID:      "missing-session",
		Message: rest.InputMessage{Text: "hello"},
	})

	assert.Nil(t, response)
	assert.Equal(t, apperrors.ErrSessionNotFound, err)
}

func TestSessionService_CancelInvocation(t *testing.T) {
	service, _ := newTestSessionService(t)
	ctx := context.Background()
	created, err := service.CreateSession(ctx, &rest.CreateSessionRequest{
		Session: rest.SessionCreate{Title: "Chat"},
	})
	require.NoError(t, err)

	invocation, err := service.invocationRegistry.Start(ctx, conversation.InvocationSpec{ID: "invoke-1", SessionID: created.Session.ID})
	require.NoError(t, err)

	response, err := service.CancelInvocation(ctx, &rest.CancelInvocationRequest{
		ID:       created.Session.ID,
		InvokeID: "invoke-1",
	})

	require.NoError(t, err)
	assert.Equal(t, &rest.CancelInvocationResponse{}, response)
	assert.ErrorIs(t, invocation.Context.Err(), context.Canceled)
}

func TestSessionService_CancelInvocationRejectsInvalidRequest(t *testing.T) {
	service, _ := newTestSessionService(t)
	ctx := context.Background()

	response, err := service.CancelInvocation(ctx, nil)
	assert.Nil(t, response)
	assert.Equal(t, apperrors.ErrBadRequest, err)

	response, err = service.CancelInvocation(ctx, &rest.CancelInvocationRequest{ID: "session-1"})
	assert.Nil(t, response)
	assert.Equal(t, apperrors.ErrBadRequest, err)

	response, err = service.CancelInvocation(ctx, &rest.CancelInvocationRequest{ID: "missing", InvokeID: "invoke-1"})
	assert.Nil(t, response)
	assert.Equal(t, apperrors.ErrSessionNotFound, err)
}

func TestSessionService_BadRequests(t *testing.T) {
	service, _ := newTestSessionService(t)
	ctx := context.Background()

	got, err := service.CreateSession(ctx, nil)
	assert.Nil(t, got)
	assert.Equal(t, apperrors.ErrBadRequest, err)

	gotGet, err := service.GetSession(ctx, &rest.GetSessionRequest{})
	assert.Nil(t, gotGet)
	assert.Equal(t, apperrors.ErrBadRequest, err)

	gotUpdate, err := service.UpdateSession(ctx, &rest.UpdateSessionRequest{})
	assert.Nil(t, gotUpdate)
	assert.Equal(t, apperrors.ErrBadRequest, err)

	gotDelete, err := service.DeleteSession(ctx, &rest.DeleteSessionRequest{})
	assert.Nil(t, gotDelete)
	assert.Equal(t, apperrors.ErrBadRequest, err)
}

func TestSessionService_Compact(t *testing.T) {
	service, db := newTestSessionService(t)
	ctx := context.Background()

	sessionRepo := repositories.NewSessionRepository(db)
	session := &domains.Session{Title: "Chat", Type: domains.UserSession}
	require.NoError(t, sessionRepo.Create(ctx, session))

	response, err := service.Compact(ctx, &rest.CompactSessionRequest{ID: session.ID})
	require.NoError(t, err)
	assert.Equal(t, session.ID, response.SessionID)
	assert.NotEmpty(t, response.InvokeID)

	_, err = service.Compact(ctx, &rest.CompactSessionRequest{ID: "missing"})
	assert.Equal(t, apperrors.ErrSessionNotFound, err)
}
