package repositories

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func newKVTestRepository(t *testing.T) (*KVRepository, *bun.DB) {
	t.Helper()
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "KVs.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return NewKVRepository(db), db
}

func TestKVRepository_GetScopeAndFilterKeys(t *testing.T) {
	repo, _ := newKVTestRepository(t)
	ctx := context.Background()
	require.NoError(t, repo.Update(ctx, "general", map[string]string{"a": "one", "b": "two"}))
	require.NoError(t, repo.Update(ctx, "other", map[string]string{"a": "other"}))

	all, err := repo.Get(ctx, "general", nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"a": "one", "b": "two"}, all)

	filtered, err := repo.Get(ctx, "general", []string{"b"})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"b": "two"}, filtered)

	missing, err := repo.Get(ctx, "general", []string{"absent"})
	require.NoError(t, err)
	assert.Empty(t, missing)
}

func TestKVRepository_UpdateUpsertsAndDelete(t *testing.T) {
	repo, _ := newKVTestRepository(t)
	ctx := context.Background()

	assert.NoError(t, repo.Update(ctx, "general", nil))
	require.NoError(t, repo.Update(ctx, "general", map[string]string{"theme": "light", "language": "en"}))
	require.NoError(t, repo.Update(ctx, "general", map[string]string{"theme": "dark", "new": "value"}))

	got, err := repo.Get(ctx, "general", nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"theme": "dark", "language": "en", "new": "value"}, got)

	require.NoError(t, repo.Delete(ctx, "general", []string{"theme", "new"}))
	got, err = repo.Get(ctx, "general", nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"language": "en"}, got)
	assert.NoError(t, repo.Delete(ctx, "general", nil))
}

func TestKVRepository_ClosedDatabaseReturnsErrors(t *testing.T) {
	repo, db := newKVTestRepository(t)
	require.NoError(t, db.Close())

	_, getErr := repo.Get(context.Background(), "general", nil)
	assert.Error(t, getErr)
	assert.Error(t, repo.Update(context.Background(), "general", map[string]string{"a": "b"}))
	assert.Error(t, repo.Delete(context.Background(), "general", []string{"a"}))
}
