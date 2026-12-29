package builtins

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type TrashInput struct {
	Paths []string `json:"paths" jsonschema_description:"Files or directories to move into the system trash"`
}

type TrashOutput struct {
	Trashed []string `json:"trashed"`
	Targets []string `json:"targets"`
	Count   int      `json:"count"`
}

var TrashTool = DefineTool(
	"trash",
	"Moves files or directories into the operating system trash instead of deleting them",
	func(ctx context.Context, input *TrashInput) (TrashOutput, error) {
		paths := make([]string, 0, len(input.Paths))
		for _, path := range input.Paths {
			if trimmed := strings.TrimSpace(path); trimmed != "" {
				paths = append(paths, trimmed)
			}
		}
		if len(paths) == 0 {
			return TrashOutput{}, fmt.Errorf("paths cannot be empty")
		}

		for _, path := range paths {
			if _, err := os.Stat(path); err != nil {
				return TrashOutput{}, fmt.Errorf("path does not exist: %s: %w", path, err)
			}
		}

		if _, err := hil.Request(ctx, fmt.Sprintf("Move %s to the trash?", strings.Join(paths, ", "))); err != nil {
			return TrashOutput{}, err
		}

		targets := make([]string, 0, len(paths))
		for _, path := range paths {
			target, err := system.TrashMove(path)
			if err != nil {
				return TrashOutput{}, fmt.Errorf("trash %s: %w", path, err)
			}
			targets = append(targets, target)
		}

		return TrashOutput{Trashed: paths, Targets: targets, Count: len(paths)}, nil
	},
	[]base.ToolCategory{base.FsOrganize},
)
