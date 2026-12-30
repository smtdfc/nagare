package controllers

import (
	"context"
	"encoding/json"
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
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func newTestChannelController(t *testing.T) (*ChannelController, *conversation.SessionManager, *bun.DB) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	providerMgr := modelprovider.NewModelProviderManager(
		logger.NewLogger(),
		repositories.NewModelProviderRepository(db),
	)
	manager := conversation.NewSessionManager(
		logger.NewLogger(),
		repositories.NewSessionRepository(db),
		repositories.NewMessageRepository(db),
		repositories.NewPluginRepository(db),
		repositories.NewChannelRepository(db),
		providerMgr,
		nil,
	)
	service := services.NewChannelService(manager, mappers.NewChannelMapper())
	return NewChannelController(service), manager, db
}

func TestChannelController_ListAndUpdate(t *testing.T) {
	controller, manager, db := newTestChannelController(t)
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

	session, err := manager.PreparePluginSession(ctx, "telegram:42", "Telegram Group", plugin.ID)
	require.NoError(t, err)
	channel, err := manager.GetChannelBySessionID(ctx, session.ID)
	require.NoError(t, err)

	app := fiber.New()
	app.Get("/channels", controller.List)
	app.Patch("/channels/:id", controller.Update)

	response, err := app.Test(httptest.NewRequest("GET", "/channels", nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, response.StatusCode)

	var listPayload struct {
		Data struct {
			Channels []struct {
				ID           string `json:"id"`
				SessionTitle string `json:"session_title"`
				IsActive     bool   `json:"is_active"`
			} `json:"channels"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&listPayload))
	require.Len(t, listPayload.Data.Channels, 1)
	assert.Equal(t, channel.ID, listPayload.Data.Channels[0].ID)
	assert.Equal(t, "telegram:42 (Telegram Group)", listPayload.Data.Channels[0].SessionTitle)
	assert.True(t, listPayload.Data.Channels[0].IsActive)

	request := httptest.NewRequest("PATCH", "/channels/"+channel.ID, strings.NewReader(`{"is_active":false}`))
	request.Header.Set("Content-Type", "application/json")
	response, err = app.Test(request)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, response.StatusCode)

	var updatePayload struct {
		Data struct {
			Channel struct {
				IsActive          bool   `json:"is_active"`
				AllowMessages     bool   `json:"allow_messages"`
				CurrentProviderID string `json:"current_provider_id"`
				CurrentModel      string `json:"current_model"`
			} `json:"channel"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&updatePayload))
	assert.False(t, updatePayload.Data.Channel.IsActive)
	assert.True(t, updatePayload.Data.Channel.AllowMessages)
}

func TestChannelController_UpdateModel(t *testing.T) {
	controller, manager, db := newTestChannelController(t)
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
	channel, err := manager.GetChannelBySessionID(ctx, session.ID)
	require.NoError(t, err)

	app := fiber.New()
	app.Patch("/channels/:id", controller.Update)
	app.Delete("/channels/:id", controller.Delete)

	body := `{"current_provider_id":"` + provider.ID + `","current_model":"gpt-4o"}`
	request := httptest.NewRequest("PATCH", "/channels/"+channel.ID, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, response.StatusCode)

	var payload struct {
		Data struct {
			Channel struct {
				CurrentProviderID string `json:"current_provider_id"`
				CurrentModel      string `json:"current_model"`
			} `json:"channel"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&payload))
	assert.Equal(t, provider.ID, payload.Data.Channel.CurrentProviderID)
	assert.Equal(t, "gpt-4o", payload.Data.Channel.CurrentModel)

	stored, err := manager.GetSession(ctx, session.ID)
	require.NoError(t, err)
	assert.Equal(t, provider.ID, stored.CurrentProviderID)
	assert.Equal(t, "gpt-4o", stored.CurrentModel)

	deleteRequest := httptest.NewRequest("DELETE", "/channels/"+channel.ID, nil)
	deleteResponse, err := app.Test(deleteRequest)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, deleteResponse.StatusCode)
	_, err = manager.GetChannelBySessionID(ctx, session.ID)
	assert.ErrorIs(t, err, apperrors.ErrChannelNotFound)
}
