package mcp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/tool"
	toolmcp "github.com/nagare-agent/nagare/v2/internal/tool/mcp"
	"github.com/nagare-agent/nagare/v2/pkgs/helpers"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/network"
	"github.com/nagare-agent/nagare/v2/pkgs/paths"
)

const clientVersion = "0.1.0"

func ownerKey(serverID string) string {
	return "mcp:" + serverID
}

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

func (m *Manager) buildTransport(ctx context.Context, cfg *domains.McpServer) (mcp.Transport, *exec.Cmd, error) {
	if m.transportFactory != nil {
		return m.transportFactory(ctx, cfg)
	}

	switch cfg.Transport {
	case domains.McpTransportStdio:
		cmd := exec.Command(cfg.Command, cfg.Args...)
		cmd.Env = helpers.SanitizedEnv(cfg.Env)
		cmd.Dir = cfg.Cwd
		if cmd.Dir == "" {
			cmd.Dir = paths.DataDir
		} else if !filepath.IsAbs(cmd.Dir) {
			cmd.Dir = filepath.Join(paths.DataDir, cmd.Dir)
		}
		cmd.Stderr = &helpers.BoundedBuffer{Limit: 64 * 1024}
		return &mcp.CommandTransport{Command: cmd}, cmd, nil
	case domains.McpTransportHTTP:
		transport := &mcp.StreamableClientTransport{
			Endpoint:   cfg.URL,
			HTTPClient: &http.Client{Transport: network.HeaderRoundTripper{Headers: cfg.Headers}},
		}
		return transport, nil, nil
	default:
		return nil, nil, errors.Join(apperrors.ErrMcpServerInvalid, fmt.Errorf("unsupported transport %q", cfg.Transport))
	}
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

func (m *Manager) ensureEntry(server *domains.McpServer) *session {
	m.mu.Lock()
	defer m.mu.Unlock()

	if entry, ok := m.sessions[server.ID]; ok {
		entry.mu.Lock()
		entry.config = cloneServer(server)
		entry.mu.Unlock()
		return entry
	}

	entry := &session{
		serverID: server.ID,
		config:   cloneServer(server),
	}
	m.sessions[server.ID] = entry
	return entry
}

func (m *Manager) getEntry(id string) *session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.sessions[id]
}

func listAllTools(ctx context.Context, client *mcp.ClientSession) ([]*mcp.Tool, error) {
	tools := make([]*mcp.Tool, 0)
	cursor := ""
	for {
		result, err := client.ListTools(ctx, &mcp.ListToolsParams{Cursor: cursor})
		if err != nil {
			return nil, err
		}
		tools = append(tools, result.Tools...)
		if result.NextCursor == "" {
			return tools, nil
		}
		cursor = result.NextCursor
	}
}

func (m *Manager) listAndApplyLocked(ctx context.Context, entry *session) error {
	discovered, err := listAllTools(ctx, entry.client)
	if err != nil {
		entry.lastError = err.Error()
		return err
	}

	var registry *tool.Registry
	if m.toolMgr != nil {
		registry = m.toolMgr.GetRegistry()
	}

	owner := ownerKey(entry.serverID)
	if registry != nil {
		registry.UnregisterOwnedTools(owner)
	}

	domainTools := make([]*domains.McpTool, 0, len(discovered))
	for _, discoveredTool := range discovered {
		exposed := ExposedToolName(entry.config.Name, discoveredTool.Name)
		if registry != nil {
			if existing := registry.FindByName(exposed); existing != nil {
				if proxy, ok := existing.(*toolmcp.Tool); !ok || proxy.ServerID() != entry.serverID {
					exposed = exposed + "_" + helpers.ShortHash(entry.serverID)
				}
			}
		}

		proxy := toolmcp.NewTool(m, entry.serverID, entry.config.Name, discoveredTool.Name, exposed, discoveredTool.Title, discoveredTool.Description, discoveredTool.InputSchema, entry.config.Categories)
		if registry != nil {
			if err := registry.RegisterOwnedTool(proxy, owner, true); err != nil {
				m.logger.Warn("register mcp tool failed", "server_id", entry.serverID, "tool", discoveredTool.Name, "err", err)
				continue
			}
		}

		_, rawSchema := toolmcp.NormalizeToolSchema(discoveredTool.InputSchema)
		domainTools = append(domainTools, &domains.McpTool{
			Name:        discoveredTool.Name,
			ExposedName: exposed,
			Title:       discoveredTool.Title,
			Description: discoveredTool.Description,
			Categories:  append([]string(nil), entry.config.Categories...),
			InputSchema: rawSchema,
		})
	}

	entry.discovered = discovered
	entry.tools = domainTools
	entry.lastError = ""
	return nil
}

func (m *Manager) disconnectLocked(entry *session) {
	if entry.client != nil {
		if err := entry.client.Close(); err != nil && m.logger != nil {
			m.logger.Warn("close mcp client failed", "server_id", entry.serverID, "err", err)
		}
		entry.client = nil
	}
	helpers.KillCmd(entry.cmd)
	entry.cmd = nil

	if m.toolMgr != nil {
		m.toolMgr.GetRegistry().UnregisterOwnedTools(ownerKey(entry.serverID))
	}

	entry.discovered = nil
	entry.tools = nil
	entry.connectedAt = time.Time{}
	entry.lastError = ""
}

