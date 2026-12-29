package tool

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/internal/tool/builtins"
)

type Metadata struct {
	tool            base.ITool[any, any]
	routingRequired bool
	ownerID         string
}

type Registry struct {
	mu         sync.RWMutex
	tools      map[string]Metadata
	pluginCats map[string]map[string]string
}

func (t *Registry) FindByName(toolName string) base.ITool[any, any] {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if metadata, exist := t.tools[toolName]; exist {
		return metadata.tool
	}

	return nil
}

func NewToolRegistry() *Registry {
	return &Registry{
		tools:      map[string]Metadata{},
		pluginCats: map[string]map[string]string{},
	}
}

func (t *Registry) Register(tool base.ITool[any, any], routingRequired bool) {
	name := tool.GetName()

	t.mu.Lock()
	defer t.mu.Unlock()

	t.tools[name] = Metadata{
		tool:            tool,
		routingRequired: routingRequired,
	}
}

func (t *Registry) RegisterOwnedTool(tool base.ITool[any, any], ownerID string, routingRequired bool) error {
	name := strings.TrimSpace(tool.GetName())
	ownerID = strings.TrimSpace(ownerID)
	if name == "" {
		return fmt.Errorf("tool name cannot be empty")
	}
	if ownerID == "" {
		return fmt.Errorf("owner id cannot be empty")
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if existing, exist := t.tools[name]; exist {
		if existing.ownerID == "" {
			return fmt.Errorf("tool %q is reserved by a built-in tool", name)
		}
		if existing.ownerID != ownerID {
			return fmt.Errorf("tool %q is already registered by another owner", name)
		}
	}

	t.tools[name] = Metadata{
		tool:            tool,
		routingRequired: routingRequired,
		ownerID:         ownerID,
	}

	return nil
}

func (t *Registry) UnregisterOwnedTools(ownerID string) []string {
	ownerID = strings.TrimSpace(ownerID)
	if ownerID == "" {
		return nil
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	removed := make([]string, 0)
	for name, metadata := range t.tools {
		if metadata.ownerID != ownerID {
			continue
		}

		delete(t.tools, name)
		removed = append(removed, name)
	}
	sort.Strings(removed)

	delete(t.pluginCats, ownerID)
	return removed
}

func (t *Registry) RegisterPluginCategories(ownerID string, categories map[string]string) {
	ownerID = strings.TrimSpace(ownerID)
	if ownerID == "" {
		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	normalized := make(map[string]string, len(categories))
	for name, description := range categories {
		name = normalizeCategory(name)
		if name == "" {
			continue
		}
		normalized[name] = description
	}
	t.pluginCats[ownerID] = normalized
}

func (t *Registry) GetToolList() []base.ITool[any, any] {
	t.mu.RLock()
	defer t.mu.RUnlock()

	list := make([]base.ITool[any, any], 0, len(t.tools))
	for _, metadata := range t.tools {
		list = append(list, metadata.tool)
	}
	sortTools(list)
	return list
}

func (t *Registry) GetAvailableTools(promoted []string) []base.ITool[any, any] {
	t.mu.RLock()
	defer t.mu.RUnlock()

	list := make([]base.ITool[any, any], 0, len(t.tools))
	seen := make(map[string]struct{}, len(t.tools))

	alwaysOn := make([]string, 0)
	for name, metadata := range t.tools {
		if !metadata.routingRequired {
			alwaysOn = append(alwaysOn, name)
		}
	}
	sort.Strings(alwaysOn)
	for _, name := range alwaysOn {
		list = append(list, t.tools[name].tool)
		seen[name] = struct{}{}
	}

	for _, name := range promoted {
		if _, added := seen[name]; added {
			continue
		}
		metadata, ok := t.tools[name]
		if !ok || !metadata.routingRequired {
			continue
		}
		list = append(list, metadata.tool)
		seen[name] = struct{}{}
	}
	return list
}

func (t *Registry) AvailableCategories() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	set := make(map[string]struct{})
	for _, metadata := range t.tools {
		if !metadata.routingRequired {
			continue
		}
		for _, category := range metadata.tool.GetCategories() {
			if normalized := normalizeCategory(string(category)); normalized != "" {
				set[normalized] = struct{}{}
			}
		}
	}
	for _, categories := range t.pluginCats {
		for name := range categories {
			if normalized := normalizeCategory(name); normalized != "" {
				set[normalized] = struct{}{}
			}
		}
	}

	list := make([]string, 0, len(set))
	for category := range set {
		list = append(list, category)
	}
	sort.Strings(list)
	return list
}

func (t *Registry) Search(categories []string) []builtins.SearchToolMatch {
	wanted := make(map[string]struct{}, len(categories))
	for _, category := range categories {
		normalized := normalizeCategory(category)
		if normalized == "" {
			continue
		}
		wanted[normalized] = struct{}{}
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	matches := make([]builtins.SearchToolMatch, 0)
	for name, metadata := range t.tools {
		if !metadata.routingRequired {
			continue
		}
		if len(wanted) > 0 && !matchesAnyCategory(metadata.tool.GetCategories(), wanted) {
			continue
		}
		matches = append(matches, builtins.SearchToolMatch{
			Name:        name,
			Description: metadata.tool.GetDescription(),
			Categories:  metadata.tool.GetCategories(),
			InputSchema: rawToolSchema(metadata.tool.GetArgSchema()),
		})
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Name < matches[j].Name
	})
	return matches
}

func rawToolSchema(raw string) json.RawMessage {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || !json.Valid([]byte(trimmed)) {
		return json.RawMessage(`{}`)
	}
	return json.RawMessage(trimmed)
}

func normalizeCategory(category string) string {
	return string(base.NormalizeCategory(category))
}

func matchesAnyCategory(categories []base.ToolCategory, wanted map[string]struct{}) bool {
	for _, category := range categories {
		if _, ok := wanted[normalizeCategory(string(category))]; ok {
			return true
		}
	}
	return false
}

func sortTools(list []base.ITool[any, any]) {
	sort.Slice(list, func(i, j int) bool {
		return list[i].GetName() < list[j].GetName()
	})
}

var toolRegistry = NewToolRegistry()

func init() {
	toolRegistry.Register(builtins.GetOSInfoTool, false)
	toolRegistry.Register(builtins.GetCurrentTimeTool, false)
	toolRegistry.Register(builtins.SearchTool, false)
	toolRegistry.Register(executeTool, false)
	toolRegistry.Register(builtins.SearchMemoryTool, true)
	toolRegistry.Register(builtins.GetMemoryContextTool, true)
	toolRegistry.Register(builtins.SearchSessionsTool, true)
	toolRegistry.Register(builtins.GetSessionSummaryTool, true)
	toolRegistry.Register(builtins.CreateCronjobTool, true)
	toolRegistry.Register(builtins.ListCronJobsTool, true)
	toolRegistry.Register(builtins.DeleteCronJobTool, true)
	toolRegistry.Register(builtins.SetActiveCronJobTool, true)
	toolRegistry.Register(builtins.GetSystemStatsTool, false)
	toolRegistry.Register(builtins.ClipboardReadTool, true)
	toolRegistry.Register(builtins.ClipboardWriteTool, true)

	toolRegistry.Register(builtins.ReadFileTool, false)
	toolRegistry.Register(builtins.ListDirectoryTool, false)
	toolRegistry.Register(builtins.CreateDirectoryTool, true)
	toolRegistry.Register(builtins.SearchFilesTool, false)
	toolRegistry.Register(builtins.GetDirectoriesTool, false)
	toolRegistry.Register(builtins.WriteFileTool, false)
	toolRegistry.Register(builtins.EditFileTool, false)
	toolRegistry.Register(builtins.SearchContentTool, false)
	toolRegistry.Register(builtins.DeleteFileTool, false)
	toolRegistry.Register(builtins.RunCommandTool, false)
	toolRegistry.Register(builtins.OpenBrowserTool, false)
	toolRegistry.Register(builtins.OpenPathTool, false)
	toolRegistry.Register(builtins.LaunchAppTool, false)
	toolRegistry.Register(builtins.NotifyTool, false)
	toolRegistry.Register(builtins.DownloadFileTool, true)
	toolRegistry.Register(builtins.HTTPRequestTool, true)

	toolRegistry.Register(builtins.GetWeatherTool, true)
	toolRegistry.Register(builtins.VolumeControlTool, true)
	toolRegistry.Register(builtins.PowerControlTool, true)
	toolRegistry.Register(builtins.ProcessManagerTool, true)
	toolRegistry.Register(builtins.BrightnessControlTool, true)

	toolRegistry.Register(builtins.AppendFileTool, true)
	toolRegistry.Register(builtins.CopyFileTool, true)
	toolRegistry.Register(builtins.MoveFileTool, true)
	toolRegistry.Register(builtins.StatFileTool, true)
	toolRegistry.Register(builtins.TrashTool, true)
	toolRegistry.Register(builtins.ArchiveTool, true)
	toolRegistry.Register(builtins.HashTool, true)
	toolRegistry.Register(builtins.ScreenshotTool, true)
	toolRegistry.Register(builtins.GetActiveDisplayTool, true)

}
