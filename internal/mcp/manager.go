package mcp

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/tool"
	"github.com/nagare-agent/nagare/v2/pkgs/helpers"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

const clientVersion = "0.1.0"

func isNotFound(err error) bool {
	return errors.Is(err, repositories.ErrNotFound)
}

func cloneServer(server *domains.McpServer) *domains.McpServer {
	clone := *server
	clone.Args = append([]string(nil), server.Args...)
	clone.Categories = append([]string(nil), server.Categories...)
	if server.Env != nil {
		clone.Env = make(map[string]string, len(server.Env))
		for k, v := range server.Env {
			clone.Env[k] = v
		}
	}
	if server.Headers != nil {
		clone.Headers = make(map[string]string, len(server.Headers))
		for k, v := range server.Headers {
			clone.Headers[k] = v
		}
	}
	return &clone
}

func transportRelevantChanged(old, next *domains.McpServer) bool {
	return old.Transport != next.Transport ||
		old.Command != next.Command ||
		old.Cwd != next.Cwd ||
		old.URL != next.URL ||
		!helpers.StringSliceEqual(old.Args, next.Args) ||
		!helpers.StringMapEqual(old.Env, next.Env) ||
		!helpers.StringMapEqual(old.Headers, next.Headers)
}

type Manager struct {
	logger           *logger.Logger
	serverRepo       *repositories.McpServerRepository
	toolMgr          *tool.Manager
	mu               sync.RWMutex
	sessions         map[string]*session
	transportFactory func(ctx context.Context, cfg *domains.McpServer) (mcp.Transport, *exec.Cmd, error)
}

func (m *Manager) getServer(ctx context.Context, id string) (*domains.McpServer, error) {
	server, err := m.serverRepo.GetByID(ctx, id)
	if err != nil {
		if isNotFound(err) {
			return nil, apperrors.ErrMcpServerNotFound
		}
		return nil, err
	}
	return server, nil
}

func (m *Manager) Create(ctx context.Context, server *domains.McpServer) (*domains.McpServer, error) {
	NormalizeServerConfig(server)
	if err := ValidateServerConfig(server); err != nil {
		return nil, err
	}

	if existing, err := m.serverRepo.GetByName(ctx, server.Name); err == nil && existing != nil {
		return nil, errors.Join(apperrors.ErrMcpServerInvalid, fmt.Errorf("name %q already exists", server.Name))
	} else if err != nil && !isNotFound(err) {
		return nil, err
	}

	if err := m.serverRepo.Create(ctx, server); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, errors.Join(apperrors.ErrMcpServerInvalid, fmt.Errorf("name %q already exists", server.Name))
		}
		return nil, err
	}

	if server.Enabled {
		if err := m.Connect(ctx, server.ID); err != nil {
			m.logger.Warn("connect mcp server failed", "server", server.Name, "err", err)
		}
	}

	return server, nil
}

func (m *Manager) Get(ctx context.Context, id string) (*domains.McpServer, error) {
	return m.getServer(ctx, id)
}

func (m *Manager) List(ctx context.Context) ([]*domains.McpServer, error) {
	return m.serverRepo.List(ctx)
}

