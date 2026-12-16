package builtins

import (
	"context"
	"os"

	"github.com/smtdfc/nagare/core/tool/base"
)

type GetEnvInput struct {
	Name string `json:"name" jsonschema_description:"Environment variable to read"`
}

type GetEnvOutput struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

var GetEnvTool = DefineTool(
	"get_env",
	"Reads an environment variable",
	func(_ context.Context, input *GetEnvInput) (GetEnvOutput, error) {
		return GetEnvOutput{
			Name:  input.Name,
			Value: os.Getenv(input.Name),
		}, nil
	},
	[]base.ToolCategory{base.Environment},
)
