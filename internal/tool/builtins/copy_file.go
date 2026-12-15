package builtins

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/smtdfc/nagare/core/hil"
	"github.com/smtdfc/nagare/core/tool/base"
	system "github.com/smtdfc/nagare/pkgs/system"
)

type CopyFileInput struct {
	Source      string `json:"source" jsonschema_description:"Source file to copy"`
	Destination string `json:"destination" jsonschema_description:"Destination path of the new copy"`
	Overwrite   bool   `json:"overwrite" jsonschema_description:"Replace the destination when it exists"`
}

type CopyFileOutput struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Bytes       int64  `json:"bytes"`
}

var CopyFileTool = DefineTool(
	"copy_file",
	"Copies a file to a new location; directories are not supported",
	func(ctx context.Context, input *CopyFileInput) (CopyFileOutput, error) {
		if input.Source == "" || input.Destination == "" {
			return CopyFileOutput{}, fmt.Errorf("source and destination cannot be empty")
		}

		info, err := os.Stat(input.Source)
		if err != nil {
			return CopyFileOutput{}, fmt.Errorf("source does not exist: %w", err)
		}
		if info.IsDir() {
			return CopyFileOutput{}, fmt.Errorf("source is a directory; only files can be copied")
		}
		if info.Size() > system.MaxFileToolBytes {
			return CopyFileOutput{}, fmt.Errorf("source exceeds %d byte limit", system.MaxFileToolBytes)
		}

		if !input.Overwrite {
			if _, statErr := os.Stat(input.Destination); statErr == nil {
				return CopyFileOutput{}, fmt.Errorf("destination already exists; set overwrite=true to replace it")
			}
		}

		if _, err := hil.Request(ctx, fmt.Sprintf("Copy %s to %s?", input.Source, input.Destination)); err != nil {
			return CopyFileOutput{}, err
		}

		if err := os.MkdirAll(filepath.Dir(input.Destination), 0755); err != nil {
			return CopyFileOutput{}, err
		}

		source, err := os.Open(input.Source)
		if err != nil {
			return CopyFileOutput{}, err
		}
		defer func() { _ = source.Close() }()

		destination, err := os.Create(input.Destination)
		if err != nil {
			return CopyFileOutput{}, err
		}
		defer func() { _ = destination.Close() }()

		written, err := io.Copy(destination, source)
		if err != nil {
			return CopyFileOutput{}, err
		}

		return CopyFileOutput{Source: input.Source, Destination: input.Destination, Bytes: written}, nil
	},
	[]base.ToolCategory{base.FsOrganize},
)
