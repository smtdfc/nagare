package builtins

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/pkgs/network"
	paths "github.com/nagare-agent/nagare/v2/pkgs/paths"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type DownloadFileInput struct {
	URL            string `json:"url" jsonschema_description:"Absolute http or https URL of the file to download"`
	Destination    string `json:"destination" jsonschema_description:"Directory or full file path to save to; defaults to the artifacts directory"`
	Filename       string `json:"filename" jsonschema_description:"Target filename when destination is a directory or omitted; defaults to the URL basename"`
	TimeoutSeconds int    `json:"timeout_seconds" jsonschema_description:"Request timeout in seconds; default 120"`
	MaxBytes       int64  `json:"max_bytes" jsonschema_description:"Maximum size in bytes; default is 1073741824 (1 GiB)"`
	ExpectedSha256 string `json:"expected_sha256" jsonschema_description:"Optional sha256 digest used to verify the file; the download is deleted on mismatch"`
	AllowPrivate   bool   `json:"allow_private" jsonschema_description:"Set true only when the URL intentionally targets a private network host"`
}

type DownloadFileOutput struct {
	URL      string `json:"url"`
	File     string `json:"file"`
	Bytes    int64  `json:"bytes"`
	SHA256   string `json:"sha256,omitempty"`
	Verified bool   `json:"verified"`
}

var DownloadFileTool = DefineTool(
	"download_file",
	"Streams a file from an http or https URL to disk with size and timeout limits, blocking loopback and link-local targets unless explicitly allowed",
	func(ctx context.Context, input *DownloadFileInput) (DownloadFileOutput, error) {
		parsed, err := network.GuardWebAccess(input.URL, input.AllowPrivate)
		if err != nil {
			return DownloadFileOutput{}, err
		}

		destination := input.Destination
		if destination == "" {
			destination = paths.ArtifactsDir
			if destination == "" {
				destination = os.TempDir()
			}
		}
		target, err := system.DeriveDownloadPath(parsed.Path, destination, input.Filename)
		if err != nil {
			return DownloadFileOutput{}, err
		}
		if _, err := os.Stat(target); err == nil {
			return DownloadFileOutput{}, fmt.Errorf("destination already exists: %s", target)
		}

		if _, err := hil.Request(ctx, fmt.Sprintf("Allow the agent to download %s into %s?", parsed.Redacted(), target)); err != nil {
			return DownloadFileOutput{}, err
		}

		result, err := network.Download(parsed.String(), target, network.DownloadOptions{
			Timeout:        time.Duration(input.TimeoutSeconds) * time.Second,
			MaxBytes:       input.MaxBytes,
			ExpectedSha256: input.ExpectedSha256,
		})
		if err != nil {
			return DownloadFileOutput{}, err
		}

		return DownloadFileOutput{
			URL:      parsed.Redacted(),
			File:     target,
			Bytes:    result.Bytes,
			SHA256:   result.SHA256,
			Verified: result.Verified,
		}, nil
	},
	[]base.ToolCategory{base.Network, base.FsWrite},
)
