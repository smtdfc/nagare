package tool

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/smtdfc/nagare/core/tool/base"
	"github.com/smtdfc/nagare/core/tool/builtins"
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
	promotedSet := make(map[string]struct{}, len(promoted))
	for _, name := range promoted {
		promotedSet[name] = struct{}{}
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	list := make([]base.ITool[any, any], 0, len(t.tools))
	for name, metadata := range t.tools {
		if metadata.routingRequired {
			if _, promoted := promotedSet[name]; !promoted {
				continue
			}
		}
		list = append(list, metadata.tool)
	}
	sortTools(list)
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
		})
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Name < matches[j].Name
	})
	return matches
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
	toolRegistry.Register(builtins.CreateCronjobTool, false)
	toolRegistry.Register(builtins.ListCronJobsTool, false)
	toolRegistry.Register(builtins.DeleteCronJobTool, false)
	toolRegistry.Register(builtins.SetActiveCronJobTool, false)
	toolRegistry.Register(builtins.GetSystemStatsTool, false)
	toolRegistry.Register(builtins.ClipboardReadTool, false)
	toolRegistry.Register(builtins.ClipboardWriteTool, false)

	toolRegistry.Register(builtins.ReadFileTool, true)
	toolRegistry.Register(builtins.ListDirectoryTool, true)
	toolRegistry.Register(builtins.CreateDirectoryTool, true)
	toolRegistry.Register(builtins.SearchFilesTool, true)
	toolRegistry.Register(builtins.GetDirectoriesTool, true)
	toolRegistry.Register(builtins.WriteFileTool, true)
	toolRegistry.Register(builtins.EditFileTool, true)
	toolRegistry.Register(builtins.SearchContentTool, true)
	toolRegistry.Register(builtins.DeleteFileTool, true)
	toolRegistry.Register(builtins.RunCommandTool, true)
	toolRegistry.Register(builtins.HTTPRequestTool, true)
	toolRegistry.Register(builtins.GetEnvTool, true)

	toolRegistry.Register(builtins.GetWeatherTool, true)
	toolRegistry.Register(builtins.VolumeControlTool, true)
	toolRegistry.Register(builtins.PowerControlTool, true)
	toolRegistry.Register(builtins.ProcessManagerTool, true)
	toolRegistry.Register(builtins.BrightnessControlTool, true)
	toolRegistry.Register(builtins.OpenBrowserTool, true)
	toolRegistry.Register(builtins.OpenPathTool, true)
	toolRegistry.Register(builtins.LaunchAppTool, true)
	toolRegistry.Register(builtins.NotifyTool, true)
	toolRegistry.Register(builtins.DownloadFileTool, true)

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
