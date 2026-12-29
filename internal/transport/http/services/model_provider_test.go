package services

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func newTestModelProviderService(t *testing.T) (*ModelProviderService, *bun.DB) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := repositories.NewModelProviderRepository(db)
	manager := modelprovider.NewModelProviderManager(logger.NewLogger(), repo)
	return NewModelProviderService(mappers.NewModelProviderMapper(), manager), db
}

func TestNewModelProviderService(t *testing.T) {
	mapper := mappers.NewModelProviderMapper()
	manager := modelprovider.NewModelProviderManager(logger.NewLogger(), nil)

	service := NewModelProviderService(mapper, manager)

	require.NotNil(t, service)
	assert.Same(t, mapper, service.modelProviderMapper)
	assert.Same(t, manager, service.modelProviderMgr)
}

func TestModelProviderService_AddModelProvider(t *testing.T) {
	service, _ := newTestModelProviderService(t)
	request := &rest.AddModelProviderRequest{
		ModelProvider: rest.ModelProviderCreate{
			Name:       "OpenAI",
			BaseURL:    "https://api.openai.com/v1",
			Compatible: rest.ModelProviderCompatibleOpenAI,
			APIKey:     "secret",
		},
	}

	response, err := service.AddModelProvider(context.Background(), request)

	require.NoError(t, err)
	require.NotNil(t, response)
	require.NotNil(t, response.ModelProvider)
	assert.NotEmpty(t, response.ModelProvider.ID)
	assert.Equal(t, request.ModelProvider.Name, response.ModelProvider.Name)
	assert.Equal(t, request.ModelProvider.BaseURL, response.ModelProvider.BaseURL)
	assert.Equal(t, request.ModelProvider.Compatible, response.ModelProvider.Compatible)
}

func TestModelProviderService_AddModelProvider_NilRequest(t *testing.T) {
	service, _ := newTestModelProviderService(t)

	response, err := service.AddModelProvider(context.Background(), nil)

	assert.Nil(t, response)
	assert.Equal(t, apperrors.ErrBadRequest, err)
}

func TestModelProviderService_AddModelProvider_RepositoryError(t *testing.T) {
	service, db := newTestModelProviderService(t)
	require.NoError(t, db.Close())

	response, err := service.AddModelProvider(context.Background(), &rest.AddModelProviderRequest{
		ModelProvider: rest.ModelProviderCreate{Name: "OpenAI"},
	})

	assert.Nil(t, response)
	assert.Equal(t, apperrors.ErrAddModelProviderFailed, err)
}
