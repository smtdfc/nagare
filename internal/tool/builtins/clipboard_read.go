package builtins

import (
	"context"

	"github.com/smtdfc/nagare/core/hil"
	"github.com/smtdfc/nagare/core/tool/base"
	"github.com/smtdfc/nagare/pkgs/system"
)

type ClipboardReadInput struct{}

type ClipboardReadOutput struct {
	Text string `json:"text"`
}

var ClipboardReadTool = DefineTool(
	"clipboard_read",
	"Reads the current text content of the system clipboard",
	func(ctx context.Context, _ *ClipboardReadInput) (ClipboardReadOutput, error) {
		if _, err := hil.Request(ctx, "Allow the agent to read the clipboard?"); err != nil {
			return ClipboardReadOutput{}, err
		}

		text, err := system.ReadClipboard()
		if err != nil {
			return ClipboardReadOutput{}, err
		}

		return ClipboardReadOutput{Text: text}, nil
	},
	[]base.ToolCategory{base.System},
)
