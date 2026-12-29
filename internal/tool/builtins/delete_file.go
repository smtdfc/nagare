package builtins

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

type DeleteFileInput struct {
	Paths []string `json:"paths" jsonschema_description:"Files to delete"`
}

type DeleteFileOutput struct {
	Deleted []string `json:"deleted"`
	Count   int      `json:"count"`
}

var DeleteFileTool = DefineTool(
	"delete_file",
	"Deletes files",
	func(ctx context.Context, input *DeleteFileInput) (DeleteFileOutput, error) {
		paths := make([]string, 0, len(input.Paths))
		for _, path := range input.Paths {
			if trimmed := strings.TrimSpace(path); trimmed != "" {
				paths = append(paths, trimmed)
			}
		}
		if len(paths) == 0 {
			return DeleteFileOutput{}, fmt.Errorf("paths cannot be empty")
		}

		for _, path := range paths {
			if _, err := os.Stat(path); err != nil {
				return DeleteFileOutput{}, fmt.Errorf("path does not exist: %s: %w", path, err)
			}
		}

		prompt := fmt.Sprintf("Delete %s?", strings.Join(paths, ", "))
		if len(paths) == 1 {
			prompt = fmt.Sprintf("Delete file %s?", paths[0])
		}
		if _, err := hil.Request(ctx, prompt); err != nil {
			return DeleteFileOutput{}, err
		}

		deleted := make([]string, 0, len(paths))
		for _, path := range paths {
			if err := os.Remove(path); err != nil {
				return DeleteFileOutput{}, err
			}
			deleted = append(deleted, path)
		}

		return DeleteFileOutput{Deleted: deleted, Count: len(deleted)}, nil
	},
	[]base.ToolCategory{base.FsOrganize},
)
