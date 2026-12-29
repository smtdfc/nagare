package tool

import (
	"context"
	"errors"

	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/internal/tool/builtins"
)

const ExecuteToolName = "execute_tool"

type ExecuteToolInput struct {
	Name      string `json:"name" jsonschema_description:"Tool to execute, as returned by search_tool"`
	Arguments string `json:"arguments" jsonschema_description:"JSON encoded argument object for the target tool"`
}

type ExecuteToolOutput struct {
	Result string `json:"result"`
}

var executeTool = builtins.DefineTool(
	ExecuteToolName,
	"Executes a discovered tool by name. Fallback only; call tools directly when they are in the function list.",
	func(ctx context.Context, input *ExecuteToolInput) (ExecuteToolOutput, error) {
		if input.Name == "" {
			return ExecuteToolOutput{}, apperrors.ErrToolNotFound
		}
		if input.Name == ExecuteToolName {
			return ExecuteToolOutput{}, errors.New("tool: cannot execute execute_tool recursively")
		}

		tool := toolRegistry.FindByName(input.Name)
		if tool == nil {
			return ExecuteToolOutput{}, apperrors.ErrToolNotFound
		}

		arguments := input.Arguments
		if arguments == "" {
			arguments = "{}"
		}

		result, err := tool.Execute(ctx, arguments)
		if err != nil {
			return ExecuteToolOutput{}, err
		}

		return ExecuteToolOutput{Result: result}, nil
	},
	[]base.ToolCategory{base.System},
)
