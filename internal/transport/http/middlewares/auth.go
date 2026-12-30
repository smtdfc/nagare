package middlewares

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/internal/auth"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/utils"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type AuthMiddleware struct {
	authMgr *auth.AuthenticationManager
}

func (m *AuthMiddleware) Handle(ctx fiber.Ctx) error {
	if m == nil {
		return ctx.Next()
	}
	if ctx.Method() == fiber.MethodOptions || ctx.Path() == "/health" || ctx.Path() == rest.VerifyAuthEndpoint {
		return ctx.Next()
	}

	token := bearerToken(ctx.Get(fiber.HeaderAuthorization))
	if !m.verifyToken(token) {
		return utils.ResponseError(ctx, apperrors.ErrUnauthorized.Message, apperrors.ErrUnauthorized.Code)
	}

	return ctx.Next()
}

func (m *AuthMiddleware) HandleWebSocket(ctx fiber.Ctx) error {
	token := bearerToken(ctx.Get(fiber.HeaderAuthorization))
	if token == "" {
		token = strings.TrimSpace(ctx.Query("token"))
	}
	if !m.verifyToken(token) {
		return utils.ResponseError(ctx, apperrors.ErrUnauthorized.Message, apperrors.ErrUnauthorized.Code)
	}

	return ctx.Next()
}

func (m *AuthMiddleware) verifyToken(token string) bool {
	return m != nil && m.authMgr != nil && token != "" && m.authMgr.Verify(token) == nil
}

func bearerToken(header string) string {
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

// @Injectable
func NewAuthMiddleware(authMgr *auth.AuthenticationManager) *AuthMiddleware {
	return &AuthMiddleware{authMgr: authMgr}
}
