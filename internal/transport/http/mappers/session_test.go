package mappers

import (
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionMapper_ToDto(t *testing.T) {
	mapper := NewSessionMapper()
	entity := &domains.Session{ID: "1", Title: "Chat", Type: domains.PluginSession, PluginID: "plugin-1", CurrentModel: "gpt-4", CurrentProviderID: "provider-1"}

	got := mapper.ToDto(entity)

	require.NotNil(t, got)
	assert.Equal(t, "1", got.ID)
	assert.Equal(t, "Chat", got.Title)
	assert.Equal(t, rest.SessionTypePlugin, got.Type)
	assert.Equal(t, "plugin-1", got.PluginID)
	assert.Equal(t, "gpt-4", got.CurrentModel)
	assert.Equal(t, "provider-1", got.CurrentProviderID)
}

func TestSessionMapper_Nil(t *testing.T) {
	mapper := NewSessionMapper()
	assert.Nil(t, mapper.ToDto(nil))
	assert.Nil(t, mapper.ToDtoList(nil))
	assert.Nil(t, mapper.ToDomainFromCreateDto(nil))
	assert.Nil(t, mapper.ToDomainFromUpdateDto(nil))
}

func TestSessionMapper_ListAndCreateUpdate(t *testing.T) {
	mapper := NewSessionMapper()
	listed := mapper.ToDtoList([]*domains.Session{{ID: "1", Title: "One", Type: domains.UserSession}})
	require.Len(t, listed, 1)
	assert.Equal(t, "1", listed[0].ID)

	created := mapper.ToDomainFromCreateDto(&rest.SessionCreate{Title: "Chat", CurrentModel: "gpt-4", CurrentProviderID: "provider-1"})
	require.NotNil(t, created)
	assert.Equal(t, "Chat", created.Title)
	assert.Equal(t, "gpt-4", created.CurrentModel)
	assert.Equal(t, "provider-1", created.CurrentProviderID)

	updated := mapper.ToDomainFromUpdateDto(&rest.SessionUpdate{Title: "Renamed", CurrentModel: "gpt-4o", CurrentProviderID: "provider-2"})
	require.NotNil(t, updated)
	assert.Equal(t, "Renamed", updated.Title)
	assert.Equal(t, "gpt-4o", updated.CurrentModel)
	assert.Equal(t, "provider-2", updated.CurrentProviderID)
}
