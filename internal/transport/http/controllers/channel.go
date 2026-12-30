package controllers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/utils"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type ChannelController struct {
	channelService *services.ChannelService
}

func (c *ChannelController) List(ctx fiber.Ctx) error {
	data, err := c.channelService.List(ctx.Context())
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *ChannelController) Update(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.UpdateChannelRequest](ctx)
	if err != nil {
		return err
	}
	request.ID = ctx.Params("id")

	data, err := c.channelService.Update(ctx.Context(), request)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *ChannelController) Delete(ctx fiber.Ctx) error {
	data, err := c.channelService.Delete(ctx.Context(), &rest.DeleteChannelRequest{
		ID: ctx.Params("id"),
	})
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

// @Injectable
func NewChannelController(channelService *services.ChannelService) *ChannelController {
	return &ChannelController{channelService: channelService}
}
