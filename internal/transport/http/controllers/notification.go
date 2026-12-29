package controllers

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/utils"
)

type NotificationController struct {
	notificationService *services.NotificationService
}

func parseQueryInt(value string) int {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func (c *NotificationController) List(ctx fiber.Ctx) error {
	data, err := c.notificationService.List(
		ctx.Context(),
		parseQueryInt(ctx.Query("limit")),
		parseQueryInt(ctx.Query("offset")),
		ctx.Query("unread_only") == "true",
	)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *NotificationController) UnreadCount(ctx fiber.Ctx) error {
	data, err := c.notificationService.UnreadCount(ctx.Context())
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *NotificationController) MarkRead(ctx fiber.Ctx) error {
	if err := c.notificationService.MarkRead(ctx.Context(), ctx.Params("id")); err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, struct{}{}, fiber.StatusOK)
}

func (c *NotificationController) MarkAllRead(ctx fiber.Ctx) error {
	data, err := c.notificationService.MarkAllRead(ctx.Context())
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *NotificationController) Delete(ctx fiber.Ctx) error {
	if err := c.notificationService.Delete(ctx.Context(), ctx.Params("id")); err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, struct{}{}, fiber.StatusOK)
}

// @Injectable
func NewNotificationController(notificationService *services.NotificationService) *NotificationController {
	return &NotificationController{notificationService: notificationService}
}
