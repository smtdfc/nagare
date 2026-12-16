package mappers

import (
	"github.com/smtdfc/nagare/core/domains"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
)

type PluginMapper struct{}

func (m *PluginMapper) ToDto(entity *domains.Plugin) *rest.Plugin {
	if entity == nil {
		return nil
	}

	features := make([]string, len(entity.Features))
	for i, feature := range entity.Features {
		features[i] = feature.ToString()
	}

	return &rest.Plugin{
		ID:              entity.ID,
		PackageName:     entity.PackageName,
		Name:            entity.Name,
		Author:          entity.Author,
		Features:        features,
		Version:         entity.Version,
		SignatureStatus: entity.SignatureStatus,
		LastStatus:      entity.LastStatus,
		IsActive:        entity.IsActive,
	}
}

func (m *PluginMapper) ToDtoList(entities []*domains.Plugin) []*rest.Plugin {
	result := make([]*rest.Plugin, len(entities))
	for i, entity := range entities {
		result[i] = m.ToDto(entity)
	}

	return result
}

// @Injectable
func NewPluginMapper() *PluginMapper {
	return &PluginMapper{}
}
