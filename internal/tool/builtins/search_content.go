package builtins

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

const (
	searchContentDefaultLimit = 100
	searchContentMaxFileSize  = 1 << 20
	searchContentMaxLineRunes = 300
)

type SearchContentInput struct {
	Root            string `json:"root,omitempty" jsonschema_description:"Directory to start the search from, current directory when empty"`
	Pattern         string `json:"pattern" jsonschema_description:"Regular expression to search for in file contents"`
	Glob            string `json:"glob,omitempty" jsonschema_description:"Optional file name glob filter, for example *.go"`
	Limit           int    `json:"limit,omitempty" jsonschema_description:"Maximum number of matches, defaults to 100"`
	CaseInsensitive bool   `json:"case_insensitive,omitempty" jsonschema_description:"Match the pattern case-insensitively"`
}

type SearchContentMatch struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

type SearchContentOutput struct {
	Matches []SearchContentMatch `json:"matches"`
}

func truncateLineRunes(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return string(runes[:limit]) + "…"
}

var SearchContentTool = DefineTool(
	"search_content",
	"Searches file contents for a regular expression and returns matching lines with file and line number",
	func(_ context.Context, input *SearchContentInput) (SearchContentOutput, error) {
		pattern := input.Pattern
		if input.CaseInsensitive {
			pattern = "(?i)" + pattern
		}
		re, err := regexp.Compile(pattern)
		if err != nil {
			return SearchContentOutput{}, err
		}

		root := input.Root
		if root == "" {
			root, err = os.Getwd()
			if err != nil {
				return SearchContentOutput{}, err
			}
		}
		if resolved, err := system.ResolveFilePath(root); err == nil {
			root = resolved
		}

		info, err := os.Stat(root)
		if err != nil {
			return SearchContentOutput{}, err
		}
		if !info.IsDir() {
			return SearchContentOutput{}, fmt.Errorf("path is not a directory: %s", root)
		}

		limit := input.Limit
		if limit <= 0 {
			limit = searchContentDefaultLimit
		}

		output := SearchContentOutput{Matches: make([]SearchContentMatch, 0)}
		err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if entry.IsDir() {
				switch entry.Name() {
				case ".git", "node_modules", "vendor":
					return filepath.SkipDir
				}
				return nil
			}
			if input.Glob != "" {
				matched, matchErr := filepath.Match(input.Glob, entry.Name())
				if matchErr != nil {
					return matchErr
				}
				if !matched {
					return nil
				}
			}

			info, err := entry.Info()
			if err != nil || info.Size() > searchContentMaxFileSize {
				return nil
			}

			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}

			lines := strings.Split(string(data), "\n")
			for i, line := range lines {
				if re.MatchString(line) {
					output.Matches = append(output.Matches, SearchContentMatch{
						Path: path,
						Line: i + 1,
						Text: strings.TrimSpace(truncateLineRunes(line, searchContentMaxLineRunes)),
					})
					if len(output.Matches) >= limit {
						return filepath.SkipAll
					}
				}
			}
			return nil
		})
		if err != nil {
			return SearchContentOutput{}, err
		}

		return output, nil
	},
	[]base.ToolCategory{base.FsRead},
)
