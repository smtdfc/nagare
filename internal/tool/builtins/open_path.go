package builtins

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/pkgs/system"
)

type OpenPathInput struct {
	Path string `json:"path" jsonschema_description:"File or directory to open with its default application"`
}

type OpenPathOutput struct {
	Path string `json:"path"`
}

var OpenPathTool = DefineTool(
	"open_path",
	"Opens a file or directory with its default application",
	func(ctx context.Context, input *OpenPathInput) (OpenPathOutput, error) {
		path := strings.TrimSpace(input.Path)
		if path == "" {
			return OpenPathOutput{}, fmt.Errorf("path cannot be empty")
		}

		if _, err := hil.Request(ctx, fmt.Sprintf("Open path %s?", path)); err != nil {
			return OpenPathOutput{}, err
		}

		if _, err := os.Stat(path); err != nil {
			return OpenPathOutput{}, err
		}

		if err := system.OpenPathWithDefaultApp(path); err != nil {
			return OpenPathOutput{}, err
		}

		return OpenPathOutput{Path: path}, nil
	},
	[]base.ToolCategory{base.System},
)
