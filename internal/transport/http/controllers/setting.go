package controllers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/utils"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type SettingController struct {
	settingService *services.SettingService
}

func (m *SettingController) GetGeneral(ctx fiber.Ctx) error {
	response, err := m.settingService.GetConversationSettings(ctx.Context())
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

func (m *SettingController) UpdateGeneral(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.UpdateConversationSettingsRequest](ctx)
	if err != nil {
		return err
	}

	response, err := m.settingService.UpdateConversationSettings(ctx.Context(), request)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

// @Injectable
func NewSettingController(settingService *services.SettingService) *SettingController {
	return &SettingController{settingService: settingService}
}
