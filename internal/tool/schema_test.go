package tool

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEveryToolArgumentHasDescription(t *testing.T) {
	for _, registered := range toolRegistry.GetToolList() {
		name := registered.GetName()
		var schema struct {
			Properties map[string]struct {
				Description string `json:"description"`
			} `json:"properties"`
		}
		require.NoError(t, json.Unmarshal([]byte(registered.GetArgSchema()), &schema), "tool %s has an unparsable argument schema", name)

		for property, definition := range schema.Properties {
			assert.NotEmpty(t, definition.Description, "tool %s argument %s is missing a description", name, property)
		}
	}
}

func TestRoutingToolsExposeCategories(t *testing.T) {
	categories := toolRegistry.AvailableCategories()
	assert.NotEmpty(t, categories)
	for _, category := range categories {
		assert.NotEmpty(t, toolRegistry.Search([]string{category}), "category %s has no routeable tools", category)
	}
}
