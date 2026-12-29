package builtins

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

type MoveFileInput struct {
	Sources     []string `json:"sources" jsonschema_description:"Files or directories to move"`
	Destination string   `json:"destination" jsonschema_description:"Destination path, or a directory to move into"`
}

type MoveFileOutput struct {
	Destination string   `json:"destination"`
	Moved       []string `json:"moved"`
	Count       int      `json:"count"`
}

var MoveFileTool = DefineTool(
	"move_file",
	"Moves or renames files or directories; multiple sources are moved into the destination directory in one call",
	func(ctx context.Context, input *MoveFileInput) (MoveFileOutput, error) {
		sources := make([]string, 0, len(input.Sources))
		for _, source := range input.Sources {
			if trimmed := strings.TrimSpace(source); trimmed != "" {
				sources = append(sources, trimmed)
			}
		}
		if len(sources) == 0 {
			return MoveFileOutput{}, fmt.Errorf("sources cannot be empty")
		}
		if strings.TrimSpace(input.Destination) == "" {
			return MoveFileOutput{}, fmt.Errorf("destination cannot be empty")
		}

		for _, source := range sources {
			if _, err := os.Stat(source); err != nil {
				return MoveFileOutput{}, fmt.Errorf("source does not exist: %s: %w", source, err)
			}
		}

		destInfo, destErr := os.Stat(input.Destination)
		destIsDir := destErr == nil && destInfo.IsDir()
		if len(sources) > 1 && destErr == nil && !destInfo.IsDir() {
			return MoveFileOutput{}, fmt.Errorf("destination is not a directory: %s", input.Destination)
		}

		if _, err := hil.Request(ctx, fmt.Sprintf("Move %s to %s?", strings.Join(sources, ", "), input.Destination)); err != nil {
			return MoveFileOutput{}, err
		}

		if len(sources) > 1 && destErr != nil {
			if err := os.MkdirAll(input.Destination, 0o755); err != nil {
				return MoveFileOutput{}, err
			}
			destIsDir = true
		}

		moved := make([]string, 0, len(sources))
		for _, source := range sources {
			target := input.Destination
			if destIsDir {
				target = filepath.Join(input.Destination, filepath.Base(source))
			}
			if err := os.Rename(source, target); err != nil {
				return MoveFileOutput{}, fmt.Errorf("move %s to %s: %w", source, target, err)
			}
			moved = append(moved, target)
		}

		return MoveFileOutput{
			Destination: input.Destination,
			Moved:       moved,
			Count:       len(moved),
		}, nil
	},
	[]base.ToolCategory{base.FsOrganize},
)
