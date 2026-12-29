package settings

import (
	"encoding/json"
	"errors"
	"io/fs"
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
func loadInstalledSchema(plugin *domains.Plugin) (*metadata.ConfigSchema, error) {
	installedDir := installedPluginDir(plugin)
	metadataPath := filepath.Join(installedDir, "metadata.json")
	content, err := os.ReadFile(metadataPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, apperrors.ErrPluginSettingsNotFound
		}
		return nil, apperrors.ErrPluginSettingsInvalid
	}
	pluginMetadata, err := helpers.UnmarshalJson[metadata.PluginMetadata](string(content))
	if err != nil || pluginMetadata.ConfigSchema == "" {
		return nil, apperrors.ErrPluginSettingsNotFound
	}

	schemaPath, err := resolveInside(installedDir, pluginMetadata.ConfigSchema)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(schemaPath); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, apperrors.ErrPluginSettingsNotFound
		}
		return nil, apperrors.ErrPluginSettingsInvalid
	}
	schema, err := metadata.LoadConfigSchema(schemaPath)
	if err != nil {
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
