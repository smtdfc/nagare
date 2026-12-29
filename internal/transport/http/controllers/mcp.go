package controllers

import (
	"github.com/gofiber/fiber/v3"

	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/utils"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type McpController struct {
	mcpService *services.McpService
}

func (c *McpController) List(ctx fiber.Ctx) error {
	data, err := c.mcpService.List(ctx.Context())
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *McpController) Create(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.McpServerCreate](ctx)
	if err != nil {
		return err
	}

	data, err := c.mcpService.Create(ctx.Context(), request)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusCreated)
}

func (c *McpController) Get(ctx fiber.Ctx) error {
	data, err := c.mcpService.Get(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *McpController) Update(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.McpServerUpdate](ctx)
	if err != nil {
		return err
	}

	data, err := c.mcpService.Update(ctx.Context(), ctx.Params("id"), request)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *McpController) Delete(ctx fiber.Ctx) error {
	if err := c.mcpService.Delete(ctx.Context(), ctx.Params("id")); err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, struct{}{}, fiber.StatusOK)
}

func (c *McpController) Connect(ctx fiber.Ctx) error {
	data, err := c.mcpService.Connect(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *McpController) Disconnect(ctx fiber.Ctx) error {
	data, err := c.mcpService.Disconnect(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *McpController) Status(ctx fiber.Ctx) error {
	data, err := c.mcpService.Status(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *McpController) ListTools(ctx fiber.Ctx) error {
	data, err := c.mcpService.ListTools(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *McpController) RefreshTools(ctx fiber.Ctx) error {
	data, err := c.mcpService.RefreshTools(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

// @Injectable
func NewMcpController(mcpService *services.McpService) *McpController {
	return &McpController{mcpService: mcpService}
}
