package builtins

import (
	"context"
	"os"

	"github.com/smtdfc/nagare/core/tool/base"
)

type CreateDirectoryInput struct {
	Path string `json:"path" jsonschema_description:"Directory to create, including any missing parents"`
}

type CreateDirectoryOutput struct {
	Path string `json:"path"`
}

var CreateDirectoryTool = DefineTool(
	"create_directory",
	"Creates a directory and its parents",
	func(_ context.Context, input *CreateDirectoryInput) (CreateDirectoryOutput, error) {
		if err := os.MkdirAll(input.Path, 0755); err != nil {
			return CreateDirectoryOutput{}, err
		}
		return CreateDirectoryOutput{Path: input.Path}, nil
	},
	[]base.ToolCategory{base.FsOrganize},
)
