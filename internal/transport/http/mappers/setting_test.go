package mappers

import (
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSettingMapper_ToDto(t *testing.T) {
	mapper := NewSettingMapper()
	maxTokens := 4096
	entity := &domains.ConversationSetting{
		DefaultChatModel:         "gpt-4",
		DefaultChatModelProvider: "provider-1",
		MaxOutputToken:           &maxTokens,
		SummaryModel:             "gpt-4o-mini",
		SummaryModelProvider:     "provider-2",
	}

	got := mapper.ToDto(entity)

	require.NotNil(t, got)
	assert.Equal(t, entity.DefaultChatModel, got.DefaultChatModel)
	assert.Equal(t, entity.DefaultChatModelProvider, got.DefaultChatModelProvider)
	require.NotNil(t, got.MaxOutputToken)
	assert.Equal(t, maxTokens, *got.MaxOutputToken)
	assert.Equal(t, entity.SummaryModel, got.SummaryModel)
	assert.Equal(t, entity.SummaryModelProvider, got.SummaryModelProvider)
	assert.Nil(t, mapper.ToDto(nil))
}

func TestSettingMapper_ToUpdateDomain_PreservesPatchNil(t *testing.T) {
	mapper := NewSettingMapper()
	model := "gpt-4"
	maxTokens := 1000
	dto := &rest.ConversationSettingUpdate{DefaultChatModel: &model, MaxOutputToken: &maxTokens}

	got := mapper.ToUpdateDomain(dto)

	require.NotNil(t, got)
	assert.Same(t, dto.DefaultChatModel, got.DefaultChatModel)
	assert.Nil(t, got.DefaultChatModelProvider)
	assert.Same(t, dto.MaxOutputToken, got.MaxOutputToken)
	assert.Nil(t, got.SummaryModel)
	assert.Nil(t, got.SummaryModelProvider)
	assert.Nil(t, mapper.ToUpdateDomain(nil))
}
