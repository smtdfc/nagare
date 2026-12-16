package services

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/smtdfc/nagare/core/datastore/database"
	"github.com/smtdfc/nagare/core/datastore/database/repositories"
	"github.com/smtdfc/nagare/core/datastore/filesystem"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/modelprovider"
	"github.com/smtdfc/nagare/core/settings"
	"github.com/smtdfc/nagare/core/transport/http/mappers"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
	"github.com/smtdfc/nagare/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func newTestSettingService(t *testing.T) (*SettingService, *bun.DB) {
	t.Helper()
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "settings.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	kvRepo := repositories.NewKVRepository(db)
	providerMgr := modelprovider.NewModelProviderManager(logger.NewLogger(), repositories.NewModelProviderRepository(db))
	manager := settings.NewSettingManager(logger.NewLogger(), kvRepo, providerMgr)
	return NewSettingService(mappers.NewSettingMapper(), manager), db
}

func TestSettingService_GetConversationSettings(t *testing.T) {
	service, _ := newTestSettingService(t)

	response, err := service.GetConversationSettings(context.Background())

	require.NoError(t, err)
	require.NotNil(t, response.ConversationSetting)
	assert.Empty(t, response.ConversationSetting.DefaultChatModel)
	assert.Nil(t, response.ConversationSetting.MaxOutputToken)
}

func TestSettingService_UpdateConversationSettings(t *testing.T) {
	service, _ := newTestSettingService(t)
	model := "gpt-4.1"
	maxTokens := 2048

	response, err := service.UpdateConversationSettings(context.Background(), &rest.UpdateConversationSettingsRequest{
		ConversationSetting: rest.ConversationSettingUpdate{
			DefaultChatModel: &model,
			MaxOutputToken:   &maxTokens,
		},
	})

	require.NoError(t, err)
	assert.Equal(t, model, response.ConversationSetting.DefaultChatModel)
	require.NotNil(t, response.ConversationSetting.MaxOutputToken)
	assert.Equal(t, maxTokens, *response.ConversationSetting.MaxOutputToken)
}

func TestSettingService_UpdateConversationSettings_NilRequest(t *testing.T) {
	service, _ := newTestSettingService(t)

	response, err := service.UpdateConversationSettings(context.Background(), nil)

	assert.Nil(t, response)
	assert.Equal(t, apperrors.ErrBadRequest, err)
}
