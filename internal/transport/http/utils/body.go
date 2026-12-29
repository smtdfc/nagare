package utils

import (
	"github.com/gofiber/fiber/v3"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
)

func ParseBody[T any](ctx fiber.Ctx) (*T, error) {
	var payload T
	if err := ctx.Bind().Body(&payload); err != nil {
		return nil, apperrors.ErrRequestBodyInvalid
	}

	return &payload, nil
}
