package builtins

import (
	"context"
	"os"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type GetDirectoriesInput struct{}

type GetDirectoriesOutput struct {
	WorkingDirectory string                 `json:"working_directory"`
	Directories      system.UserDirectories `json:"directories"`
}

var GetDirectoriesTool = DefineTool(
	"get_directories",
	"Returns the current working directory and common user directories such as home, downloads, desktop, documents, temp, config, and cache",
	func(_ context.Context, _ *GetDirectoriesInput) (GetDirectoriesOutput, error) {
		workingDirectory, err := os.Getwd()
		if err != nil {
			return GetDirectoriesOutput{}, err
		}

		directories, err := system.GetUserDirectories()
		if err != nil {
			return GetDirectoriesOutput{}, err
		}

		return GetDirectoriesOutput{
			WorkingDirectory: workingDirectory,
			Directories:      directories,
		}, nil
	},
	[]base.ToolCategory{base.FsRead},
)
