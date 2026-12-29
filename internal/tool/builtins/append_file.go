package builtins

import (
	"context"
	"fmt"
	"os"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type AppendFileInput struct {
	Path    string `json:"path" jsonschema_description:"File to append to, created when missing"`
	Content string `json:"content" jsonschema_description:"Text to append at the end of the file"`
}

type AppendFileOutput struct {
	Path  string `json:"path"`
	Bytes int    `json:"bytes"`
}

var AppendFileTool = DefineTool(
	"append_file",
	"Appends text to the end of a file, creating it when missing",
	func(ctx context.Context, input *AppendFileInput) (AppendFileOutput, error) {
		if input.Path == "" {
			return AppendFileOutput{}, fmt.Errorf("path cannot be empty")
		}
		if len(input.Content) > system.MaxFileToolBytes {
			return AppendFileOutput{}, fmt.Errorf("content exceeds %d byte limit", system.MaxFileToolBytes)
		}

		if _, err := hil.Request(ctx, fmt.Sprintf("Append to file %s?", input.Path)); err != nil {
			return AppendFileOutput{}, err
		}

		file, err := os.OpenFile(input.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return AppendFileOutput{}, err
		}
		defer func() { _ = file.Close() }()

		written, err := file.WriteString(input.Content)
		if err != nil {
			return AppendFileOutput{}, err
		}

		return AppendFileOutput{Path: input.Path, Bytes: written}, nil
	},
	[]base.ToolCategory{base.FsWrite},
)
