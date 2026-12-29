package controllers

import (
	"github.com/gofiber/fiber/v3"

	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/utils"
)

type StatusController struct {
	statusService *services.StatusService
}

func (c *StatusController) Get(ctx fiber.Ctx) error {
	data, err := c.statusService.Status(ctx.Context())
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

// @Injectable
func NewStatusController(statusService *services.StatusService) *StatusController {
	return &StatusController{statusService: statusService}
}
