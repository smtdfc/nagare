package builtins

import (
	"context"
	"os"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

type ReadFileInput struct {
	Path   string `json:"path" jsonschema_description:"File to read"`
	Offset int    `json:"offset,omitempty" jsonschema_description:"1-based line number to start reading from, defaults to 1"`
	Limit  int    `json:"limit,omitempty" jsonschema_description:"Maximum number of lines to read, defaults to all remaining lines"`
}

type ReadFileOutput struct {
	Path       string `json:"path"`
	Content    string `json:"content"`
	Size       int64  `json:"size"`
	TotalLines int    `json:"total_lines"`
}

var ReadFileTool = DefineTool(
	"read_file",
	"Reads the content of a file, optionally limited to a line range with offset and limit",
	func(_ context.Context, input *ReadFileInput) (ReadFileOutput, error) {
		data, err := os.ReadFile(input.Path)
		if err != nil {
			return ReadFileOutput{}, err
		}

		info, err := os.Stat(input.Path)
		if err != nil {
			return ReadFileOutput{}, err
		}

		lines := strings.Split(string(data), "\n")
		content := string(data)
		if input.Offset > 1 || input.Limit > 0 {
			start := input.Offset - 1
			if start < 0 {
				start = 0
			}
			if start > len(lines) {
				start = len(lines)
			}
			end := len(lines)
			if input.Limit > 0 && start+input.Limit < end {
				end = start + input.Limit
			}
			content = strings.Join(lines[start:end], "\n")
		}

		return ReadFileOutput{
			Path:       input.Path,
			Content:    content,
			Size:       info.Size(),
			TotalLines: len(lines),
		}, nil
	},
	[]base.ToolCategory{base.FsRead},
)
