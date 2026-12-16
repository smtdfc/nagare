package transport

import (
	"github.com/smtdfc/nagare/core/transport/http"
	ws "github.com/smtdfc/nagare/core/transport/websocket"
)

type Gateway struct {
	httpServer    *http.Server
	wsCoordinator *ws.Coordinator
}

func (g *Gateway) Start() {
	g.wsCoordinator.Start()
	go g.httpServer.Listen()
}

// @Injectable
func NewGateway(httpServer *http.Server, wsCoordinator *ws.Coordinator) *Gateway {
	return &Gateway{
		httpServer:    httpServer,
		wsCoordinator: wsCoordinator,
	}
}
