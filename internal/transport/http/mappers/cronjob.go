package mappers

import (
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type CronJobMapper struct{}

func (m *CronJobMapper) ToDto(entity *domains.CronJob) *rest.CronJob {
	if entity == nil {
		return nil
	}

	return &rest.CronJob{
		ID:          entity.ID,
		Name:        entity.Name,
		SessionID:   entity.SessionID,
		Prompt:      entity.Prompt,
		CronExpr:    entity.CronExpr,
		Status:      string(entity.Status()),
		NextRunTime: entity.NextRunTime,
		LastRunTime: entity.LastRunTime,
	}
}

func (m *CronJobMapper) ToDtoList(entities []*domains.CronJob) []*rest.CronJob {
	result := make([]*rest.CronJob, len(entities))
	for i, entity := range entities {
		result[i] = m.ToDto(entity)
	}

	return result
}

// @Injectable
func NewCronJobMapper() *CronJobMapper {
	return &CronJobMapper{}
}
