package builtins

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

const FindToolsName = "search_tool"

type SearchToolInput struct {
	Categories []string `json:"categories" jsonschema_description:"Tool categories to look up, for example tool:fs-read / tool:fs-write / tool:fs-organize / tool:display / tool:shell / tool:network / tool:process / tool:power / tool:audio / tool:browser / tool:weather"`
}

type SearchToolMatch struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Categories  []string        `json:"categories"`
	InputSchema json.RawMessage `json:"input_schema,omitempty"`
}

type SearchToolOutput struct {
	Tools []SearchToolMatch `json:"tools"`
}

type toolSearchContext interface {
	SearchTools(categories []string) []SearchToolMatch
}

var SearchTool = DefineTool(
	FindToolsName,
	"Finds tools by category and returns each matching tool's name, description, categories, and input_schema.",
	func(ctx context.Context, input *SearchToolInput) (SearchToolOutput, error) {
		scoped, ok := ctx.(toolSearchContext)
		if !ok {
			return SearchToolOutput{}, fmt.Errorf("tool registry unavailable")
		}
		categories := make([]string, 0, len(input.Categories))
		for _, category := range input.Categories {
			if strings.TrimSpace(category) != "" {
				categories = append(categories, category)
			}
		}
		// An empty search must promote nothing; the registry treats an
		// empty category list as "all routed tools", which would flood
		// the model's context in a single turn.
		if len(categories) == 0 {
			return SearchToolOutput{Tools: []SearchToolMatch{}}, nil
		}
		return SearchToolOutput{Tools: scoped.SearchTools(categories)}, nil
	},
	[]base.ToolCategory{base.System},
)

func ParseSearchToolResult(result string) []string {
	var output SearchToolOutput
	if err := json.Unmarshal([]byte(result), &output); err != nil {
		return nil
	}

	names := make([]string, 0, len(output.Tools))
	for _, match := range output.Tools {
		names = append(names, match.Name)
	}
	return names
}
