package builtins

import (
	"context"
	"os"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

type ListDirectoryInput struct {
	Path string `json:"path" jsonschema_description:"Directory to list"`
}

type DirectoryEntry struct {
	Name  string `json:"name"`
	IsDir bool   `json:"is_dir"`
	Size  int64  `json:"size"`
}

type ListDirectoryOutput struct {
	Path    string           `json:"path"`
	Entries []DirectoryEntry `json:"entries"`
}

var ListDirectoryTool = DefineTool(
	"list_directory",
	"Lists entries in a directory",
	func(_ context.Context, input *ListDirectoryInput) (ListDirectoryOutput, error) {
		entries, err := os.ReadDir(input.Path)
		if err != nil {
			return ListDirectoryOutput{}, err
		}

		output := ListDirectoryOutput{Path: input.Path, Entries: make([]DirectoryEntry, 0, len(entries))}
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil {
				return ListDirectoryOutput{}, err
			}
			output.Entries = append(output.Entries, DirectoryEntry{
				Name:  entry.Name(),
				IsDir: entry.IsDir(),
				Size:  info.Size(),
			})
		}
		return output, nil
	},
	[]base.ToolCategory{base.FsRead},
)
