package transport

import (
	"github.com/nagare-agent/nagare/v2/internal/transport/http"
	ws "github.com/nagare-agent/nagare/v2/internal/transport/websocket"
)

type Gateway struct {
	httpServer    *http.Server
	wsCoordinator *ws.Coordinator
}

func (g *Gateway) Start() {
	if g.wsCoordinator != nil {
		g.wsCoordinator.Start()
	}
	if g.httpServer != nil {
		go g.httpServer.Listen()
	}
}

// @Injectable
func NewGateway(httpServer *http.Server, wsCoordinator *ws.Coordinator) *Gateway {
	return &Gateway{
		httpServer:    httpServer,
		wsCoordinator: wsCoordinator,
	}
}
