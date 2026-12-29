package settings

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/paths"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSchemaJSON = `{
  "version": 1,
  "sections": [
    {
      "id": "main",
      "title": "Main",
      "fields": [
        {"key": "bot_token", "type": "string", "label": "Bot Token", "secret": true, "required": true},
        {"key": "webhook_secret", "type": "string", "label": "Webhook Secret", "secret": true},
        {"key": "allowed_user_ids", "type": "number_array", "label": "Allowed User IDs", "default": []},
        {"key": "enabled", "type": "boolean", "label": "Enabled", "default": true},
        {"key": "label", "type": "string", "label": "Label", "default": "hello", "pattern": "^[a-z]+$"}
      ]
    }
  ]
}`

type settingsFixture struct {
	manager     *Manager
	plugin      *domains.Plugin
	configDir   string
	configPath  string
	secretsPath string
}

func newSettingsFixture(t *testing.T) *settingsFixture {
	t.Helper()

	oldPluginDir, oldPluginConfigDir := paths.PluginDir, paths.PluginConfigDir
	paths.PluginDir = filepath.Join(t.TempDir(), "plugins")
	paths.PluginConfigDir = filepath.Join(t.TempDir(), "configs")
	t.Cleanup(func() {
		paths.PluginDir = oldPluginDir
		paths.PluginConfigDir = oldPluginConfigDir
	})

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	pluginDir := filepath.Join(paths.PluginDir, "nagare.plugin.test")
	require.NoError(t, os.MkdirAll(pluginDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(pluginDir, "metadata.json"), []byte(`{
		"package_name": "nagare.plugin.test",
		"name": "Test",
		"version": "1.0.0",
		"api_version": "1",
		"author": "tester",
		"features": ["chat", "settings"],
		"config_schema": "config.schema.json",
		"bin": {"linux": "bin/test"}
	}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(pluginDir, "config.schema.json"), []byte(testSchemaJSON), 0o644))

	plugin := &domains.Plugin{
		PackageName: "nagare.plugin.test",
		Name:        "Test",
		Features:    []domains.Feature{domains.ChatFeature, domains.SettingsFeature},
		IsActive:    true,
	}
	pluginRepo := repositories.NewPluginRepository(db)
	require.NoError(t, pluginRepo.Create(context.Background(), plugin))

	configDir := filepath.Join(paths.PluginConfigDir, plugin.PackageName)
	return &settingsFixture{
		manager:     NewManager(pluginRepo, eventbus.ProvideEventBus(), logger.NewLogger()),
		plugin:      plugin,
		configDir:   configDir,
		configPath:  filepath.Join(configDir, "config.json"),
		secretsPath: filepath.Join(configDir, "secrets.json"),
	}
}

func rawMessage(t *testing.T, value string) json.RawMessage {
	t.Helper()
	return json.RawMessage(value)
}

func TestManagerEnsureDefaultsAndGet(t *testing.T) {
	fix := newSettingsFixture(t)
	ctx := context.Background()

	require.NoError(t, os.MkdirAll(fix.configDir, 0o755))
	require.NoError(t, os.WriteFile(fix.configPath, []byte(`{"label":"custom"}`), 0o644))

	require.NoError(t, fix.manager.EnsureDefaults(ctx, fix.plugin))

	settings, err := fix.manager.GetSettings(ctx, fix.plugin.ID)
	require.NoError(t, err)
	assert.Equal(t, rawMessage(t, `"custom"`), settings.Values["label"], "defaults must not overwrite user values")
	assert.Equal(t, rawMessage(t, "true"), settings.Values["enabled"])
	assert.Equal(t, rawMessage(t, "[]"), settings.Values["allowed_user_ids"])
	assert.False(t, settings.SecretStatus["bot_token"])
	_, leaked := settings.Values["bot_token"]
	assert.False(t, leaked)
}

