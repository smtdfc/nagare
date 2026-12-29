package mappers

import (
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type NotificationMapper struct{}

func (m *NotificationMapper) ToDto(entity *domains.Notification) *rest.Notification {
	if entity == nil {
		return nil
	}

	return &rest.Notification{
		ID:        entity.ID,
		Type:      entity.Type,
		Title:     entity.Title,
		Body:      entity.Body,
		Level:     entity.Level,
		Sender:    entity.Sender,
		IsRead:    entity.IsRead,
		CreatedAt: entity.CreatedAt,
	}
}

func (m *NotificationMapper) ToDtoList(entities []*domains.Notification) []*rest.Notification {
	result := make([]*rest.Notification, len(entities))
	for i, entity := range entities {
		result[i] = m.ToDto(entity)
	}

	return result
}

// @Injectable
func NewNotificationMapper() *NotificationMapper {
	return &NotificationMapper{}
}
