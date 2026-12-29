package services

import (
	"context"

	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/settings"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type SettingService struct {
	settingMapper *mappers.SettingMapper
	settingMgr    *settings.SettingManager
}

func (m *SettingService) GetConversationSettings(ctx context.Context) (*rest.GetConversationSettingsResponse, error) {
	data, err := m.settingMgr.GetConversationSetting(ctx)
	if err != nil {
		return nil, err
	}

	return &rest.GetConversationSettingsResponse{
		ConversationSetting: m.settingMapper.ToDto(data),
	}, nil
}

func (m *SettingService) UpdateConversationSettings(
	ctx context.Context,
	request *rest.UpdateConversationSettingsRequest,
) (*rest.UpdateConversationSettingsResponse, error) {
	if request == nil {
		return nil, apperrors.ErrBadRequest
	}

	patch := m.settingMapper.ToUpdateDomain(&request.ConversationSetting)
	data, err := m.settingMgr.UpdateConversationSetting(ctx, patch)
	if err != nil {
		return nil, err
	}

	return &rest.UpdateConversationSettingsResponse{
		ConversationSetting: m.settingMapper.ToDto(data),
	}, nil
}

// @Injectable
func NewSettingService(settingMapper *mappers.SettingMapper, settingMgr *settings.SettingManager) *SettingService {
	return &SettingService{
		settingMapper: settingMapper,
		settingMgr:    settingMgr,
	}
}
