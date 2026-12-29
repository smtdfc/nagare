package controllers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/utils"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type AuthController struct {
	authService *services.AuthService
}

func (m *AuthController) Verify(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.VerifyAuthRequest](ctx)
	if err != nil {
		return err
	}

	response, err := m.authService.Verify(ctx.Context(), request)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

// @Injectable
func NewAuthController(authService *services.AuthService) *AuthController {
	return &AuthController{authService: authService}
}
