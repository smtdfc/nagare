package settings

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/pkgs/plugin/metadata"
)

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