func (m *Manager) connectLocked(ctx context.Context, entry *session) error {
	transport, cmd, err := m.buildTransport(ctx, entry.config)
	if err != nil {
		entry.lastError = err.Error()
		return err
	}

	client := mcp.NewClient(&mcp.Implementation{Name: "nagare", Version: clientVersion}, nil)
	sess, err := client.Connect(ctx, transport, nil)
	if err != nil {
		helpers.KillCmd(cmd)
		entry.lastError = err.Error()
		return errors.Join(apperrors.ErrMcpConnectFailed, err)
	}

	entry.client = sess
	entry.cmd = cmd
	entry.connectedAt = time.Now()
	entry.lastError = ""
	if init := sess.InitializeResult(); init != nil {
		entry.protocolVersion = init.ProtocolVersion
		if init.ServerInfo != nil {
			entry.serverName = init.ServerInfo.Name
			entry.serverVersion = init.ServerInfo.Version
		}
	}

	if err := m.listAndApplyLocked(ctx, entry); err != nil {
		if closeErr := sess.Close(); closeErr != nil && m.logger != nil {
			m.logger.Warn("close mcp client after tool listing failed", "server_id", entry.serverID, "err", closeErr)
		}
		helpers.KillCmd(cmd)
		entry.client = nil
		entry.cmd = nil
		entry.connectedAt = time.Time{}
		return errors.Join(apperrors.ErrMcpListToolsFailed, err)
	}

	return nil
}

func (m *Manager) Start(ctx context.Context) error {
	servers, err := m.serverRepo.List(ctx)
	if err != nil {
		return err
	}

	for _, server := range servers {
		if !server.Enabled {
			continue
		}
		if err := m.Connect(ctx, server.ID); err != nil {
			m.logger.Warn("connect mcp server failed", "server", server.Name, "err", err)
		}
	}

	return nil
}

func (m *Manager) Close() {
	m.mu.RLock()
	entries := make([]*session, 0, len(m.sessions))
	for _, entry := range m.sessions {
		entries = append(entries, entry)
	}
	m.mu.RUnlock()

	for _, entry := range entries {
		entry.mu.Lock()
		m.disconnectLocked(entry)
		entry.mu.Unlock()
	}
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

func (m *Manager) Connect(ctx context.Context, id string) error {
	server, err := m.getServer(ctx, id)
	if err != nil {
		return err
	}

	entry := m.ensureEntry(server)

	entry.mu.Lock()
	defer entry.mu.Unlock()

	if entry.client != nil {
		if err := m.listAndApplyLocked(ctx, entry); err != nil {
			return errors.Join(apperrors.ErrMcpListToolsFailed, err)
		}
		return nil
	}

	return m.connectLocked(ctx, entry)
}

func (m *Manager) Disconnect(ctx context.Context, id string) error {
	if _, err := m.getServer(ctx, id); err != nil {
		return err
	}

	entry := m.getEntry(id)
	if entry == nil {
		return nil
	}

	entry.mu.Lock()
	defer entry.mu.Unlock()
	m.disconnectLocked(entry)
	return nil
}

func (m *Manager) RefreshTools(ctx context.Context, id string) ([]*domains.McpTool, error) {
	if _, err := m.getServer(ctx, id); err != nil {
		return nil, err
	}

	entry := m.getEntry(id)
	if entry == nil {
		return nil, apperrors.ErrMcpServerDisconnected
	}

	entry.mu.Lock()
	defer entry.mu.Unlock()

	if entry.client == nil {
		return nil, apperrors.ErrMcpServerDisconnected
	}

	if err := m.listAndApplyLocked(ctx, entry); err != nil {
		return nil, errors.Join(apperrors.ErrMcpListToolsFailed, err)
	}

	return append([]*domains.McpTool(nil), entry.tools...), nil
}

func (m *Manager) ListTools(ctx context.Context, id string) ([]*domains.McpTool, error) {
	if _, err := m.getServer(ctx, id); err != nil {
		return nil, err
	}

	entry := m.getEntry(id)
	if entry == nil {
		return nil, apperrors.ErrMcpServerDisconnected
	}

	entry.mu.Lock()
	defer entry.mu.Unlock()

	if entry.client == nil {
		return nil, apperrors.ErrMcpServerDisconnected
	}

	return append([]*domains.McpTool(nil), entry.tools...), nil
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

func (m *Manager) sessionForCall(serverID string) (*session, *domains.McpServer, *mcp.ClientSession, error) {
	entry := m.getEntry(serverID)
	if entry == nil {
		return nil, nil, nil, apperrors.ErrMcpServerDisconnected
	}

	entry.mu.Lock()
	defer entry.mu.Unlock()

	if entry.client == nil {
		return nil, nil, nil, apperrors.ErrMcpServerDisconnected
	}

	return entry, entry.config, entry.client, nil
}

func (m *Manager) ApprovalPolicy(serverID string) (string, error) {
	entry := m.getEntry(serverID)
	if entry == nil {
		return "", apperrors.ErrMcpServerDisconnected
	}

	entry.mu.Lock()
	defer entry.mu.Unlock()

	if entry.client == nil {
		return "", apperrors.ErrMcpServerDisconnected
	}

	return entry.config.ApprovalPolicy, nil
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
