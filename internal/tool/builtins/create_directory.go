package builtins

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

type CreateDirectoryInput struct {
	Paths []string `json:"paths" jsonschema_description:"Directories to create, including any missing parents"`
}

type CreateDirectoryOutput struct {
	Created []string `json:"created"`
	Count   int      `json:"count"`
}

var CreateDirectoryTool = DefineTool(
	"create_directory",
	"Creates directories and their parents",
	func(_ context.Context, input *CreateDirectoryInput) (CreateDirectoryOutput, error) {
		paths := make([]string, 0, len(input.Paths))
		for _, path := range input.Paths {
			if trimmed := strings.TrimSpace(path); trimmed != "" {
				paths = append(paths, trimmed)
			}
		}
		if len(paths) == 0 {
			return CreateDirectoryOutput{}, fmt.Errorf("paths cannot be empty")
		}

		for _, path := range paths {
			if err := os.MkdirAll(path, 0o755); err != nil {
				return CreateDirectoryOutput{}, err
			}
		}

		return CreateDirectoryOutput{Created: paths, Count: len(paths)}, nil
	},
	[]base.ToolCategory{base.FsOrganize},
)
