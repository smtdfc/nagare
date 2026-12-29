package builtins

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

type EditFileInput struct {
	Path       string `json:"path" jsonschema_description:"File to edit"`
	OldString  string `json:"old_string" jsonschema_description:"Exact text to replace, must exist in the file"`
	NewString  string `json:"new_string" jsonschema_description:"Replacement text"`
	ReplaceAll bool   `json:"replace_all,omitempty" jsonschema_description:"Replace every occurrence instead of requiring old_string to be unique"`
}

type EditFileOutput struct {
	Path         string `json:"path"`
	Replacements int    `json:"replacements"`
}

var EditFileTool = DefineTool(
	"edit_file",
	"Edits a file by replacing an exact text occurrence with new text",
	func(ctx context.Context, input *EditFileInput) (EditFileOutput, error) {
		if _, err := hil.Request(ctx, fmt.Sprintf("Edit file %s?", input.Path)); err != nil {
			return EditFileOutput{}, err
		}

		if input.OldString == "" {
			return EditFileOutput{}, fmt.Errorf("old_string cannot be empty")
		}

		data, err := os.ReadFile(input.Path)
		if err != nil {
			return EditFileOutput{}, err
		}

		content := string(data)
		count := strings.Count(content, input.OldString)
		if count == 0 {
			return EditFileOutput{}, fmt.Errorf("old_string not found in %s", input.Path)
		}
		if count > 1 && !input.ReplaceAll {
			return EditFileOutput{}, fmt.Errorf("old_string appears %d times in %s; make it unique or pass replace_all=true", count, input.Path)
		}

		updated := strings.ReplaceAll(content, input.OldString, input.NewString)
		if err := os.WriteFile(input.Path, []byte(updated), 0644); err != nil {
			return EditFileOutput{}, err
		}

		return EditFileOutput{Path: input.Path, Replacements: count}, nil
	},
	[]base.ToolCategory{base.FsWrite},
)
