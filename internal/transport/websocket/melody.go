package ws

import (
	stdhttp "net/http"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/olahol/melody"
	"github.com/nagare-agent/nagare/v2/internal/transport/http"
)

// @Injectable
func ProvideMelodyInstance(server *http.Server) *melody.Melody {
	instance := melody.New()
	server.FiberApp.Use("/ws", func(c fiber.Ctx) error {
		// IsWebSocketUpgrade returns true if the client
		// requested upgrade to the WebSocket protocol.
		if websocket.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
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
