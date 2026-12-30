package settings

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/pkgs/helpers"
	"github.com/nagare-agent/nagare/v2/pkgs/paths"
	"github.com/nagare-agent/nagare/v2/pkgs/plugin/metadata"
)

func installedPluginDir(plugin *domains.Plugin) string {
	return filepath.Join(paths.PluginDir, plugin.PackageName)
}

func pluginConfigDir(plugin *domains.Plugin) string {
	return filepath.Join(paths.PluginConfigDir, plugin.PackageName)
}

// resolveInside joins a package-relative path onto dir, rejecting
// anything that would escape the directory.
func resolveInside(dir, relPath string) (string, error) {
	cleanDir := filepath.Clean(dir)
	target := filepath.Clean(filepath.Join(cleanDir, filepath.FromSlash(relPath)))
	if target != cleanDir && !strings.HasPrefix(target, cleanDir+string(filepath.Separator)) {
		return "", apperrors.ErrPluginSettingsInvalid
	}
	return target, nil
}

// loadInstalledSchema resolves the plugin's installed metadata and loads
// its declared config schema. A plugin without a declared schema (or
// whose schema file is gone) yields ErrPluginSettingsNotFound.
func logSchemaError(log *slog.Logger, message string, plugin *domains.Plugin, args ...any) {
	if log == nil {
		return
	}
	args = append([]any{"package_name", plugin.PackageName}, args...)
	log.Warn(message, args...)
}

func loadInstalledSchema(log *slog.Logger, plugin *domains.Plugin) (*metadata.ConfigSchema, error) {
	installedDir := installedPluginDir(plugin)
	metadataPath := filepath.Join(installedDir, "metadata.json")
	content, err := os.ReadFile(metadataPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			logSchemaError(log, "plugin metadata not found", plugin, "path", metadataPath)
			return nil, apperrors.ErrPluginSettingsNotFound
		}
		logSchemaError(log, "read plugin metadata failed", plugin, "path", metadataPath, "err", err)
		return nil, apperrors.ErrPluginSettingsInvalid
	}
	pluginMetadata, err := helpers.UnmarshalJson[metadata.PluginMetadata](string(content))
	if err != nil {
		logSchemaError(log, "parse plugin metadata failed", plugin, "path", metadataPath, "err", err)
		return nil, apperrors.ErrPluginSettingsNotFound
	}
	if pluginMetadata.ConfigSchema == "" {
		return nil, apperrors.ErrPluginSettingsNotFound
	}

	schemaPath, err := resolveInside(installedDir, pluginMetadata.ConfigSchema)
	if err != nil {
		logSchemaError(log, "resolve plugin config schema path failed", plugin, "path", pluginMetadata.ConfigSchema, "err", err)
		return nil, err
	}
	if _, err := os.Stat(schemaPath); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			logSchemaError(log, "plugin config schema not found", plugin, "path", schemaPath)
			return nil, apperrors.ErrPluginSettingsNotFound
		}
		logSchemaError(log, "stat plugin config schema failed", plugin, "path", schemaPath, "err", err)
		return nil, apperrors.ErrPluginSettingsInvalid
	}
	schema, err := metadata.LoadConfigSchema(schemaPath)
	if err != nil {
		logSchemaError(log, "load plugin config schema failed", plugin, "path", schemaPath, "err", err)
		return nil, apperrors.ErrPluginSettingsInvalid
	}
	return schema, nil
}

// isEmptyValue reports whether a raw value counts as unset for a
// required field of the given type.
func isEmptyValue(field *metadata.ConfigField, raw json.RawMessage) bool {
	if len(raw) == 0 || string(raw) == "null" {
		return true
	}
	switch field.Type {
	case metadata.FieldTypeString, metadata.FieldTypeEnum:
		var value string
		if err := json.Unmarshal(raw, &value); err == nil {
			return strings.TrimSpace(value) == ""
		}
	case metadata.FieldTypeStringArray:
		var values []string
		if err := json.Unmarshal(raw, &values); err == nil {
			return len(values) == 0
		}
	case metadata.FieldTypeNumberArray:
		var values []json.RawMessage
		if err := json.Unmarshal(raw, &values); err == nil {
			return len(values) == 0
		}
	}
	return false
}

// secretIsSet reports whether a stored secret raw value is a non-empty
// string.
func secretIsSet(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return false
	}
	return strings.TrimSpace(value) != ""
}
