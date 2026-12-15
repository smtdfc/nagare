package base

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
