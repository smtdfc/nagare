package builtins

import (
	"context"
	"errors"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type echoInput struct {
	Word string `json:"word"`
}

func TestDefineTool_ImplementsITool(t *testing.T) {
	tool := DefineTool[echoInput, string](
		"echo",
		"echoes a word",
		func(_ context.Context, input *echoInput) (string, error) {
			return input.Word, nil
		},
		[]base.ToolCategory{base.System},
	)
	var _ base.ITool[any, any] = tool // only type-compatible when I, O both any; keep concrete check instead
	require.NotNil(t, tool)

	concrete := DefineTool[echoInput, string](
		"echo",
		"echoes a word",
		func(_ context.Context, input *echoInput) (string, error) {
			return input.Word, nil
		},
		[]base.ToolCategory{base.System},
	)
	require.NotNil(t, concrete)
	assert.Equal(t, "echo", concrete.GetName())
	assert.Equal(t, "echoes a word", concrete.GetDescription())
	assert.Equal(t, []base.ToolCategory{base.System}, concrete.GetCategories())
}

func TestDefineTool_ArgSchemaIsValidJSON(t *testing.T) {
	tool := DefineTool[echoInput, string](
		"echo",
		"echoes a word",
		func(_ context.Context, _ *echoInput) (string, error) { return "", nil },
		nil,
	)

	schema := tool.GetArgSchema()
	assert.Contains(t, schema, "word")
}

func TestBaseBuiltInTool_Execute_RoundTripsCallback(t *testing.T) {
	tool := DefineTool[echoInput, string](
		"echo",
		"echoes a word",
		func(_ context.Context, input *echoInput) (string, error) {
			return "got:" + input.Word, nil
		},
		nil,
	)

	out, err := tool.Execute(context.Background(), `{"word":"hi"}`)
	require.NoError(t, err)
	assert.JSONEq(t, `"got:hi"`, out)
}

func TestBaseBuiltInTool_Execute_InvalidArgsReturnsEmptyJSON(t *testing.T) {
	tool := DefineTool[echoInput, string](
		"echo",
		"echoes a word",
		func(_ context.Context, _ *echoInput) (string, error) { return "ok", nil },
		nil,
	)

	out, err := tool.Execute(context.Background(), `not-json`)
	require.Error(t, err)
	assert.Equal(t, "{}", out)
}

func TestBaseBuiltInTool_Execute_CallbackErrorPropagates(t *testing.T) {
	tool := DefineTool[echoInput, string](
		"echo",
		"echoes a word",
		func(_ context.Context, _ *echoInput) (string, error) {
			return "", errors.New("boom")
		},
		nil,
	)

	out, err := tool.Execute(context.Background(), `{"word":"hi"}`)
	require.Error(t, err)
	assert.Equal(t, "boom", err.Error())
	assert.Equal(t, "{}", out)
}
