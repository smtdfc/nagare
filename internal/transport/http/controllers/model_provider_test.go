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
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestController(t *testing.T) *ModelProviderController {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := repositories.NewModelProviderRepository(db)
	manager := modelprovider.NewModelProviderManager(logger.NewLogger(), repo)
	service := services.NewModelProviderService(mappers.NewModelProviderMapper(), manager)
	return NewModelProviderController(service)
}

func TestNewModelProviderController(t *testing.T) {
	service := services.NewModelProviderService(mappers.NewModelProviderMapper(), nil)

	controller := NewModelProviderController(service)

	require.NotNil(t, controller)
	assert.Same(t, service, controller.modelProviderService)
}

func TestModelProviderController_Add(t *testing.T) {
	controller := newTestController(t)
	app := fiber.New()
	app.Post("/", controller.Add)
	body := `{"model_provider":{"name":"OpenAI","base_url":"https://api.openai.com/v1","compatible":"openai","api_key":"secret"}}`
	request := httptest.NewRequest("POST", "/", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	response, err := app.Test(request)

	require.NoError(t, err)
	assert.Equal(t, fiber.StatusCreated, response.StatusCode)

	var payload map[string]any
	require.NoError(t, json.NewDecoder(response.Body).Decode(&payload))
	assert.Equal(t, true, payload["is_success"])
	data := payload["data"].(map[string]any)
	provider := data["model_provider"].(map[string]any)
	assert.NotEmpty(t, provider["id"])
	assert.Equal(t, "OpenAI", provider["name"])
	assert.Equal(t, "https://api.openai.com/v1", provider["base_url"])
	assert.Equal(t, "openai", provider["compatible"])
	assert.NotContains(t, provider, "api_key")
	assert.Nil(t, payload["error"])
}
