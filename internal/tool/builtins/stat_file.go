package builtins

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type StatFileInput struct {
	Path string `json:"path" jsonschema_description:"File or directory to inspect"`
}

type StatFileOutput struct {
	Path       string    `json:"path"`
	Name       string    `json:"name"`
	Size       int64     `json:"size"`
	IsDir      bool      `json:"is_dir"`
	Mode       string    `json:"mode"`
	ModifiedAt time.Time `json:"modified_at"`
	Exists     bool      `json:"exists"`
}

var StatFileTool = DefineTool(
	"stat_file",
	"Gets metadata of a file or directory: size, type, permissions and modification time",
	func(_ context.Context, input *StatFileInput) (StatFileOutput, error) {
		if input.Path == "" {
			return StatFileOutput{}, fmt.Errorf("path cannot be empty")
		}

		path, err := system.ResolveFilePath(input.Path)
		if err != nil {
			return StatFileOutput{}, err
		}

		info, err := os.Stat(path)
		if os.IsNotExist(err) {
			return StatFileOutput{Path: path, Exists: false}, nil
		}
		if err != nil {
			return StatFileOutput{}, fmt.Errorf("failed to stat path: %w", err)
		}

		return StatFileOutput{
			Path:       path,
			Name:       info.Name(),
			Size:       info.Size(),
			IsDir:      info.IsDir(),
			Mode:       info.Mode().String(),
			ModifiedAt: info.ModTime(),
			Exists:     true,
		}, nil
	},
	[]base.ToolCategory{base.FsRead},
)
