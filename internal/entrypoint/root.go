package entrypoint

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/nagare-agent/nagare/v2/internal/conversation"
	"github.com/nagare-agent/nagare/v2/internal/cronjob"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/mcp"
	pluginHost "github.com/nagare-agent/nagare/v2/internal/plugin/host"
	pluginManager "github.com/nagare-agent/nagare/v2/internal/plugin/manager"
	"github.com/nagare-agent/nagare/v2/internal/transport"
	ipcTransport "github.com/nagare-agent/nagare/v2/internal/transport/ipc"
	ws "github.com/nagare-agent/nagare/v2/internal/transport/websocket"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/uptrace/bun"
)

type Entrypoint struct {
	gateway            *transport.Gateway
	dataDirInitializer *filesystem.DataDirInitializer
	conversationWorker *conversation.Worker
	cronJobWorker      *cronjob.Worker
	websocketWorker    *ws.WebsocketWorker
	ipcHost            *ipcTransport.IPCHost
	pluginHost         *pluginHost.PluginHost
	pluginMgr          *pluginManager.PluginManager
	mcpMgr             *mcp.Manager
	db                 *bun.DB
	invocationRegistry *conversation.InvocationRegistry

	Logger *logger.Logger
}

func (e *Entrypoint) Start() error {
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)

	e.Logger.Info("Initializing database")
	err := e.dataDirInitializer.Init()
	if err != nil {
		return err
	}

	if e.invocationRegistry != nil {
		interrupted, err := e.invocationRegistry.MarkInterrupted(context.Background())
		if err != nil {
			e.Logger.Warn("mark interrupted invocations failed", "err", err)
		} else if interrupted > 0 {
			e.Logger.Info("marked interrupted invocations", "count", interrupted)
		}
	}

	e.Logger.Info("Starting conversation worker")
	e.conversationWorker.Do()

	e.Logger.Info("Starting cronjob worker")
	if e.cronJobWorker != nil {
		e.cronJobWorker.Start()
	}

	e.Logger.Info("Starting websocket worker")
	e.websocketWorker.Do()

	e.Logger.Info("Starting ipc gateway")
	e.ipcHost.AddHandler(e.pluginHost)
	e.pluginMgr.SetSocketPath(e.ipcHost.SocketPath())
	if err := e.ipcHost.Start(); err != nil {
		return err
	}

	e.Logger.Info("Starting plugin host")
	e.pluginHost.Start()

	e.Logger.Info("Starting plugins")
	if err := e.pluginMgr.StartAll(context.Background()); err != nil {
		e.Logger.Warn("start plugins failed", "err", err)
	}

	e.Logger.Info("Starting MCP servers")
	if e.mcpMgr != nil {
		if err := e.mcpMgr.Start(context.Background()); err != nil {
			e.Logger.Warn("start mcp servers failed", "err", err)
		}
	}

	e.Logger.Info("Starting gateway")
	e.gateway.Start()

	<-signalChan
	e.Logger.Info("Received termination signal, shutting down...")
	return e.Shutdown()
}

func (e *Entrypoint) Shutdown() error {
	e.Logger.Info("Stopping MCP servers")
	if e.mcpMgr != nil {
		e.mcpMgr.Close()
	}
	e.Logger.Info("Stopping cronjob worker")
	if e.cronJobWorker != nil {
		e.cronJobWorker.Stop()
	}
	e.Logger.Info("Stopping plugins")
	if e.pluginMgr != nil {
		if err := e.pluginMgr.StopAll(context.Background()); err != nil {
			e.Logger.Warn("stop plugins failed during shutdown", "err", err)
		}
	}
	if e.pluginHost != nil {
		e.pluginHost.Close()
	}
	if e.ipcHost != nil {
		if err := e.ipcHost.Stop(); err != nil {
			e.Logger.Warn("stop ipc gateway failed during shutdown", "err", err)
		}
	}

	e.Logger.Info("Disconnecting from the database")
	err := e.db.Close()
	if err != nil {
		return err
	}

	return nil
}

// @Injectable
// @Root
func Run(dataDirInitializer *filesystem.DataDirInitializer, websocketWorker *ws.WebsocketWorker, db *bun.DB, logger *logger.Logger, gateway *transport.Gateway, conversationWorker *conversation.Worker, cronJobWorker *cronjob.Worker, ipcHost *ipcTransport.IPCHost, pluginHost *pluginHost.PluginHost, pluginMgr *pluginManager.PluginManager, mcpMgr *mcp.Manager, invocationRegistry *conversation.InvocationRegistry) *Entrypoint {
	return &Entrypoint{
		dataDirInitializer: dataDirInitializer,
		db:                 db,
		Logger:             logger,
		gateway:            gateway,
		conversationWorker: conversationWorker,
		cronJobWorker:      cronJobWorker,
		websocketWorker:    websocketWorker,
		ipcHost:            ipcHost,
		pluginHost:         pluginHost,
		pluginMgr:          pluginMgr,
		mcpMgr:             mcpMgr,
		invocationRegistry: invocationRegistry,
	}
}
