package builtins

import (
	"context"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	paths "github.com/nagare-agent/nagare/v2/pkgs/paths"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type ScreenshotInput struct {
	Index int `json:"index" jsonschema_description:"Display index to capture, 0 for the primary display"`
}

type ScreenshotOutput struct {
	File string `json:"file"`
}

var ScreenshotTool = DefineTool(
	"screenshot",
	"Captures a screenshot of a display and saves it as a PNG file",
	func(_ context.Context, input *ScreenshotInput) (ScreenshotOutput, error) {
		targetDir := paths.ArtifactsDir
		if targetDir == "" {
			targetDir = os.TempDir()
		}
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return ScreenshotOutput{}, err
		}

		fileName := filepath.Join(targetDir, uuid.New().String()+".png")
		if err := system.Screenshot(input.Index, fileName); err != nil {
			return ScreenshotOutput{}, err
		}

		return ScreenshotOutput{File: fileName}, nil
	},
	[]base.ToolCategory{base.Display},
)
