package settings

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/paths"
	"github.com/nagare-agent/nagare/v2/pkgs/plugin/metadata"
)

type PluginSettings struct {
	PluginID     string
	Schema       *metadata.ConfigSchema
	Values       map[string]json.RawMessage
	SecretStatus map[string]bool
}

type SecretUpdate struct {
	Action string // "keep" | "set" | "clear"
	Value  string
}

type PluginSettingsUpdate struct {
	Values  map[string]json.RawMessage
	Secrets map[string]SecretUpdate
}

type UpdateResult struct {
	Settings        *PluginSettings
	RestartRequired bool
	ChangedKeys     []string
	DeletedSecrets  []string
}

type Manager struct {
	pluginRepo *repositories.PluginRepository
	eventBus   *eventbus.EventBus
	logger     *slog.Logger
}

func (m *Manager) pluginByID(ctx context.Context, id string) (*domains.Plugin, error) {
	plugin, err := m.pluginRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrPluginNotFound
		}
		m.logger.Warn("load plugin for settings failed", "plugin_id", id, "err", err)
		return nil, apperrors.ErrPluginSettingsInvalid
	}
	return plugin, nil
}

func (m *Manager) loadPluginAndSchema(
	ctx context.Context,
	id string,
) (*domains.Plugin, *metadata.ConfigSchema, error) {
	plugin, err := m.pluginByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	schema, err := loadInstalledSchema(m.logger, plugin)
	if err != nil {
		return nil, nil, err
	}
	return plugin, schema, nil
}

func configPaths(plugin *domains.Plugin) (configPath, secretsPath string) {
	dir := pluginConfigDir(plugin)
	return filepath.Join(dir, "config.json"), filepath.Join(dir, "secrets.json")
}

func (m *Manager) readStored(plugin *domains.Plugin) (map[string]json.RawMessage, map[string]json.RawMessage, error) {
	configPath, secretsPath := configPaths(plugin)
	configValues, err := readJSONMap(configPath)
	if err != nil {
		m.logger.Warn("read plugin config failed", "package_name", plugin.PackageName, "err", err)
		return nil, nil, apperrors.ErrPluginSettingsInvalid
	}
	secretValues, err := readJSONMap(secretsPath)
	if err != nil {
		m.logger.Warn("read plugin secrets failed", "package_name", plugin.PackageName, "err", err)
		return nil, nil, apperrors.ErrPluginSettingsInvalid
	}
	return configValues, secretValues, nil
}

// buildValues merges schema defaults under stored non-secret values for
// schema-declared non-secret fields only.
func buildValues(schema *metadata.ConfigSchema, stored map[string]json.RawMessage) map[string]json.RawMessage {
	values := make(map[string]json.RawMessage)
	for _, section := range schema.Sections {
		for _, field := range section.Fields {
			if field.Secret {
				continue
			}
			if len(field.Default) > 0 {
				values[field.Key] = append(json.RawMessage(nil), field.Default...)
			}
			if raw, ok := stored[field.Key]; ok {
				values[field.Key] = append(json.RawMessage(nil), raw...)
			}
		}
	}
	return values
}

func (m *Manager) buildSettings(
	plugin *domains.Plugin,
	schema *metadata.ConfigSchema,
	configValues, secretValues map[string]json.RawMessage,
) *PluginSettings {
	secretStatus := make(map[string]bool)
	for _, section := range schema.Sections {
		for _, field := range section.Fields {
			if !field.Secret {
				continue
			}
			secretStatus[field.Key] = secretIsSet(secretValues[field.Key]) || secretIsSet(configValues[field.Key])
		}
	}
	return &PluginSettings{
		PluginID:     plugin.ID,
		Schema:       schema,
		Values:       buildValues(schema, configValues),
		SecretStatus: secretStatus,
	}
}

// GetSettings returns the sanitized settings for a plugin.
func (m *Manager) GetSettings(ctx context.Context, pluginID string) (*PluginSettings, error) {
	plugin, schema, err := m.loadPluginAndSchema(ctx, pluginID)
	if err != nil {
		return nil, err
	}
	configValues, secretValues, err := m.readStored(plugin)
	if err != nil {
		return nil, err
	}
	return m.buildSettings(plugin, schema, configValues, secretValues), nil
}

// EnsureDefaults fills in missing schema defaults in config.json. It
// never overwrites user values and never touches secrets; failures are
// logged and swallowed so install/start are not blocked.
func (m *Manager) EnsureDefaults(ctx context.Context, plugin *domains.Plugin) error {
	if plugin == nil {
		return nil
	}
	schema, err := loadInstalledSchema(m.logger, plugin)
	if err != nil {
		if errors.Is(err, apperrors.ErrPluginSettingsNotFound) {
			return nil
		}
		m.logger.Warn("load plugin schema for defaults failed", "package_name", plugin.PackageName, "err", err)
		return nil
	}

	configPath, _ := configPaths(plugin)
	configValues, err := readJSONMap(configPath)
	if err != nil {
		m.logger.Warn("read plugin config for defaults failed", "package_name", plugin.PackageName, "err", err)
		return nil
	}

	changed := false
	for _, section := range schema.Sections {
		for _, field := range section.Fields {
			if field.Secret || len(field.Default) == 0 {
				continue
			}
			if _, exists := configValues[field.Key]; !exists {
				configValues[field.Key] = append(json.RawMessage(nil), field.Default...)
				changed = true
			}
		}
	}
	if !changed {
		return nil
	}
	if err := writeJSONAtomic(m.logger, configPath, configValues, 0o644); err != nil {
		m.logger.Warn("write plugin config defaults failed", "package_name", plugin.PackageName, "err", err)
	}
	return nil
}

// RemoveConfig deletes the plugin's whole user-config directory,
// including secrets.json. Used on uninstall.
func (m *Manager) RemoveConfig(_ context.Context, packageName string) error {
	return os.RemoveAll(filepath.Join(paths.PluginConfigDir, packageName))
}

// @Injectable
func NewManager(
	pluginRepo *repositories.PluginRepository,
	eventBus *eventbus.EventBus,
	logger *logger.Logger,
) *Manager {
	return &Manager{
		pluginRepo: pluginRepo,
		eventBus:   eventBus,
		logger:     logger.With("module", "plugin-settings"),
	}
}
