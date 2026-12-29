package repositories

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newPluginTestRepository(t *testing.T) (*PluginRepository, *SessionRepository) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	return NewPluginRepository(db), NewSessionRepository(db)
}

func TestPluginRepository_CreateGetUpdateDelete(t *testing.T) {
	repo, _ := newPluginTestRepository(t)
	ctx := context.Background()

	entity := &domains.Plugin{
		PackageName:     "com.example.weather",
		Name:            "Weather",
		Author:          "example",
		Features:        []domains.Feature{domains.ChatFeature, domains.ToolFeature},
		Version:         "1.0.0",
		Bin:             "/tmp/weather",
		SignatureStatus: domains.SignatureStatusUnsigned,
		IsActive:        true,
		LastStatus:      domains.StatusUnknown,
	}
	require.NoError(t, repo.Create(ctx, entity))
	require.NotEmpty(t, entity.ID)

	stored, err := repo.GetByPackageName(ctx, "com.example.weather")
	require.NoError(t, err)
	require.NotNil(t, stored)
	assert.Equal(t, []domains.Feature{domains.ChatFeature, domains.ToolFeature}, stored.Features)
	assert.True(t, stored.IsActive)

	missing, err := repo.GetByPackageName(ctx, "com.example.missing")
	assert.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, missing)

	stored.Name = "Weather Pro"
	stored.IsActive = false
	require.NoError(t, repo.Update(ctx, stored))

	active, err := repo.ListActive(ctx)
	require.NoError(t, err)
	assert.Empty(t, active)

	list, err := repo.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "Weather Pro", list[0].Name)

	require.NoError(t, repo.Delete(ctx, stored.ID))
	removed, err := repo.GetByID(ctx, stored.ID)
	assert.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, removed)

	assert.ErrorIs(t, repo.Update(ctx, &domains.Plugin{ID: "missing"}), ErrNotFound)
	assert.ErrorIs(t, repo.Delete(ctx, "missing"), ErrNotFound)
}
