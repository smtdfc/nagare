package ws

import (
	stdhttp "net/http"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/nagare-agent/nagare/v2/internal/transport/http"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/middlewares"
	"github.com/olahol/melody"
)

// @Injectable
func ProvideMelodyInstance(server *http.Server, authMiddleware *middlewares.AuthMiddleware) *melody.Melody {
	instance := melody.New()
	server.FiberApp.Use("/ws", func(c fiber.Ctx) error {
		// IsWebSocketUpgrade returns true if the client
		// requested upgrade to the WebSocket protocol.
		if !websocket.IsWebSocketUpgrade(c) {
			return fiber.ErrUpgradeRequired
		}
		return authMiddleware.HandleWebSocket(c)
	})

	server.FiberApp.Get("/ws", adaptor.HTTPHandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		err := instance.HandleRequest(w, r)
		if err != nil {
			stdhttp.Error(w, "WebSocket upgrade failed", stdhttp.StatusBadRequest)
			return
		}
	}))
	return instance
}
