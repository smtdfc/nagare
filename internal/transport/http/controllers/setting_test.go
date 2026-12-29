package controllers

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/internal/settings"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestSettingController(t *testing.T) *SettingController {
	t.Helper()
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "settings.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := repositories.NewKVRepository(db)
	providerMgr := modelprovider.NewModelProviderManager(logger.NewLogger(), repositories.NewModelProviderRepository(db))
	manager := settings.NewSettingManager(logger.NewLogger(), repo, providerMgr)
	service := services.NewSettingService(mappers.NewSettingMapper(), manager)
	return NewSettingController(service)
}

func TestSettingController_GetAndUpdateGeneral(t *testing.T) {
	controller := newTestSettingController(t)
	app := fiber.New()
	app.Get("/settings/conversation", controller.GetGeneral)
	app.Put("/settings/conversation", controller.UpdateGeneral)

	getResponse, err := app.Test(httptest.NewRequest("GET", "/settings/conversation", nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, getResponse.StatusCode)

	body := `{"conversation_setting":{"default_chat_model":"gpt-4.1","max_output_token":4096}}`
	request := httptest.NewRequest("PUT", "/settings/conversation", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	updateResponse, err := app.Test(request)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, updateResponse.StatusCode)

	var payload struct {
		Data struct {
			ConversationSetting struct {
				DefaultChatModel string `json:"default_chat_model"`
				MaxOutputToken   *int   `json:"max_output_token"`
			} `json:"conversation_setting"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(updateResponse.Body).Decode(&payload))
	assert.Equal(t, "gpt-4.1", payload.Data.ConversationSetting.DefaultChatModel)
	require.NotNil(t, payload.Data.ConversationSetting.MaxOutputToken)
	assert.Equal(t, 4096, *payload.Data.ConversationSetting.MaxOutputToken)
}

func TestNewSettingController(t *testing.T) {
	service := services.NewSettingService(mappers.NewSettingMapper(), nil)
	controller := NewSettingController(service)

	require.NotNil(t, controller)
	assert.Same(t, service, controller.settingService)
}
