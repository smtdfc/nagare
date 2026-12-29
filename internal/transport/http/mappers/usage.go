package mappers

import (
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type UsageMapper struct{}

func (m *UsageMapper) ToDto(entity *domains.TokenUsageAggregate) *rest.UsageAggregate {
	if entity == nil {
		return nil
	}

	return &rest.UsageAggregate{
		Key:              entity.Key,
		SessionID:        entity.SessionID,
		SessionTitle:     entity.SessionTitle,
		ProviderID:       entity.ProviderID,
		ProviderName:     entity.ProviderName,
		Model:            entity.Model,
		Kind:             entity.Kind,
		InputTokens:      entity.InputTokens,
		CachedTokens:     entity.CachedTokens,
		CacheWriteTokens: entity.CacheWriteTokens,
		OutputTokens:     entity.OutputTokens,
		ReasoningTokens:  entity.ReasoningTokens,
		TotalTokens:      entity.TotalTokens,
		Responses:        entity.Responses,
	}
}

func (m *UsageMapper) ToDtoList(entities []*domains.TokenUsageAggregate) []*rest.UsageAggregate {
	result := make([]*rest.UsageAggregate, len(entities))
	for i, entity := range entities {
		result[i] = m.ToDto(entity)
	}

	return result
}

func (m *UsageMapper) ToSessionDto(entity *domains.SessionUsage) *rest.SessionUsageResponse {
	if entity == nil {
		return nil
	}

	return &rest.SessionUsageResponse{
		SessionID:        entity.SessionID,
		InputTokens:      entity.InputTokens,
		CachedTokens:     entity.CachedTokens,
		CacheWriteTokens: entity.CacheWriteTokens,
		OutputTokens:     entity.OutputTokens,
		ReasoningTokens:  entity.ReasoningTokens,
		TotalTokens:      entity.TotalTokens,
		Responses:        entity.Responses,
		Breakdown:        m.ToDtoList(entity.Breakdown),
	}
}

// @Injectable
func NewUsageMapper() *UsageMapper {
	return &UsageMapper{}
}
