package mappers

import (
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type SettingMapper struct{}

func (m *SettingMapper) ToDto(entity *domains.ConversationSetting) *rest.ConversationSetting {
	if entity == nil {
		return nil
	}

	return &rest.ConversationSetting{
		DefaultChatModel:         entity.DefaultChatModel,
		DefaultChatModelProvider: entity.DefaultChatModelProvider,
		MaxOutputToken:           entity.MaxOutputToken,
		SummaryModel:             entity.SummaryModel,
		SummaryModelProvider:     entity.SummaryModelProvider,
	}
}

func (m *SettingMapper) ToUpdateDomain(dto *rest.ConversationSettingUpdate) *domains.ConversationSettingUpdate {
	if dto == nil {
		return nil
	}

	return &domains.ConversationSettingUpdate{
		DefaultChatModel:         dto.DefaultChatModel,
		DefaultChatModelProvider: dto.DefaultChatModelProvider,
		MaxOutputToken:           dto.MaxOutputToken,
		SummaryModel:             dto.SummaryModel,
		SummaryModelProvider:     dto.SummaryModelProvider,
	}
}

// @Injectable
func NewSettingMapper() *SettingMapper {
	return &SettingMapper{}
}
