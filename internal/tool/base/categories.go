package base

import "strings"

type ToolCategory = string

const (
	System      ToolCategory = "tool:system"
	Timing      ToolCategory = "tool:timing"
	FsRead      ToolCategory = "tool:fs-read"
	FsWrite     ToolCategory = "tool:fs-write"
	FsOrganize  ToolCategory = "tool:fs-organize"
	Display     ToolCategory = "tool:display"
	Shell       ToolCategory = "tool:shell"
	Network     ToolCategory = "tool:network"
	Environment ToolCategory = "tool:environment"
	Weather     ToolCategory = "tool:weather"
	Audio       ToolCategory = "tool:audio"
	Process     ToolCategory = "tool:process"
	Power       ToolCategory = "tool:power"
	Browser     ToolCategory = "tool:browser"
	Automation  ToolCategory = "tool:automation"
	Memory      ToolCategory = "tool:memory"
)

func NormalizeCategory(category string) ToolCategory {
	category = strings.ToLower(strings.TrimSpace(category))
	if category == "" || strings.HasPrefix(category, "tool:") {
		return ToolCategory(category)
	}
	return ToolCategory("tool:" + category)
}

func NormalizeCategories(categories []string) []ToolCategory {
	normalized := make([]ToolCategory, 0, len(categories))
	seen := make(map[ToolCategory]struct{}, len(categories))
	for _, category := range categories {
		category = NormalizeCategory(category)
		if category == "" {
			continue
		}
		if _, dup := seen[category]; dup {
			continue
		}
		seen[category] = struct{}{}
		normalized = append(normalized, category)
	}
	return normalized
}
