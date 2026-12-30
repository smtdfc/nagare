package ipc

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/configuration"
	ipcContract "github.com/nagare-agent/nagare/v2/internal/transport/ipc/contract"
	"github.com/nagare-agent/nagare/v2/pkgs/ipc"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/paths"
)

// Event is the transport envelope shared by every IPC endpoint.
type Event = ipcContract.Event

// IPCHost is the IPC gateway. It owns the socket, accepts connections and
// dispatches inbound events to the registered handlers.
type IPCHost struct {
	config *configuration.Configuration
	logger *slog.Logger

	listener net.Listener
	stopChan chan struct{}
	stopOnce sync.Once

	mu          sync.RWMutex
	handlers    []ipcContract.Handler
	connections map[string]*Connection
}

func (h *IPCHost) socketPath() string {
	if h.config != nil && strings.TrimSpace(h.config.IPCSocket) != "" {
		return h.config.IPCSocket
	}
	if strings.TrimSpace(paths.PluginSocketPath) != "" {
		return paths.PluginSocketPath
	}

	return ipc.GetDefaultSocketPath()
}

// SocketPath returns the resolved socket path the gateway will listen on, so
// spawned plugins can be handed the exact same endpoint through the environment.
func (h *IPCHost) SocketPath() string {
	return h.socketPath()
}

// AddHandler registers an event consumer. Handlers are consulted in order until
// one reports it owns the event.
func (h *IPCHost) AddHandler(handler ipcContract.Handler) {
	if handler == nil {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	h.handlers = append(h.handlers, handler)
}

func (h *IPCHost) Start() error {
	path := h.socketPath()

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		h.logger.Error("create ipc socket directory failed", "err", err, "path", filepath.Dir(path))
		return err
	}

	listener, err := ipc.Listen(path)
	if err != nil {
		h.logger.Error("listen on ipc socket failed", "err", err, "path", path)
		return err
	}

	h.listener = listener
	h.stopChan = make(chan struct{})

	go h.acceptLoop()

	h.logger.Info("ipc gateway started", "path", path)
	return nil
}

func (h *IPCHost) Stop() error {
	if h.stopChan != nil {
		h.stopOnce.Do(func() {
			close(h.stopChan)
		})
	}

	if h.listener != nil {
		if err := h.listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			h.logger.Warn("close ipc listener failed", "err", err)
		}
	}

	h.mu.Lock()
	connections := make([]*Connection, 0, len(h.connections))
	for _, connection := range h.connections {
		connections = append(connections, connection)
	}
	h.mu.Unlock()

	for _, connection := range connections {
		if err := connection.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			h.logger.Warn("close ipc connection failed", "err", err, "connection_id", connection.ID())
		}
	}

	return nil
}

func (h *IPCHost) acceptLoop() {
	for {
		conn, err := h.listener.Accept()
		if err != nil {
			select {
			case <-h.stopChan:
				return
			default:
				h.logger.Error("ipc accept failed", "err", err)
				return
			}
		}

		go h.handleConnection(conn)
	}
}

func (h *IPCHost) handleConnection(conn net.Conn) {
	connection := NewConnection(conn)

	h.mu.Lock()
	h.connections[connection.ID()] = connection
	h.mu.Unlock()

	defer func() {
		if err := connection.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			h.logger.Debug("close ipc connection failed", "err", err, "connection_id", connection.ID())
		}

		h.mu.Lock()
		delete(h.connections, connection.ID())
		handlers := append([]ipcContract.Handler{}, h.handlers...)
		h.mu.Unlock()

		for _, handler := range handlers {
			handler.HandleDisconnect(connection)
		}
	}()

	for {
		raw, err := ipc.ReadMessage(conn)
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) || errors.Is(err, ErrConnectionClosed) {
				h.logger.Debug("ipc connection closed", "connection_id", connection.ID())
			} else {
				h.logger.Warn("read ipc message failed", "err", err, "connection_id", connection.ID())
			}
			return
		}

		var event Event
		if err := json.Unmarshal(raw, &event); err != nil {
			h.logger.Warn("decode ipc event failed", "err", err, "connection_id", connection.ID())
			continue
		}

		if !h.dispatch(connection, event) {
			h.logger.Warn("no ipc handler for event", "event", event.Name, "connection_id", connection.ID())
		}
	}
}

func (h *IPCHost) dispatch(connection *Connection, event Event) bool {
	h.mu.RLock()
	handlers := append([]ipcContract.Handler{}, h.handlers...)
	h.mu.RUnlock()

	for _, handler := range handlers {
		if handler.HandleEvent(connection, event) {
			return true
		}
	}

	return false
}

// @Injectable
func NewIPCHost(config *configuration.Configuration, logger *logger.Logger) *IPCHost {
	return &IPCHost{
		config:      config,
		logger:      logger.With("module", "ipc-gateway"),
		connections: map[string]*Connection{},
	}
}

func newConnectionID() string {
	return uuid.NewString()
}
