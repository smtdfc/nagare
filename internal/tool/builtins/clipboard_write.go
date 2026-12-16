package builtins

import (
	"context"

	"github.com/smtdfc/nagare/core/hil"
	"github.com/smtdfc/nagare/core/tool/base"
	system "github.com/smtdfc/nagare/pkgs/system"
)

type ClipboardWriteInput struct {
	Text string `json:"text" jsonschema_description:"Text to store in the clipboard"`
}

type ClipboardWriteOutput struct {
	Bytes int `json:"bytes"`
}

var ClipboardWriteTool = DefineTool(
	"clipboard_write",
	"Replaces the system clipboard content with the given text",
	func(ctx context.Context, input *ClipboardWriteInput) (ClipboardWriteOutput, error) {
		if _, err := hil.Request(ctx, "Allow the agent to write to the clipboard?"); err != nil {
			return ClipboardWriteOutput{}, err
		}

		if err := system.WriteClipboard(input.Text); err != nil {
			return ClipboardWriteOutput{}, err
		}

		return ClipboardWriteOutput{Bytes: len(input.Text)}, nil
	},
	[]base.ToolCategory{base.System},
)
