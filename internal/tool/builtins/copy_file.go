package builtins

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type CopyFileInput struct {
	Sources     []string `json:"sources" jsonschema_description:"Source files to copy"`
	Destination string   `json:"destination" jsonschema_description:"Destination file path, or a directory to copy into when multiple sources are given"`
	Overwrite   bool     `json:"overwrite" jsonschema_description:"Replace destination files when they exist"`
}

type CopyFileOutput struct {
	Destination string   `json:"destination"`
	Copied      []string `json:"copied"`
	Count       int      `json:"count"`
	Bytes       int64    `json:"bytes"`
}

var CopyFileTool = DefineTool(
	"copy_file",
	"Copies files to a new location; directories are not supported",
	func(ctx context.Context, input *CopyFileInput) (CopyFileOutput, error) {
		sources := make([]string, 0, len(input.Sources))
		for _, source := range input.Sources {
			if trimmed := strings.TrimSpace(source); trimmed != "" {
				sources = append(sources, trimmed)
			}
		}
		if len(sources) == 0 {
			return CopyFileOutput{}, fmt.Errorf("sources cannot be empty")
		}
		if strings.TrimSpace(input.Destination) == "" {
			return CopyFileOutput{}, fmt.Errorf("destination cannot be empty")
		}

		for _, source := range sources {
			info, err := os.Stat(source)
			if err != nil {
				return CopyFileOutput{}, fmt.Errorf("source does not exist: %s: %w", source, err)
			}
			if info.IsDir() {
				return CopyFileOutput{}, fmt.Errorf("source is a directory; only files can be copied: %s", source)
			}
			if info.Size() > system.MaxFileToolBytes {
				return CopyFileOutput{}, fmt.Errorf("source exceeds %d byte limit: %s", system.MaxFileToolBytes, source)
			}
		}

		destInfo, destErr := os.Stat(input.Destination)
		destIsDir := destErr == nil && destInfo.IsDir()
		if len(sources) > 1 && destErr == nil && !destInfo.IsDir() {
			return CopyFileOutput{}, fmt.Errorf("destination is not a directory: %s", input.Destination)
		}

		targets := make([]string, len(sources))
		for i, source := range sources {
			targets[i] = input.Destination
			if destIsDir || len(sources) > 1 {
				targets[i] = filepath.Join(input.Destination, filepath.Base(source))
			}
		}

		if !input.Overwrite {
			for _, target := range targets {
				if _, statErr := os.Stat(target); statErr == nil {
					return CopyFileOutput{}, fmt.Errorf("destination already exists: %s; set overwrite=true to replace it", target)
				}
			}
		}

		if _, err := hil.Request(ctx, fmt.Sprintf("Copy %s to %s?", strings.Join(sources, ", "), input.Destination)); err != nil {
			return CopyFileOutput{}, err
		}

		if len(sources) > 1 && destErr != nil {
			if err := os.MkdirAll(input.Destination, 0o755); err != nil {
				return CopyFileOutput{}, err
			}
		}

		copied := make([]string, 0, len(sources))
		var totalBytes int64
		for i, source := range sources {
			target := targets[i]

			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return CopyFileOutput{}, err
			}

			sourceFile, err := os.Open(source)
			if err != nil {
				return CopyFileOutput{}, err
			}
			destinationFile, err := os.Create(target)
			if err != nil {
				_ = sourceFile.Close()
				return CopyFileOutput{}, err
			}
			written, copyErr := io.Copy(destinationFile, sourceFile)
			closeErr := destinationFile.Close()
			_ = sourceFile.Close()
			if copyErr != nil {
				return CopyFileOutput{}, copyErr
			}
			if closeErr != nil {
				return CopyFileOutput{}, closeErr
			}

			totalBytes += written
			copied = append(copied, target)
		}

		return CopyFileOutput{
			Destination: input.Destination,
			Copied:      copied,
			Count:       len(copied),
			Bytes:       totalBytes,
		}, nil
	},
	[]base.ToolCategory{base.FsOrganize},
)
