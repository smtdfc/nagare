package utils

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

func RegisterRoute(
	app *fiber.App,
	method rest.Method,
	route string,
	handlers ...fiber.Handler,
) {
	if len(handlers) == 0 {
		panic("RegisterRoute: no handler for " + route)
	}

	rest := make([]any, len(handlers)-1)
	for i, h := range handlers[1:] {
		rest[i] = h
	}

	app.Add([]string{string(method)}, route, handlers[0], rest...)
}
