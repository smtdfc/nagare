package mappers

import (
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type ModelProviderMapper struct{}

func (m *ModelProviderMapper) ToDto(entity *domains.ModelProvider) *rest.ModelProvider {
	if entity == nil {
		return nil
	}

	models := entity.Models
	if models == nil {
		models = []string{}
	}
	return &rest.ModelProvider{
		ID:         entity.ID,
		Name:       entity.Name,
		BaseURL:    entity.BaseURL,
		Compatible: rest.ModelProviderCompatible(entity.Compatible),
		Models:     models,
	}
}

func (m *ModelProviderMapper) ToDtoList(entities []*domains.ModelProvider) []*rest.ModelProvider {
	if entities == nil {
		return nil
	}

	dtos := make([]*rest.ModelProvider, len(entities))
	for i, entity := range entities {
		dtos[i] = m.ToDto(entity)
	}
	return dtos
}

func (m *ModelProviderMapper) ToDomainFromCreateDto(dto *rest.ModelProviderCreate) *domains.ModelProvider {
	if dto == nil {
		return nil
	}

	return &domains.ModelProvider{
		Name:       dto.Name,
		BaseURL:    dto.BaseURL,
		Compatible: domains.ModelProviderCompatible(dto.Compatible),
		APIKey:     dto.APIKey,
		Models:     dto.Models,
	}
}

func (m *ModelProviderMapper) ToDomainFromUpdateDto(dto *rest.ModelProviderUpdate) *domains.ModelProvider {
	if dto == nil {
		return nil
	}

	return &domains.ModelProvider{
		Name:       dto.Name,
		BaseURL:    dto.BaseURL,
		Compatible: domains.ModelProviderCompatible(dto.Compatible),
		APIKey:     dto.APIKey,
		Models:     dto.Models,
	}
}

// @Injectable
func NewModelProviderMapper() *ModelProviderMapper {
	return &ModelProviderMapper{}
}
