package database

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitDatabase(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "databases", "main.db")
	require.NoError(t, os.MkdirAll(filepath.Dir(dbPath), 0o755))

	db, err := InitDatabase(&filesystem.DataPaths{MainDatabaseFile: dbPath})
	require.NoError(t, err)
	require.NotNil(t, db)
	t.Cleanup(func() { _ = db.Close() })

	require.NoError(t, db.Ping())
	assert.NoError(t, db.QueryRow("SELECT 1").Scan(new(int)))

	_, statErr := os.Stat(dbPath)
	assert.NoError(t, statErr, "sqlite file should be created at the configured path")
}

func TestRunMigration_CreatesModelProviderTable(t *testing.T) {
	db, err := InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	var count int
	err = db.NewRaw(
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?",
		"model_providers",
	).Scan(t.Context(), &count)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestRunMigration_CreatesSessionsTable(t *testing.T) {
	db, err := InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	var count int
	err = db.NewRaw(
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?",
		"sessions",
	).Scan(t.Context(), &count)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestRunMigration_CreatesSessionModelColumns(t *testing.T) {
	db, err := InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	var count int
	err = db.NewRaw(
		"SELECT COUNT(*) FROM pragma_table_info('sessions') WHERE name IN (?, ?)",
		"current_model",
		"current_provider",
	).Scan(t.Context(), &count)
	require.NoError(t, err)
	assert.Equal(t, 2, count)
}

func TestRunMigration_AddsSessionColumnsToExistingTable(t *testing.T) {
	db, err := InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "legacy.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(t.Context(), "DROP TABLE sessions")
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "CREATE TABLE sessions (id TEXT PRIMARY KEY, title TEXT NOT NULL, type INTEGER NOT NULL DEFAULT 0, plugin_id TEXT)")
	require.NoError(t, err)

	require.NoError(t, RunMigration(db))

	var count int
	err = db.NewRaw(
		"SELECT COUNT(*) FROM pragma_table_info('sessions') WHERE name IN (?, ?)",
		"current_model",
		"current_provider",
	).Scan(t.Context(), &count)
	require.NoError(t, err)
	assert.Equal(t, 2, count)

	_, err = db.ExecContext(t.Context(), "INSERT INTO sessions (id, title) VALUES ('session-1', 'legacy')")
	require.NoError(t, err)
}

func TestRunMigration_CreatesMessagesTable(t *testing.T) {
	db, err := InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	var count int
	err = db.NewRaw(
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?",
		"messages",
	).Scan(t.Context(), &count)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestRunMigration_BackfillsChannelsFromLegacySessions(t *testing.T) {
	db, err := InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "legacy.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(t.Context(), "DROP TABLE sessions")
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "CREATE TABLE sessions (id TEXT PRIMARY KEY, title TEXT NOT NULL, type INTEGER NOT NULL DEFAULT 0, plugin_id TEXT, channel_id TEXT NOT NULL DEFAULT '')")
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "INSERT INTO sessions (id, title, type, plugin_id, channel_id) VALUES ('session-1', 'telegram:42', 1, 'plugin-1', 'telegram:42'), ('session-2', 'plain', 0, NULL, '')")
	require.NoError(t, err)

	require.NoError(t, RunMigration(db))

	var row struct {
		SessionID     string `bun:"session_id"`
		PluginID      string `bun:"plugin_id"`
		ExternalID    string `bun:"external_id"`
		IsActive      int    `bun:"is_active"`
		AllowMessages int    `bun:"allow_messages"`
	}
	err = db.NewRaw("SELECT session_id, plugin_id, external_id, is_active, allow_messages FROM channels").Scan(t.Context(), &row)
	require.NoError(t, err)
	assert.Equal(t, "session-1", row.SessionID)
	assert.Equal(t, "plugin-1", row.PluginID)
	assert.Equal(t, "telegram:42", row.ExternalID)
	assert.Equal(t, 1, row.IsActive)
	assert.Equal(t, 1, row.AllowMessages)

	var columnCount int
	err = db.NewRaw(
		"SELECT COUNT(*) FROM pragma_table_info('sessions') WHERE name = ?",
		"channel_id",
	).Scan(t.Context(), &columnCount)
	require.NoError(t, err)
	assert.Equal(t, 0, columnCount)

	require.NoError(t, RunMigration(db))

	var channelCount int
	err = db.NewRaw("SELECT COUNT(*) FROM channels").Scan(t.Context(), &channelCount)
	require.NoError(t, err)
	assert.Equal(t, 1, channelCount)
}

func TestRunMigration_CreatesKVTable(t *testing.T) {
	db, err := InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "kv.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	var count int
	err = db.NewRaw(
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?",
		"kv",
	).Scan(t.Context(), &count)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestInitDatabase_PathWithSpaces(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "my data", "main.db")
	require.NoError(t, os.MkdirAll(filepath.Dir(dbPath), 0o755))

	db, err := InitDatabase(&filesystem.DataPaths{MainDatabaseFile: dbPath})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	assert.NoError(t, db.Ping())
	_, statErr := os.Stat(dbPath)
	assert.NoError(t, statErr)
}

func TestInitDatabase_ReopenSameFile(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "main.db")
	paths := &filesystem.DataPaths{MainDatabaseFile: dbPath}

	first, err := InitDatabase(paths)
	require.NoError(t, err)
	require.NoError(t, first.Close())

	second, err := InitDatabase(paths)
	require.NoError(t, err)
	t.Cleanup(func() { _ = second.Close() })

	assert.NoError(t, second.Ping())
}

func TestInitDatabase_RejectsEmptyPath(t *testing.T) {
	tests := []struct {
		name  string
		paths *filesystem.DataPaths
	}{
		{name: "nil paths", paths: nil},
		{name: "empty struct", paths: &filesystem.DataPaths{}},
		{name: "empty file path", paths: &filesystem.DataPaths{DataDir: "/tmp", DatabasesDir: "/tmp/databases"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := InitDatabase(tt.paths)

			assert.ErrorIs(t, err, apperrors.ErrDatabasePathEmpty)
			assert.Nil(t, db)
		})
	}
}