func (m *Manager) Update(ctx context.Context, id string, updated *domains.McpServer) (*domains.McpServer, error) {
	if _, err := m.getServer(ctx, id); err != nil {
		return nil, err
	}

	NormalizeServerConfig(updated)
	if err := ValidateServerConfig(updated); err != nil {
		return nil, err
	}

	if byName, err := m.serverRepo.GetByName(ctx, updated.Name); err == nil && byName != nil && byName.ID != id {
		return nil, errors.Join(apperrors.ErrMcpServerInvalid, fmt.Errorf("name %q already exists", updated.Name))
	} else if err != nil && !isNotFound(err) {
		return nil, err
	}

	if err := m.serverRepo.Update(ctx, updated); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, errors.Join(apperrors.ErrMcpServerInvalid, fmt.Errorf("name %q already exists", updated.Name))
		}
		return nil, err
	}

	entry := m.getEntry(id)
	if entry == nil {
		if updated.Enabled {
			if err := m.Connect(ctx, id); err != nil {
				m.logger.Warn("connect mcp server after update failed", "server", updated.Name, "err", err)
			}
		}
		return updated, nil
	}

	entry.mu.Lock()
	defer entry.mu.Unlock()

	wasConnected := entry.client != nil
	changed := transportRelevantChanged(entry.config, updated)
	categoriesChanged := !helpers.StringSliceEqual(entry.config.Categories, updated.Categories)
	entry.config = cloneServer(updated)

	switch {
	case !updated.Enabled && wasConnected:
		m.disconnectLocked(entry)
	case wasConnected && changed:
		m.disconnectLocked(entry)
		if err := m.connectLocked(ctx, entry); err != nil {
			m.logger.Warn("reconnect mcp server after update failed", "server", updated.Name, "err", err)
		}
	case wasConnected && categoriesChanged:
		if err := m.listAndApplyLocked(ctx, entry); err != nil {
			m.logger.Warn("refresh mcp tools after update failed", "server", updated.Name, "err", err)
		}
	case !wasConnected && updated.Enabled:
		if err := m.connectLocked(ctx, entry); err != nil {
			m.logger.Warn("connect mcp server after update failed", "server", updated.Name, "err", err)
		}
	}

	return updated, nil
}

func (m *Manager) Delete(ctx context.Context, id string) error {
	if _, err := m.getServer(ctx, id); err != nil {
		return err
	}

	if err := m.Disconnect(ctx, id); err != nil {
		return err
	}

	m.mu.Lock()
	delete(m.sessions, id)
	m.mu.Unlock()

	if err := m.serverRepo.Delete(ctx, id); err != nil {
		if isNotFound(err) {
			return apperrors.ErrMcpServerNotFound
		}
		return err
	}

	return nil
}

func (m *Manager) Status(ctx context.Context, id string) (*domains.McpSessionStatus, error) {
	if _, err := m.getServer(ctx, id); err != nil {
		return nil, err
	}

	entry := m.getEntry(id)
	if entry == nil {
		return &domains.McpSessionStatus{State: domains.McpStateDisconnected}, nil
	}

	entry.mu.Lock()
	defer entry.mu.Unlock()

	status := &domains.McpSessionStatus{
		ServerName:      entry.serverName,
		ServerVersion:   entry.serverVersion,
		ProtocolVersion: entry.protocolVersion,
		ToolCount:       len(entry.tools),
		LastError:       entry.lastError,
	}
	switch {
	case entry.client != nil:
		status.State = domains.McpStateConnected
		if !entry.connectedAt.IsZero() {
			connectedAt := entry.connectedAt
			status.ConnectedAt = &connectedAt
		}
	case entry.lastError != "":
		status.State = domains.McpStateError
	default:
		status.State = domains.McpStateDisconnected
	}

	return status, nil
}

func (m *Manager) CallTool(ctx context.Context, serverID, toolName string, args map[string]any) (string, error) {
	entry, _, client, err := m.sessionForCall(serverID)
	if err != nil {
		return "", err
	}
	if args == nil {
		args = map[string]any{}
	}

	callCtx, cancel := context.WithTimeout(ctx, defaultCallTimeout)
	defer cancel()

	entry.callMu.Lock()
	result, err := client.CallTool(callCtx, &mcp.CallToolParams{Name: toolName, Arguments: args})
	entry.callMu.Unlock()
	if err != nil {
		return "", errors.Join(apperrors.ErrMcpCallFailed, err)
	}

	text := callResultText(result)
	if result.IsError {
		if text == "" {
			text = "mcp tool returned an error"
		}
		return "", fmt.Errorf("%s", truncateToolResult(text))
	}

	return truncateToolResult(text), nil
}

// @Injectable
func NewManager(log *logger.Logger, serverRepo *repositories.McpServerRepository, toolMgr *tool.Manager) *Manager {
	return &Manager{
		logger:     log,
		serverRepo: serverRepo,
		toolMgr:    toolMgr,
		sessions:   make(map[string]*session),
	}
}
