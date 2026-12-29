package transport

import (
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/configuration"
	httptransport "github.com/nagare-agent/nagare/v2/internal/transport/http"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/controllers"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/routes"
	ws "github.com/nagare-agent/nagare/v2/internal/transport/websocket"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewGateway(t *testing.T) {
	log := logger.NewLogger()
	config := &configuration.Configuration{Host: "127.0.0.1", Port: "0"}
	server := httptransport.NewServer(
		httptransport.ProvideFiberApp(config),
		config,
		log,
		testRouteInitializer(),
		nil,
	)
	coordinator := &ws.Coordinator{}

	gateway := NewGateway(server, coordinator)

	require.NotNil(t, gateway)
	assert.Same(t, server, gateway.httpServer)
	assert.Same(t, coordinator, gateway.wsCoordinator)
}

func TestNewGateway_NilDependencies(t *testing.T) {
	gateway := NewGateway(nil, nil)

	require.NotNil(t, gateway)
	assert.Nil(t, gateway.httpServer)
	assert.Nil(t, gateway.wsCoordinator)
}

func testRouteInitializer() *routes.RouteInitializer {
	return routes.NewRouterInitializer(
		controllers.NewModelProviderController(nil),
		controllers.NewSessionController(nil),
		controllers.NewSettingController(nil),
		controllers.NewAuthController(nil),
		controllers.NewPluginController(nil, logger.NewLogger()),
		controllers.NewCronJobController(nil),
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)
}
