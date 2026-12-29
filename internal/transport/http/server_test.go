package http

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/internal/configuration"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/controllers"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/routes"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewServer(t *testing.T) {
	config := &configuration.Configuration{Host: "127.0.0.1", Port: "0"}
	log := logger.NewLogger()

	app := ProvideFiberApp(config)
	server := NewServer(app, config, log, newTestRouteInitializer(), nil)

	require.NotNil(t, server)
	assert.Same(t, app, server.FiberApp)
	assert.Same(t, config, server.config)
	assert.Same(t, log, server.logger)
}

func TestNewServer_AllowsNilConfigAndLogger(t *testing.T) {
	app := fiber.New()
	server := NewServer(app, nil, nil, newTestRouteInitializer(), nil)

	require.NotNil(t, server)
	assert.Same(t, app, server.FiberApp)
	assert.Nil(t, server.config)
	assert.Nil(t, server.logger)
}

func TestNewServer_AllowsNilRouteInitializer(t *testing.T) {
	app := fiber.New()
	server := NewServer(app, nil, nil, nil, nil)

	require.NotNil(t, server)
	assert.Same(t, app, server.FiberApp)
}

func newTestRouteInitializer() *routes.RouteInitializer {
	return routes.NewRouterInitializer(
		controllers.NewModelProviderController(nil),
		controllers.NewSessionController(nil),
		controllers.NewSettingController(nil),
		controllers.NewAuthController(nil),
		controllers.NewPluginController(nil, logger.NewLogger()),
		controllers.NewCronJobController(nil),
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)
}

func TestProvideFiberApp_UsesConfiguredAllowedOrigins(t *testing.T) {
	config := &configuration.Configuration{
		AllowOrigins: []string{"https://client.example"},
	}
	app := ProvideFiberApp(config)
	app.Get("/", func(ctx fiber.Ctx) error { return ctx.SendStatus(fiber.StatusNoContent) })
	request := httptest.NewRequest("GET", "/", nil)
	request.Header.Set("Origin", "https://client.example")

	response, err := app.Test(request)

	require.NoError(t, err)
	assert.Equal(t, "https://client.example", response.Header.Get("Access-Control-Allow-Origin"))
	assert.Positive(t, app.Config().ReadTimeout)
	assert.Positive(t, app.Config().IdleTimeout)
}

func TestInvalidModelProviderBody_ReturnsBadRequest(t *testing.T) {
	controller := controllers.NewModelProviderController(services.NewModelProviderService(
		mappers.NewModelProviderMapper(),
		modelprovider.NewModelProviderManager(nil, nil),
	))
	app := ProvideFiberApp(&configuration.Configuration{AllowOrigins: []string{"*"}})
	app.Post(rest.AddModelProviderEndpoint, controller.Add)
	request := httptest.NewRequest("POST", rest.AddModelProviderEndpoint, strings.NewReader(`{"model_provider":`))
	request.Header.Set("Content-Type", "application/json")

	response, err := app.Test(request)

	require.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, response.StatusCode)
}

func TestHandleError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantMessage string
	}{
		{name: "app error", err: apperrors.ErrRequestBodyInvalid, wantStatus: fiber.StatusBadRequest, wantMessage: "Invalid request body"},
		{name: "fiber error", err: fiber.ErrUnauthorized, wantStatus: fiber.StatusUnauthorized, wantMessage: "Unauthorized"},
		{name: "deadline exceeded", err: context.DeadlineExceeded, wantStatus: fiber.StatusGatewayTimeout, wantMessage: "request timeout"},
		{name: "unknown error", err: errors.New("boom"), wantStatus: fiber.StatusInternalServerError, wantMessage: "Internal error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New(fiber.Config{ErrorHandler: handleError})
			app.Get("/", func(_ fiber.Ctx) error { return tt.err })

			response, err := app.Test(httptest.NewRequest("GET", "/", nil))
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, response.StatusCode)

			body, err := io.ReadAll(response.Body)
			require.NoError(t, err)
			assert.Contains(t, string(body), tt.wantMessage)
		})
	}
}
