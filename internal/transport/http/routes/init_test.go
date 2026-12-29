package routes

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
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/internal/settings"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/controllers"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRouterInitializer_RegistersModelProviderRoute(t *testing.T) {
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := repositories.NewModelProviderRepository(db)
	manager := modelprovider.NewModelProviderManager(logger.NewLogger(), repo)
	service := services.NewModelProviderService(mappers.NewModelProviderMapper(), manager)
	controller := controllers.NewModelProviderController(service)
	sessionRepo := repositories.NewSessionRepository(db)
	sessionMgr := conversation.NewSessionManager(
		logger.NewLogger(),
		sessionRepo,
		repositories.NewMessageRepository(db),
		repositories.NewPluginRepository(db),
		repositories.NewChannelRepository(db),
		manager,
		nil,
	)
	conversationMgr := conversation.NewConversationManager(
		logger.NewLogger(),
		repositories.NewMessageRepository(db),
		sessionMgr,
	)
	bus := eventbus.ProvideEventBus()
	t.Cleanup(bus.Close)
	kvRepo := repositories.NewKVRepository(db)
	settingMgr := settings.NewSettingManager(logger.NewLogger(), kvRepo, manager)
	sessionService := services.NewSessionService(mappers.NewSessionMapper(), sessionMgr, conversationMgr, bus, settingMgr, nil, nil, conversation.NewInvocationRegistry(nil, nil))
	sessionController := controllers.NewSessionController(sessionService)
	settingService := services.NewSettingService(mappers.NewSettingMapper(), settingMgr)
	settingController := controllers.NewSettingController(settingService)
	app := fiber.New()

	initializer := NewRouterInitializer(controller, sessionController, settingController, controllers.NewAuthController(nil), controllers.NewPluginController(nil, logger.NewLogger()), controllers.NewCronJobController(nil), nil, nil, nil, nil, nil, nil)
	require.NotNil(t, initializer)
	initializer.Init(app, nil)

	body := `{"model_provider":{"name":"OpenAI","base_url":"https://api.openai.com/v1","compatible":"openai","api_key":"secret"}}`
	request := httptest.NewRequest(string(rest.AddModelProviderMethod), rest.AddModelProviderEndpoint, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusCreated, response.StatusCode)

	getResponse, err := app.Test(httptest.NewRequest(string(rest.ListModelProvidersMethod), rest.ListModelProvidersEndpoint, nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, getResponse.StatusCode)

	var payload struct {
		Data struct {
			ModelProviders []map[string]any `json:"model_providers"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(getResponse.Body).Decode(&payload))
	require.Len(t, payload.Data.ModelProviders, 1)
	assert.Equal(t, "OpenAI", payload.Data.ModelProviders[0]["name"])

	providerID := payload.Data.ModelProviders[0]["id"].(string)
	createSessionBody := fmt.Sprintf(`{"session":{"title":"Chat","current_model":"gpt-4","current_provider_id":"%s"}}`, providerID)
	createSessionRequest := httptest.NewRequest(string(rest.CreateSessionMethod), rest.CreateSessionEndpoint, strings.NewReader(createSessionBody))
	createSessionRequest.Header.Set("Content-Type", "application/json")
	createSessionResponse, err := app.Test(createSessionRequest)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusCreated, createSessionResponse.StatusCode)

	var sessionPayload struct {
		Data struct {
			Session struct {
				ID string `json:"id"`
			} `json:"session"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(createSessionResponse.Body).Decode(&sessionPayload))
	id := sessionPayload.Data.Session.ID
	require.NotEmpty(t, id)

	sendRequest := httptest.NewRequest(string(rest.SendMessageMethod), "/api/v1/sessions/"+id+"/send", strings.NewReader(`{"message":{"text":"hello"}}`))
	sendRequest.Header.Set("Content-Type", "application/json")
	sendResponse, err := app.Test(sendRequest)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, sendResponse.StatusCode)
	var sendPayload struct {
		Data struct {
			InvokeID string `json:"invoke_id"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(sendResponse.Body).Decode(&sendPayload))
	assert.NotEmpty(t, sendPayload.Data.InvokeID)

	messages := []message.Message{
		message.NewTextMessage("first", message.User),
		message.NewTextMessage("second", message.Agent),
	}
	require.NoError(t, repositories.NewMessageRepository(db).CreateBatch(t.Context(), id, messages))
	historyURL := fmt.Sprintf("%s?cursor=%s", "/api/v1/sessions/"+id+"/history", messages[1].GetID())
	historyResponse, err := app.Test(httptest.NewRequest(string(rest.GetHistoryMethod), historyURL, nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, historyResponse.StatusCode)

	var historyPayload struct {
		Data struct {
			Messages []map[string]any `json:"messages"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(historyResponse.Body).Decode(&historyPayload))
	require.Len(t, historyPayload.Data.Messages, 1)
	assert.Equal(t, "first", historyPayload.Data.Messages[0]["content"])

	deleteRequest := httptest.NewRequest(string(rest.DeleteSessionMethod), "/api/v1/sessions/"+id, nil)
	deleteResponse, err := app.Test(deleteRequest)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, deleteResponse.StatusCode)

	var deletePayload map[string]any
	require.NoError(t, json.NewDecoder(deleteResponse.Body).Decode(&deletePayload))
	assert.Equal(t, true, deletePayload["is_success"])
	assert.Equal(t, map[string]any{}, deletePayload["data"])

	settingsRequest := httptest.NewRequest(string(rest.UpdateConversationSettingsMethod), rest.UpdateConversationSettingsEndpoint, strings.NewReader(`{"conversation_setting":{"default_chat_model":"gpt-4.1","max_output_token":2048}}`))
	settingsRequest.Header.Set("Content-Type", "application/json")
	settingsResponse, err := app.Test(settingsRequest)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, settingsResponse.StatusCode)

	var settingsPayload struct {
		Data struct {
			ConversationSetting struct {
				DefaultChatModel string `json:"default_chat_model"`
				MaxOutputToken   int    `json:"max_output_token"`
			} `json:"conversation_setting"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(settingsResponse.Body).Decode(&settingsPayload))
	assert.Equal(t, "gpt-4.1", settingsPayload.Data.ConversationSetting.DefaultChatModel)
	assert.Equal(t, 2048, settingsPayload.Data.ConversationSetting.MaxOutputToken)

	getSettingsResponse, err := app.Test(httptest.NewRequest(string(rest.GetConversationSettingsMethod), rest.GetConversationSettingsEndpoint, nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, getSettingsResponse.StatusCode)
}
