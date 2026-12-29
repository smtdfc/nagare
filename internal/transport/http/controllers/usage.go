package controllers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/utils"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type UsageController struct {
	usageService *services.UsageService
}

func (c *UsageController) Summary(ctx fiber.Ctx) error {
	data, err := c.usageService.Summary(ctx.Context(), &rest.GetUsageSummaryRequest{
		From:       ctx.Query("from"),
		To:         ctx.Query("to"),
		GroupBy:    ctx.Query("group_by"),
		ProviderID: ctx.Query("provider_id"),
		Model:      ctx.Query("model"),
		SessionID:  ctx.Query("session_id"),
		Kind:       ctx.Query("kind"),
	})
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *UsageController) SessionUsage(ctx fiber.Ctx) error {
	data, err := c.usageService.SessionUsage(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

// @Injectable
func NewUsageController(usageService *services.UsageService) *UsageController {
	return &UsageController{usageService: usageService}
}
