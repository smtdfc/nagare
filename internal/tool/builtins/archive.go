package builtins

import (
	"context"
	"fmt"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type ArchiveInput struct {
	Action      string   `json:"action" jsonschema_description:"Operation to perform: create or extract"`
	ArchivePath string   `json:"archive_path" jsonschema_description:"Archive path; for create the extension defines the format (.zip, .tar, .tar.gz, .tgz)"`
	Sources     []string `json:"sources" jsonschema_description:"Files or directories to pack when creating"`
	Destination string   `json:"destination" jsonschema_description:"Target directory to unpack into when extracting"`
}

type ArchiveOutput struct {
	Action      string   `json:"action"`
	ArchivePath string   `json:"archive_path"`
	Destination string   `json:"destination"`
	Format      string   `json:"format"`
	Sources     []string `json:"sources"`
	Files       int      `json:"files"`
}

var ArchiveTool = DefineTool(
	"archive",
	"Creates or extracts zip and tar archives with zip-slip and bomb protection",
	func(ctx context.Context, input *ArchiveInput) (ArchiveOutput, error) {
		action := strings.ToLower(strings.TrimSpace(input.Action))
		if action != "create" && action != "extract" {
			return ArchiveOutput{}, fmt.Errorf("action must be create or extract")
		}
		if input.ArchivePath == "" {
			return ArchiveOutput{}, fmt.Errorf("archive_path is required")
		}

		format := system.DetectArchiveFormat(input.ArchivePath)
		if format == system.ArchiveFormatUnknown {
			return ArchiveOutput{}, fmt.Errorf("unsupported archive format for %s", input.ArchivePath)
		}

		if _, err := hil.Request(ctx, fmt.Sprintf("Allow the agent to %s archive %s?", action, input.ArchivePath)); err != nil {
			return ArchiveOutput{}, err
		}

		switch action {
		case "create":
			if len(input.Sources) == 0 {
				return ArchiveOutput{}, fmt.Errorf("at least one source is required when creating an archive")
			}
			if err := system.ArchiveCreate(input.Sources, input.ArchivePath); err != nil {
				return ArchiveOutput{}, err
			}
			files := 0
			for _, source := range input.Sources {
				if list, err := system.ArchiveSourceFiles(source); err == nil {
					files += len(list)
				}
			}
			return ArchiveOutput{
				Action:      action,
				ArchivePath: input.ArchivePath,
				Format:      string(format),
				Sources:     input.Sources,
				Files:       files,
			}, nil

		default:
			destination, err := system.ArchiveExtract(input.ArchivePath, input.Destination)
			if err != nil {
				return ArchiveOutput{}, err
			}
			return ArchiveOutput{
				Action:      action,
				ArchivePath: input.ArchivePath,
				Destination: destination,
				Format:      string(format),
			}, nil
		}
	},
	[]base.ToolCategory{base.FsOrganize},
)
