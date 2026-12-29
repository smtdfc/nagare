package middlewares

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBearerToken(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   string
	}{
		{"missing", "", ""},
		{"no space", "Bearer", ""},
		{"wrong scheme", "Basic abc", ""},
		{"case insensitive scheme", "bearer token123", "token123"},
		{"with whitespace", "Bearer   token123  ", "token123"},
		{"empty token", "Bearer ", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, bearerToken(tc.header))
		})
	}
}

func TestAuthMiddleware_AllowsUnprotectedPaths(t *testing.T) {
	app := fiber.New()
	// No auth manager -> all protected requests are rejected; unprotected
	// paths still pass through.
	m := NewAuthMiddleware(nil)

	app.Get("/health", m.Handle, func(c fiber.Ctx) error { return c.SendString("ok") })
	app.Get(rest.VerifyAuthEndpoint, m.Handle, func(c fiber.Ctx) error { return c.SendString("ok") })

	for _, path := range []string{"/health", rest.VerifyAuthEndpoint} {
		resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, path, nil))
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	}
}

func TestAuthMiddleware_AllowsPreflight(t *testing.T) {
	app := fiber.New()
	m := NewAuthMiddleware(nil)

	app.Options("/anything", m.Handle, func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })

	resp, err := app.Test(httptest.NewRequest(fiber.MethodOptions, "/anything", nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusNoContent, resp.StatusCode)
}

func TestAuthMiddleware_RejectsMissingToken(t *testing.T) {
	app := fiber.New()
	m := NewAuthMiddleware(nil)

	app.Get("/protected", m.Handle, func(c fiber.Ctx) error { return c.SendString("secret") })

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/protected", nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestAuthMiddleware_RejectsInvalidToken(t *testing.T) {
	app := fiber.New()
	m := NewAuthMiddleware(nil)

	app.Get("/protected", m.Handle, func(c fiber.Ctx) error { return c.SendString("secret") })

	req := httptest.NewRequest(fiber.MethodGet, "/protected", nil)
	req.Header.Set(fiber.HeaderAuthorization, "Bearer garbage")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestAuthMiddleware_NilMiddlewarePassesThrough(t *testing.T) {
	app := fiber.New()
	var m *AuthMiddleware

	app.Get("/protected", m.Handle, func(c fiber.Ctx) error { return c.SendString("ok") })

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/protected", nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}
