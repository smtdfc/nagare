package mappers

import (
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type ResourceMapper struct{}

func (m *ResourceMapper) ToDto(entity *domains.Resource) *rest.Resource {
	if entity == nil {
		return nil
	}

	return &rest.Resource{
		ID:           entity.ID,
		Kind:         rest.ResourceKind(entity.Kind),
		Origin:       entity.Origin,
		OriginalName: entity.OriginalName,
		MimeType:     entity.MimeType,
		SizeBytes:    entity.SizeBytes,
		Width:        entity.Width,
		Height:       entity.Height,
		URL:          "/api/v1/resources/" + entity.ID + "/content",
		CreatedAt:    entity.CreatedAt,
	}
}

// @Injectable
func NewResourceMapper() *ResourceMapper {
	return &ResourceMapper{}
}
