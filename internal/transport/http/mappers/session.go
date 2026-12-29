package mappers

import (
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type SessionMapper struct{}

func (m *SessionMapper) ToDto(entity *domains.Session) *rest.Session {
	if entity == nil {
		return nil
	}

	return &rest.Session{
		ID:                entity.ID,
		Title:             entity.Title,
		Type:              rest.SessionType(entity.Type),
		PluginID:          entity.PluginID,
		CurrentModel:      entity.CurrentModel,
		CurrentProviderID: entity.CurrentProviderID,
	}
}

func (m *SessionMapper) ToDtoList(entities []*domains.Session) []*rest.Session {
	if entities == nil {
		return nil
	}

	dtos := make([]*rest.Session, len(entities))
	for i, entity := range entities {
		dtos[i] = m.ToDto(entity)
	}
	return dtos
}

func (m *SessionMapper) ToDomainFromCreateDto(dto *rest.SessionCreate) *domains.Session {
	if dto == nil {
		return nil
	}

	return &domains.Session{
		Title:             dto.Title,
		CurrentModel:      dto.CurrentModel,
		CurrentProviderID: dto.CurrentProviderID,
	}
}

func (m *SessionMapper) ToDomainFromUpdateDto(dto *rest.SessionUpdate) *domains.Session {
	if dto == nil {
		return nil
	}

	return &domains.Session{
		Title:             dto.Title,
		CurrentModel:      dto.CurrentModel,
		CurrentProviderID: dto.CurrentProviderID,
	}
}

// @Injectable
func NewSessionMapper() *SessionMapper {
	return &SessionMapper{}
}
