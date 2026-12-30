package settings

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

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

// UpdateSettings validates and persists a settings update, then
// publishes the internal config-updated event. Secret values are never
// logged or included in the returned settings.
func (m *Manager) UpdateSettings(
	ctx context.Context,
	pluginID string,
	update *PluginSettingsUpdate,
) (*UpdateResult, error) {
	plugin, schema, err := m.loadPluginAndSchema(ctx, pluginID)
	if err != nil {
		return nil, err
	}
	if update == nil {
		update = &PluginSettingsUpdate{}
	}

	for key, raw := range update.Values {
		field := schema.FieldByKey(key)
		if field == nil || field.Secret {
			m.logger.Warn("plugin settings update rejected unknown or secret key", "package_name", plugin.PackageName, "key", key)
			return nil, apperrors.ErrPluginSettingsInvalid
		}
		if err := field.ValidateValue(raw); err != nil {
			m.logger.Warn("plugin settings update invalid value", "package_name", plugin.PackageName, "key", key, "err", err)
			return nil, apperrors.ErrPluginSettingsInvalid
		}
	}
	for key, secret := range update.Secrets {
		field := schema.FieldByKey(key)
		if field == nil || !field.Secret {
			m.logger.Warn("plugin settings update rejected unknown or non-secret key", "package_name", plugin.PackageName, "key", key, "action", secret.Action)
			return nil, apperrors.ErrPluginSettingsInvalid
		}
		switch secret.Action {
		case "keep", "clear":
		case "set":
			if strings.TrimSpace(secret.Value) == "" {
				return nil, apperrors.ErrPluginSettingsInvalid
			}
		default:
			m.logger.Warn("plugin settings update rejected secret action", "package_name", plugin.PackageName, "key", key, "action", secret.Action)
			return nil, apperrors.ErrPluginSettingsInvalid
		}
	}

	storedConfig, storedSecrets, err := m.readStored(plugin)
	if err != nil {
		return nil, err
	}
	previousValues := buildValues(schema, storedConfig)

	// Migrate legacy secrets that still live in config.json.
	for _, section := range schema.Sections {
		for _, field := range section.Fields {
			if !field.Secret {
				continue
			}
			if raw, ok := storedConfig[field.Key]; ok {
				if _, exists := storedSecrets[field.Key]; !exists {
					storedSecrets[field.Key] = append(json.RawMessage(nil), raw...)
				}
			}
		}
	}

	// Effective non-secret config: defaults, then stored values
	// (including unknown legacy keys, minus secret fields), then PUT.
	effectiveConfig := make(map[string]json.RawMessage)
	for _, section := range schema.Sections {
		for _, field := range section.Fields {
			if !field.Secret && len(field.Default) > 0 {
				effectiveConfig[field.Key] = append(json.RawMessage(nil), field.Default...)
			}
		}
	}
	for key, raw := range storedConfig {
		if field := schema.FieldByKey(key); field != nil && field.Secret {
			continue
		}
		effectiveConfig[key] = append(json.RawMessage(nil), raw...)
	}
	for key, raw := range update.Values {
		effectiveConfig[key] = append(json.RawMessage(nil), raw...)
	}

	if err := validateRequiredValues(schema, effectiveConfig); err != nil {
		return nil, err
	}

	changedKeys := changedValueKeys(previousValues, buildValues(schema, effectiveConfig))
	var changedSecrets []string
	var deletedSecrets []string
	for key, secret := range update.Secrets {
		switch secret.Action {
		case "set":
			trimmed := strings.TrimSpace(secret.Value)
			encoded, err := json.Marshal(trimmed)
			if err != nil {
				m.logger.Error("encode plugin secret failed", "package_name", plugin.PackageName, "key", key, "err", err)
				return nil, apperrors.ErrPluginSettingsWriteFailed
			}
			old := ""
			if raw, ok := storedSecrets[key]; ok {
				if err := json.Unmarshal(raw, &old); err != nil {
					m.logger.Warn("decode existing plugin secret failed", "package_name", plugin.PackageName, "key", key, "err", err)
				}
			}
			if old != trimmed {
				storedSecrets[key] = encoded
				changedSecrets = append(changedSecrets, key)
			}
		case "clear":
			if _, ok := storedSecrets[key]; ok {
				delete(storedSecrets, key)
				deletedSecrets = append(deletedSecrets, key)
			}
		case "keep":
		}
	}
	sort.Strings(changedSecrets)
	sort.Strings(deletedSecrets)

	if err := validateRequiredSecrets(schema, storedSecrets); err != nil {
		return nil, err
	}

	configPath, secretsPath := configPaths(plugin)
	if err := writeJSONAtomic(m.logger, configPath, effectiveConfig, 0o644); err != nil {
		m.logger.Error("write plugin config failed", "package_name", plugin.PackageName, "err", err)
		return nil, apperrors.ErrPluginSettingsWriteFailed
	}
	if err := writeJSONAtomic(m.logger, secretsPath, storedSecrets, 0o600); err != nil {
		m.logger.Error("write plugin secrets failed", "package_name", plugin.PackageName, "err", err)
		return nil, apperrors.ErrPluginSettingsWriteFailed
	}

	restartRequired := plugin.IsActive && (len(deletedSecrets) > 0 || len(changedSecrets) > 0 ||
		!plugin.HasFeature(domains.SettingsFeature))

	eventChangedKeys := append(append([]string(nil), changedKeys...), changedSecrets...)
	sort.Strings(eventChangedKeys)
	if m.eventBus != nil {
		if err := m.eventBus.Publish(eventbus.PluginConfigUpdatedEvent, eventbus.PluginConfigUpdatedEventPayload{
			PluginID:          plugin.ID,
			Version:           schema.Version,
			ChangedKeys:       eventChangedKeys,
			DeletedSecretKeys: deletedSecrets,
			RestartRequired:   restartRequired,
		}); err != nil {
			m.logger.Warn("publish plugin config updated event failed", "package_name", plugin.PackageName, "plugin_id", plugin.ID, "err", err)
		}
	}

	settings := m.buildSettings(plugin, schema, effectiveConfig, storedSecrets)
	return &UpdateResult{
		Settings:        settings,
		RestartRequired: restartRequired,
		ChangedKeys:     eventChangedKeys,
		DeletedSecrets:  deletedSecrets,
	}, nil
}

func validateRequiredValues(schema *metadata.ConfigSchema, effectiveConfig map[string]json.RawMessage) error {
	for _, section := range schema.Sections {
		for i := range section.Fields {
			field := &section.Fields[i]
			if field.Secret || !field.Required {
				continue
			}
			raw, ok := effectiveConfig[field.Key]
			if !ok || isEmptyValue(field, raw) {
				return apperrors.ErrPluginSettingsInvalid
			}
		}
	}
	return nil
}

func validateRequiredSecrets(schema *metadata.ConfigSchema, effectiveSecrets map[string]json.RawMessage) error {
	for _, section := range schema.Sections {
		for _, field := range section.Fields {
			if !field.Secret || !field.Required {
				continue
			}
			if !secretIsSet(effectiveSecrets[field.Key]) {
				return apperrors.ErrPluginSettingsInvalid
			}
		}
	}
	return nil
}

func changedValueKeys(before, after map[string]json.RawMessage) []string {
	keys := make(map[string]struct{})
	for key := range before {
		keys[key] = struct{}{}
	}
	for key := range after {
		keys[key] = struct{}{}
	}
	changed := make([]string, 0)
	for key := range keys {
		if string(before[key]) != string(after[key]) {
			changed = append(changed, key)
		}
	}
	sort.Strings(changed)
	return changed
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
