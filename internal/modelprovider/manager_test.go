package modelprovider

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider/adapters"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func newTestManager(t *testing.T) (*Manager, *bun.DB) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := repositories.NewModelProviderRepository(db)
	return NewModelProviderManager(logger.NewLogger(), repo), db
}

func TestNewModelProviderManager(t *testing.T) {
	manager, _ := newTestManager(t)

	require.NotNil(t, manager)
	assert.NotNil(t, manager.logger)
	assert.NotNil(t, manager.modelProviderRepo)
}

func TestManager_AddProvider(t *testing.T) {
	manager, _ := newTestManager(t)
	provider := &domains.ModelProvider{
		Name:       "OpenAI",
		BaseURL:    "https://api.openai.com/v1",
		APIKey:     "secret",
		Compatible: domains.OpenAI,
	}

	got, err := manager.AddProvider(context.Background(), provider)

	require.NoError(t, err)
	assert.Same(t, provider, got)
	assert.NotEmpty(t, provider.ID)
	assert.Equal(t, provider.Name, got.Name)
}

func TestManager_GetAdapter(t *testing.T) {
	manager, _ := newTestManager(t)
	provider := &domains.ModelProvider{
		Name:       "OpenAI",
		BaseURL:    "https://api.openai.com/v1",
		APIKey:     "secret",
		Compatible: domains.OpenAI,
	}
	require.NoError(t, manager.modelProviderRepo.Create(context.Background(), provider))

	adapter, err := manager.GetAdapter(context.Background(), provider.ID)

	require.NoError(t, err)
	assert.IsType(t, (*adapters.OpenAIAdapter)(nil), adapter)
}

func TestManager_GetAdapter_UnknownProvider(t *testing.T) {
	manager, _ := newTestManager(t)

	adapter, err := manager.GetAdapter(context.Background(), "missing")

	assert.Nil(t, adapter)
	assert.Equal(t, apperrors.ErrModelProviderNotFound, err)
}

func TestManager_UpdateProvider_KeepsAPIKeyWhenOmitted(t *testing.T) {
	manager, _ := newTestManager(t)
	ctx := context.Background()

	provider := &domains.ModelProvider{
		Name:       "OpenAI",
		BaseURL:    "https://api.openai.com/v1",
		APIKey:     "secret",
		Compatible: domains.OpenAI,
	}
	require.NoError(t, manager.modelProviderRepo.Create(ctx, provider))

	_, err := manager.UpdateProvider(ctx, &domains.ModelProvider{
		ID:         provider.ID,
		Name:       "Renamed",
		BaseURL:    "https://api.openai.com/v1",
		Compatible: domains.OpenAI,
	})
	require.NoError(t, err)

	got, err := manager.GetProvider(ctx, provider.ID)
	require.NoError(t, err)
	assert.Equal(t, "Renamed", got.Name)
	assert.Equal(t, "secret", got.APIKey)
}

func TestManager_AddProvider_RepositoryError(t *testing.T) {
	manager, db := newTestManager(t)
	require.NoError(t, db.Close())

	got, err := manager.AddProvider(context.Background(), &domains.ModelProvider{Name: "OpenAI"})

	assert.Nil(t, got)
	assert.Equal(t, apperrors.ErrAddModelProviderFailed, err)
}
