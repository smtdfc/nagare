package controllers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/utils"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type CronJobController struct {
	cronJobService *services.CronJobService
}

func (c *CronJobController) List(ctx fiber.Ctx) error {
	data, err := c.cronJobService.List(ctx.Context(), ctx.Query("sessionId"))
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *CronJobController) UpdateStatus(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.UpdateCronJobStatusRequest](ctx)
	if err != nil {
		return err
	}
	request.ID = ctx.Params("id")

	data, err := c.cronJobService.UpdateStatus(ctx.Context(), request)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *CronJobController) Delete(ctx fiber.Ctx) error {
	if err := c.cronJobService.Delete(ctx.Context(), ctx.Params("id")); err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, struct{}{}, fiber.StatusOK)
}

// @Injectable
func NewCronJobController(cronJobService *services.CronJobService) *CronJobController {
	return &CronJobController{cronJobService: cronJobService}
}
