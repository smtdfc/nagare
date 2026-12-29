package middlewares

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/core/auth"
	apperrors "github.com/nagare-agent/nagare/core/errors"
	"github.com/nagare-agent/nagare/core/transport/http/utils"
	"github.com/nagare-agent/nagare/pkgs/dtos/rest"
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
	if token == "" || m.authMgr == nil || m.authMgr.Verify(token) != nil {
		return utils.ResponseError(ctx, apperrors.ErrUnauthorized.Message, apperrors.ErrUnauthorized.Code)
	}

	return ctx.Next()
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
