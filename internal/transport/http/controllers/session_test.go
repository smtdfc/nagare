package controllers

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/internal/conversation"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/internal/settings"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func newTestSessionController(t *testing.T) (*SessionController, *bun.DB) {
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
	service := services.NewSessionService(mappers.NewSessionMapper(), manager, conversationMgr, bus, settingMgr, nil, nil, conversation.NewInvocationRegistry(nil, nil))
	return NewSessionController(service), db
}

func TestNewSessionController(t *testing.T) {
	service := services.NewSessionService(mappers.NewSessionMapper(), nil, nil, eventbus.ProvideEventBus(), nil, nil, nil, nil)
	controller := NewSessionController(service)

	require.NotNil(t, controller)
	assert.Same(t, service, controller.sessionService)
}

func TestSessionController_CreateGetUpdateDelete(t *testing.T) {
	controller, db := newTestSessionController(t)
	ctx := t.Context()

	providerRepo := repositories.NewModelProviderRepository(db)
	first := &domains.ModelProvider{Name: "OpenAI", BaseURL: "https://api.openai.com/v1", Compatible: domains.OpenAI}
	second := &domains.ModelProvider{Name: "Anthropic", BaseURL: "https://api.anthropic.com/v1", Compatible: domains.OpenAI}
	require.NoError(t, providerRepo.Create(ctx, first))
	require.NoError(t, providerRepo.Create(ctx, second))

	app := fiber.New()
	app.Post("/sessions", controller.Create)
	app.Get("/sessions/:id", controller.Get)
	app.Put("/sessions/:id", controller.Update)
	app.Delete("/sessions/:id", controller.Delete)

	createdBody := fmt.Sprintf(`{"session":{"title":"Chat","current_model":"gpt-4","current_provider_id":"%s"}}`, first.ID)
	createdRequest := httptest.NewRequest("POST", "/sessions", strings.NewReader(createdBody))
	createdRequest.Header.Set("Content-Type", "application/json")
	createdResponse, err := app.Test(createdRequest)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusCreated, createdResponse.StatusCode)

	var createdPayload struct {
		Data struct {
			Session struct {
				ID string `json:"id"`
			} `json:"session"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(createdResponse.Body).Decode(&createdPayload))
	id := createdPayload.Data.Session.ID
	require.NotEmpty(t, id)

	getResponse, err := app.Test(httptest.NewRequest("GET", "/sessions/"+id, nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, getResponse.StatusCode)

	updateBody := fmt.Sprintf(`{"session":{"title":"Renamed","current_model":"gpt-4o","current_provider_id":"%s"}}`, second.ID)
	updateRequest := httptest.NewRequest("PUT", "/sessions/"+id, strings.NewReader(updateBody))
	updateRequest.Header.Set("Content-Type", "application/json")
	updateResponse, err := app.Test(updateRequest)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, updateResponse.StatusCode)

	deleteResponse, err := app.Test(httptest.NewRequest("DELETE", "/sessions/"+id, nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, deleteResponse.StatusCode)

	var deletePayload map[string]any
	require.NoError(t, json.NewDecoder(deleteResponse.Body).Decode(&deletePayload))
	assert.Equal(t, true, deletePayload["is_success"])
	assert.Equal(t, map[string]any{}, deletePayload["data"])

	getDeletedResponse, err := app.Test(httptest.NewRequest("GET", "/sessions/"+id, nil))
	require.NoError(t, err)
	assert.NotEqual(t, fiber.StatusOK, getDeletedResponse.StatusCode)
}

func TestSessionController_GetHistory_Cursor(t *testing.T) {
	controller, db := newTestSessionController(t)
	ctx := t.Context()
	session := &domains.Session{Title: "Chat", Type: domains.UserSession}
	require.NoError(t, repositories.NewSessionRepository(db).Create(ctx, session))
	messages := []message.Message{
		message.NewTextMessage("first", message.User),
		message.NewTextMessage("second", message.Agent),
	}
	require.NoError(t, repositories.NewMessageRepository(db).CreateBatch(ctx, session.ID, messages))

	app := fiber.New()
	app.Get("/sessions/:id/history", controller.GetHistory)
	request := httptest.NewRequest("GET", "/sessions/"+session.ID+"/history?cursor="+messages[1].GetID(), nil)
	response, err := app.Test(request)

	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, response.StatusCode)

	var payload struct {
		Data struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&payload))
	require.Len(t, payload.Data.Messages, 1)
	assert.Equal(t, "first", payload.Data.Messages[0].Content)
}

func TestSessionController_SendMessage(t *testing.T) {
	controller, db := newTestSessionController(t)
	session := &domains.Session{Title: "Chat", Type: domains.UserSession}
	require.NoError(t, repositories.NewSessionRepository(db).Create(t.Context(), session))

	app := fiber.New()
	app.Post("/sessions/:id/send", controller.SendMessage)
	request := httptest.NewRequest("POST", "/sessions/"+session.ID+"/send", strings.NewReader(`{"message":{"text":"hello"}}`))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)

	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, response.StatusCode)
	var payload struct {
		Data struct {
			InvokeID string `json:"invoke_id"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&payload))
	assert.NotEmpty(t, payload.Data.InvokeID)
}

func TestSessionController_CancelInvocation(t *testing.T) {
	controller, db := newTestSessionController(t)
	session := &domains.Session{Title: "Chat", Type: domains.UserSession}
	require.NoError(t, repositories.NewSessionRepository(db).Create(t.Context(), session))

	app := fiber.New()
	app.Post("/sessions/:id/invocations/:invoke_id/cancel", controller.CancelInvocation)
	response, err := app.Test(httptest.NewRequest("POST", "/sessions/"+session.ID+"/invocations/invoke-1/cancel", nil))

	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, response.StatusCode)
	var payload map[string]any
	require.NoError(t, json.NewDecoder(response.Body).Decode(&payload))
	assert.Equal(t, true, payload["is_success"])
}

func TestSessionController_List(t *testing.T) {
	controller, _ := newTestSessionController(t)
	app := fiber.New()
	app.Get("/sessions", controller.List)

	response, err := app.Test(httptest.NewRequest("GET", "/sessions", nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, response.StatusCode)
}
