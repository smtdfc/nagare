package builtins

import (
	"context"
	"io/fs"
	"path/filepath"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

type SearchFilesInput struct {
	Root    string `json:"root" jsonschema_description:"Directory to start the search from"`
	Pattern string `json:"pattern" jsonschema_description:"File name glob, for example *.go"`
	Limit   int    `json:"limit" jsonschema_description:"Maximum number of matches, defaults to 100"`
}

type SearchFilesOutput struct {
	Matches []string `json:"matches"`
}

var SearchFilesTool = DefineTool(
	"search_files",
	"Searches for files by name pattern",
	func(_ context.Context, input *SearchFilesInput) (SearchFilesOutput, error) {
		limit := input.Limit
		if limit <= 0 {
			limit = 100
		}

		output := SearchFilesOutput{Matches: make([]string, 0)}
		err := filepath.WalkDir(input.Root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			matched, matchErr := filepath.Match(input.Pattern, entry.Name())
			if matchErr != nil {
				return matchErr
			}
			if matched {
				output.Matches = append(output.Matches, path)
				if len(output.Matches) >= limit {
					return filepath.SkipAll
				}
			}
			return nil
		})
		if err != nil {
			return SearchFilesOutput{}, err
		}

		return output, nil
	},
	[]base.ToolCategory{base.FsRead},
)
