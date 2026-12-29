package utils

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterRoute_RegistersMethodAndHandlers(t *testing.T) {
	app := fiber.New()
	called := false
	middleware := func(ctx fiber.Ctx) error {
		ctx.Set("X-Middleware", "ran")
		return ctx.Next()
	}
	handler := func(ctx fiber.Ctx) error {
		called = true
		return ctx.SendStatus(fiber.StatusNoContent)
	}

	RegisterRoute(app, rest.POST, "/test", middleware, handler)

	response, err := app.Test(httptest.NewRequest("POST", "/test", nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusNoContent, response.StatusCode)
	assert.Equal(t, "ran", response.Header.Get("X-Middleware"))
	assert.True(t, called)

	wrongMethod, err := app.Test(httptest.NewRequest("GET", "/test", nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusMethodNotAllowed, wrongMethod.StatusCode)
}

func TestRegisterRoute_PanicsWithoutHandler(t *testing.T) {
	assert.PanicsWithValue(t, "RegisterRoute: no handler for /test", func() {
		RegisterRoute(fiber.New(), rest.POST, "/test")
	})
}
