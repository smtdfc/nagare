package builtins

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

type WriteFileInput struct {
	Path    string `json:"path" jsonschema_description:"File to write, missing parents are created"`
	Content string `json:"content" jsonschema_description:"Full file content to store"`
}

type WriteFileOutput struct {
	Path  string `json:"path"`
	Bytes int    `json:"bytes"`
}

var WriteFileTool = DefineTool(
	"write_file",
	"Writes content to a file",
	func(ctx context.Context, input *WriteFileInput) (WriteFileOutput, error) {
		if _, err := hil.Request(ctx, fmt.Sprintf("Write file %s?", input.Path)); err != nil {
			return WriteFileOutput{}, err
		}

		if err := os.MkdirAll(filepath.Dir(input.Path), 0755); err != nil {
			return WriteFileOutput{}, err
		}

		data := []byte(input.Content)
		if err := os.WriteFile(input.Path, data, 0644); err != nil {
			return WriteFileOutput{}, err
		}

		return WriteFileOutput{Path: input.Path, Bytes: len(data)}, nil
	},
	[]base.ToolCategory{base.FsWrite},
)
