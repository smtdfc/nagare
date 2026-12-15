package builtins

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/smtdfc/nagare/core/hil"
	"github.com/smtdfc/nagare/core/tool/base"
)

type MoveFileInput struct {
	Source      string   `json:"source,omitempty" jsonschema_description:"Single file or directory to move or rename"`
	Sources     []string `json:"sources,omitempty" jsonschema_description:"Multiple files or directories to move into the destination directory"`
	Destination string   `json:"destination" jsonschema_description:"Destination path, or a directory to move into"`
}

type MoveFileOutput struct {
	Source      string   `json:"source"`
	Destination string   `json:"destination"`
	Moved       []string `json:"moved"`
	Count       int      `json:"count"`
}

var MoveFileTool = DefineTool(
	"move_file",
	"Moves or renames a file or directory; pass sources to move several paths into a destination directory in one call",
	func(ctx context.Context, input *MoveFileInput) (MoveFileOutput, error) {
		sources := make([]string, 0, len(input.Sources)+1)
		for _, source := range input.Sources {
			if trimmed := strings.TrimSpace(source); trimmed != "" {
				sources = append(sources, trimmed)
			}
		}
		if len(sources) == 0 && strings.TrimSpace(input.Source) != "" {
			sources = []string{strings.TrimSpace(input.Source)}
		}
		if len(sources) == 0 || strings.TrimSpace(input.Destination) == "" {
			return MoveFileOutput{}, fmt.Errorf("at least one source and a destination are required")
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
			Source:      sources[0],
			Destination: input.Destination,
			Moved:       moved,
			Count:       len(moved),
		}, nil
	},
	[]base.ToolCategory{base.FsOrganize},
)
