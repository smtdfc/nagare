package entrypoint

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/configuration"
	"github.com/nagare-agent/nagare/v2/internal/conversation"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/queues"
	"github.com/nagare-agent/nagare/v2/internal/tool"
	"github.com/nagare-agent/nagare/v2/internal/transport"
	httptransport "github.com/nagare-agent/nagare/v2/internal/transport/http"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/controllers"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/routes"
	ws "github.com/nagare-agent/nagare/v2/internal/transport/websocket"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestEntrypoint(t *testing.T) *Entrypoint {
	t.Helper()

	dir := t.TempDir()
	initializer := filesystem.NewDataDirInitializer(&configuration.Configuration{
		DataDir: filepath.Join(dir, "data"),
	})
	require.NoError(t, initializer.Init())

	db, err := database.InitDatabase(initializer.Paths)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	log := logger.NewLogger()
	config := &configuration.Configuration{Host: "127.0.0.1", Port: "0"}
	server := httptransport.NewServer(
		httptransport.ProvideFiberApp(config),
		config,
		log,
		routes.NewRouterInitializer(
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
		),
		nil,
	)
	gateway := transport.NewGateway(server, nil)
	conversationQueue := queues.NewConversationMessageQueue()
	pluginQueue := queues.NewPluginMessageQueue()
	worker := conversation.NewWorker(log, nil, nil, nil, nil, nil, nil, conversationQueue, pluginQueue, tool.NewToolManager(), nil, nil, nil, nil, nil, nil, nil)
	websocketWorker := ws.NewWebsocketWorker(conversationQueue, nil, log)
	entry := Run(initializer, websocketWorker, db, log, gateway, worker, nil, nil, nil, nil, nil, nil)
	require.NotNil(t, entry)
	return entry
}

func TestRun(t *testing.T) {
	entry := newTestEntrypoint(t)

	assert.NotNil(t, entry.dataDirInitializer)
	assert.NotNil(t, entry.db)
	assert.NotNil(t, entry.Logger)
	assert.NotNil(t, entry.gateway)
	assert.NotNil(t, entry.conversationWorker)
	assert.NotNil(t, entry.websocketWorker)
}

func TestShutdown_ClosesDatabase(t *testing.T) {
	entry := newTestEntrypoint(t)

	require.NoError(t, entry.Shutdown())
	assert.Error(t, entry.db.Ping(), "database should be closed after shutdown")
}

func TestStart_ReturnsErrorWhenDataDirInitFails(t *testing.T) {
	entry := newTestEntrypoint(t)

	base := t.TempDir()
	blocker := filepath.Join(base, "blocker")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o644))
	entry.dataDirInitializer = filesystem.NewDataDirInitializer(&configuration.Configuration{
		DataDir: filepath.Join(blocker, "nagare"),
	})

	// Start must return before waiting for a signal when initialization fails.
	assert.Error(t, entry.Start())
}
