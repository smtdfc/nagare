package utils

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

func ResponseError(ctx fiber.Ctx, message string, code int) error {
	return ctx.Status(code).JSON(&rest.ApiResponse[any]{
		IsSuccess: false,
		Data:      nil,
		Error: &rest.ApiResponseError{
			Message: message,
		},
	})
}

func ResponseSuccess[T any](ctx fiber.Ctx, data T, code int) error {
	return ctx.Status(code).JSON(&rest.ApiResponse[any]{
		IsSuccess: true,
		Data:      data,
		Error:     nil,
	})
}