func TestManagerUpdateSettingsSecretsLifecycle(t *testing.T) {
	fix := newSettingsFixture(t)
	ctx := context.Background()

	// Missing required secret is rejected without touching files.
	_, err := fix.manager.UpdateSettings(ctx, fix.plugin.ID, &PluginSettingsUpdate{
		Values: map[string]json.RawMessage{"label": rawMessage(t, `"abc"`)},
	})
	assert.ErrorIs(t, err, apperrors.ErrPluginSettingsInvalid)

	// Set secrets + values.
	result, err := fix.manager.UpdateSettings(ctx, fix.plugin.ID, &PluginSettingsUpdate{
		Values: map[string]json.RawMessage{
			"label":            rawMessage(t, `"abc"`),
			"allowed_user_ids": rawMessage(t, `[1,2]`),
		},
		Secrets: map[string]SecretUpdate{
			"bot_token":      {Action: "set", Value: "super-secret-token"},
			"webhook_secret": {Action: "set", Value: "wh-secret"},
		},
	})
	require.NoError(t, err)
	assert.True(t, result.RestartRequired, "secret change on an active plugin requires restart")
	assert.Contains(t, result.ChangedKeys, "label")
	assert.Contains(t, result.ChangedKeys, "bot_token")

	configBytes, err := os.ReadFile(fix.configPath)
	require.NoError(t, err)
	assert.NotContains(t, string(configBytes), "super-secret-token")
	assert.NotContains(t, string(configBytes), "bot_token")

	secretsBytes, err := os.ReadFile(fix.secretsPath)
	require.NoError(t, err)
	assert.Contains(t, string(secretsBytes), "super-secret-token")

	settingsBytes, err := json.Marshal(result.Settings)
	require.NoError(t, err)
	assert.NotContains(t, string(settingsBytes), "super-secret-token")
	assert.True(t, result.Settings.SecretStatus["bot_token"])

	if runtime.GOOS != "windows" {
		info, err := os.Stat(fix.secretsPath)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	}

	// No temp files left behind.
	entries, err := os.ReadDir(fix.configDir)
	require.NoError(t, err)
	for _, entry := range entries {
		assert.False(t, strings.HasPrefix(entry.Name(), ".tmp-"), "leftover temp file %s", entry.Name())
	}

	// Unknown key and wrong-typed array are rejected before writing.
	before, _ := os.ReadFile(fix.configPath)
	_, err = fix.manager.UpdateSettings(ctx, fix.plugin.ID, &PluginSettingsUpdate{
		Values: map[string]json.RawMessage{"nope": rawMessage(t, `1`)},
	})
	assert.ErrorIs(t, err, apperrors.ErrPluginSettingsInvalid)
	_, err = fix.manager.UpdateSettings(ctx, fix.plugin.ID, &PluginSettingsUpdate{
		Values: map[string]json.RawMessage{"allowed_user_ids": rawMessage(t, `[1.5]`)},
	})
	assert.ErrorIs(t, err, apperrors.ErrPluginSettingsInvalid)
	after, _ := os.ReadFile(fix.configPath)
	assert.Equal(t, before, after)

	// Keep preserves, clear deletes the optional webhook secret.
	result, err = fix.manager.UpdateSettings(ctx, fix.plugin.ID, &PluginSettingsUpdate{
		Secrets: map[string]SecretUpdate{
			"bot_token":      {Action: "keep"},
			"webhook_secret": {Action: "clear"},
		},
	})
	require.NoError(t, err)
	assert.Contains(t, result.DeletedSecrets, "webhook_secret")
	assert.True(t, result.Settings.SecretStatus["bot_token"])
	assert.False(t, result.Settings.SecretStatus["webhook_secret"])

	// Clearing the required secret is rejected.
	_, err = fix.manager.UpdateSettings(ctx, fix.plugin.ID, &PluginSettingsUpdate{
		Secrets: map[string]SecretUpdate{"bot_token": {Action: "clear"}},
	})
	assert.ErrorIs(t, err, apperrors.ErrPluginSettingsInvalid)
}

func TestManagerMigratesLegacySecretOnUpdate(t *testing.T) {
	fix := newSettingsFixture(t)
	ctx := context.Background()

	require.NoError(t, os.MkdirAll(fix.configDir, 0o755))
	require.NoError(t, os.WriteFile(fix.configPath, []byte(`{"bot_token":"legacy-secret","label":"abc"}`), 0o644))

	result, err := fix.manager.UpdateSettings(ctx, fix.plugin.ID, &PluginSettingsUpdate{})
	require.NoError(t, err)
	assert.True(t, result.Settings.SecretStatus["bot_token"])

	configBytes, err := os.ReadFile(fix.configPath)
	require.NoError(t, err)
	assert.NotContains(t, string(configBytes), "legacy-secret")
	secretsBytes, err := os.ReadFile(fix.secretsPath)
	require.NoError(t, err)
	assert.Contains(t, string(secretsBytes), "legacy-secret")
}

func TestManagerRemoveConfig(t *testing.T) {
	fix := newSettingsFixture(t)
	ctx := context.Background()

	require.NoError(t, os.MkdirAll(fix.configDir, 0o755))
	require.NoError(t, os.WriteFile(fix.secretsPath, []byte(`{}`), 0o600))
	require.NoError(t, fix.manager.RemoveConfig(ctx, fix.plugin.PackageName))
	_, err := os.Stat(fix.configDir)
	assert.True(t, os.IsNotExist(err))
}
