package mappers

import (
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestModelProviderMapper_ToDto(t *testing.T) {
	mapper := NewModelProviderMapper()
	entity := &domains.ModelProvider{
		ID:         "provider-1",
		Name:       "OpenAI",
		BaseURL:    "https://api.openai.com/v1",
		APIKey:     "secret",
		Compatible: domains.OpenAI,
	}

	got := mapper.ToDto(entity)

	require.NotNil(t, got)
	assert.Equal(t, entity.ID, got.ID)
	assert.Equal(t, entity.Name, got.Name)
	assert.Equal(t, entity.BaseURL, got.BaseURL)
	assert.Equal(t, rest.ModelProviderCompatibleOpenAI, got.Compatible)
}

func TestModelProviderMapper_ToDto_Nil(t *testing.T) {
	assert.Nil(t, NewModelProviderMapper().ToDto(nil))
}

func TestModelProviderMapper_ToDomainFromCreateDto(t *testing.T) {
	mapper := NewModelProviderMapper()
	dto := &rest.ModelProviderCreate{
		Name:       "OpenAI",
		BaseURL:    "https://api.openai.com/v1",
		Compatible: rest.ModelProviderCompatibleOpenAI,
		APIKey:     "secret",
	}

	got := mapper.ToDomainFromCreateDto(dto)

	require.NotNil(t, got)
	assert.Equal(t, dto.Name, got.Name)
	assert.Equal(t, dto.BaseURL, got.BaseURL)
	assert.Equal(t, domains.OpenAI, got.Compatible)
	assert.Equal(t, dto.APIKey, got.APIKey)
}

func TestModelProviderMapper_ToDomainFromCreateDto_Nil(t *testing.T) {
	assert.Nil(t, NewModelProviderMapper().ToDomainFromCreateDto(nil))
}
