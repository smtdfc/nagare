package base

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubTool struct {
	name        string
	description string
	argSchema   string
	categories  []ToolCategory
}

func (s *stubTool) GetName() string               { return s.name }
func (s *stubTool) GetDescription() string        { return s.description }
func (s *stubTool) GetArgSchema() string          { return s.argSchema }
func (s *stubTool) GetCategories() []ToolCategory { return s.categories }
func (s *stubTool) Execute(context.Context, string) (string, error) {
	return "{}", nil
}

func TestStubToolImplementsITool(t *testing.T) {
	var _ ITool[any, any] = &stubTool{}

	tool := &stubTool{name: "lookup", description: "find things", argSchema: `{}`, categories: []ToolCategory{System}}
	assert.Equal(t, "lookup", tool.GetName())
	assert.Equal(t, "find things", tool.GetDescription())
	assert.Equal(t, `{}`, tool.GetArgSchema())
	assert.Equal(t, []ToolCategory{System}, tool.GetCategories())

	result, err := tool.Execute(context.Background(), `{}`)
	require.NoError(t, err)
	assert.Equal(t, "{}", result)
}

func TestToolCategoryConstants(t *testing.T) {
	assert.Equal(t, "tool:system", System)
}
