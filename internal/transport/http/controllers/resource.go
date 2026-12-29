package controllers

import (
	"github.com/gofiber/fiber/v3"

	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/utils"
)

type ResourceController struct {
	resourceService *services.ResourceService
}

func (c *ResourceController) Upload(ctx fiber.Ctx) error {
	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		return apperrors.ErrResourceInvalid
	}

	file, err := fileHeader.Open()
	if err != nil {
		return apperrors.ErrSaveResourceFailed
	}
	defer func() { _ = file.Close() }()

	data, err := c.resourceService.Upload(ctx.Context(), file, fileHeader.Filename)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusCreated)
}

func (c *ResourceController) Get(ctx fiber.Ctx) error {
	data, err := c.resourceService.Get(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *ResourceController) Content(ctx fiber.Ctx) error {
	entity, data, err := c.resourceService.Content(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return err
	}

	ctx.Set(fiber.HeaderContentType, entity.MimeType)
	ctx.Set(fiber.HeaderContentDisposition, "inline")
	ctx.Set("X-Content-Type-Options", "nosniff")
	return ctx.Status(fiber.StatusOK).Send(data)
}

func (c *ResourceController) Delete(ctx fiber.Ctx) error {
	if err := c.resourceService.Delete(ctx.Context(), ctx.Params("id")); err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, struct{}{}, fiber.StatusOK)
}

// @Injectable
func NewResourceController(resourceService *services.ResourceService) *ResourceController {
	return &ResourceController{
		resourceService: resourceService,
	}
}
