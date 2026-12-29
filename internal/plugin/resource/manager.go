package resource

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/internal/prompt"
	"github.com/nagare-agent/nagare/v2/internal/tool"
	pluginTool "github.com/nagare-agent/nagare/v2/internal/tool/plugin"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
)

var ErrSystemPromptTooLarge = errors.New("system prompt too large")

type Manager struct {
	toolMgr  *tool.Manager
	eventBus *eventbus.EventBus
	logger   *slog.Logger
}

func (m *Manager) RegisterTool(pluginID string, definition contracts.PluginTool) error {
	registry := m.toolMgr.GetRegistry()
	proxy := pluginTool.NewTool(
		definition.Name,
		definition.Args,
		definition.Description,
		definition.Categories,
		pluginID,
		m.eventBus,
	)

	if err := registry.RegisterOwnedTool(proxy, pluginID, true); err != nil {
		return err
	}

	m.logger.Info("registered plugin tool", "plugin_id", pluginID, "name", definition.Name)
	return nil
}

func (m *Manager) RegisterToolCategories(pluginID string, categories map[string]string) {
	m.toolMgr.GetRegistry().RegisterPluginCategories(pluginID, categories)
	m.logger.Info("registered plugin categories", "plugin_id", pluginID, "count", len(categories))
}

func (m *Manager) SetSystemPrompt(pluginID, content string) error {
	if len(content) > contracts.MaxSystemPromptBytes {
		return ErrSystemPromptTooLarge
	}

	prompt.SetPluginSystemPrompt(pluginID, content)
	m.logger.Info("updated plugin system prompt", "plugin_id", pluginID, "bytes", len(content))
	return nil
}

func (m *Manager) ClearSystemPrompt(pluginID string) {
	prompt.ClearPluginSystemPrompt(pluginID)
	m.logger.Info("cleared plugin system prompt", "plugin_id", pluginID)
}

func (m *Manager) Release(pluginID string) {
	pluginID = strings.TrimSpace(pluginID)
	if pluginID == "" {
		return
	}

	removed := m.toolMgr.GetRegistry().UnregisterOwnedTools(pluginID)
	prompt.ClearPluginSystemPrompt(pluginID)

	m.logger.Info("released plugin resources", "plugin_id", pluginID, "tools", strings.Join(removed, ", "))
}

// @Injectable
func NewPluginResourceManager(
	toolMgr *tool.Manager,
	eventBus *eventbus.EventBus,
	logger *logger.Logger,
) *Manager {
	return &Manager{
		toolMgr:  toolMgr,
		eventBus: eventBus,
		logger:   logger.With("module", "plugin-resource"),
	}
}
