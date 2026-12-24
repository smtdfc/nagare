package prompt

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPromptTemplate_Builds(t *testing.T) {
	tmpl, err := NewPromptTemplate("t", "hello {{.Name}}")
	require.NoError(t, err)

	out, err := tmpl.Build(struct{ Name string }{"world"})
	require.NoError(t, err)
	assert.Equal(t, "hello world", out)
}

func TestNewPromptTemplate_InvalidSyntax(t *testing.T) {
	_, err := NewPromptTemplate("t", "{{.Name")
	require.Error(t, err)
}

func TestMustNewPromptTemplate_PanicsOnInvalid(t *testing.T) {
	assert.Panics(t, func() {
		MustNewPromptTemplate("t", "{{.Name")
	})
}

func TestMustNewPromptTemplate_Valid(t *testing.T) {
	tmpl := MustNewPromptTemplate("t", "x")
	out, err := tmpl.Build(struct{}{})
	require.NoError(t, err)
	assert.Equal(t, "x", out)
}

func TestBuildSystemPrompt_InjectsToolCategories(t *testing.T) {
	out, err := BuildSystemPrompt("- tool:fs-read\n- tool:shell")
	require.NoError(t, err)

	assert.Contains(t, out, "You are Nagare")
	assert.Contains(t, out, "tool:fs-read")
	assert.Contains(t, out, "tool:shell")
	// PluginPrompts is always empty in the current implementation.
	assert.NotContains(t, out, "{{.PluginPrompts}}")
}

func TestBuildSystemPrompt_EmptyCategories(t *testing.T) {
	out, err := BuildSystemPrompt("")
	require.NoError(t, err)
	assert.Contains(t, out, "## Available categories")
}

func TestTemplate_Build_InvalidDataShape(t *testing.T) {
	tmpl := MustNewPromptTemplate("t", "{{.Missing}}")

	// An unknown field on a struct type yields an error from Execute.
	out, err := tmpl.Build(struct{}{})
	assert.Error(t, err)
	assert.Empty(t, out)
}

func TestBuildSystemPrompt_InjectsPluginPrompts(t *testing.T) {
	ClearAllPluginSystemPrompts()
	t.Cleanup(ClearAllPluginSystemPrompts)

	SetPluginSystemPrompt("plugin-1", "Always answer in haiku.")
	out, err := BuildSystemPrompt("")
	require.NoError(t, err)

	assert.Contains(t, out, "Always answer in haiku.")
}

func TestBuildSystemPrompt_DefaultsToExecuteToolMode(t *testing.T) {
	out, err := BuildSystemPrompt("- tool:weather")
	require.NoError(t, err)

	assert.Contains(t, out, "Your function list is FIXED")
	assert.Contains(t, out, "input_schema")
	assert.Contains(t, out, "## Calling discovered tools: execute_tool")
	assert.NotContains(t, out, "## Fallback: execute_tool")
}

func TestBuildSystemPromptWithPromotion_EnablesLegacyMode(t *testing.T) {
	out, err := BuildSystemPromptWithPromotion("- tool:weather", true)
	require.NoError(t, err)

	assert.Contains(t, out, "GROWS as you discover tools")
	assert.Contains(t, out, "## Fallback: execute_tool")
	assert.NotContains(t, out, "Your function list is FIXED")
}
