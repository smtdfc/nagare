package mappers

import (
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type ChannelMapper struct{}

func (m *ChannelMapper) ToDto(entity *domains.Channel) *rest.Channel {
	if entity == nil {
		return nil
	}

	return &rest.Channel{
		ID:                entity.ID,
		SessionID:         entity.SessionID,
		SessionTitle:      entity.SessionTitle,
		PluginID:          entity.PluginID,
		ExternalID:        entity.ExternalID,
		IsActive:          entity.IsActive,
		AllowMessages:     entity.AllowMessages,
		CurrentProviderID: entity.CurrentProviderID,
		CurrentModel:      entity.CurrentModel,
		PluginName:        entity.PluginName,
	}
}

func (m *ChannelMapper) ToDtoList(entities []*domains.Channel) []*rest.Channel {
	result := make([]*rest.Channel, len(entities))
	for i, entity := range entities {
		result[i] = m.ToDto(entity)
	}

	return result
}

// @Injectable
func NewChannelMapper() *ChannelMapper {
	return &ChannelMapper{}
}
