package tool

import (
	"context"
	"testing"

	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeTool struct {
	name       string
	execOut    string
	execErr    error
	calls      int
	lastArgs   string
	categories []base.ToolCategory
}

func (f *fakeTool) GetName() string                    { return f.name }
func (f *fakeTool) GetDescription() string             { return "desc" }
func (f *fakeTool) GetArgSchema() string               { return `{}` }
func (f *fakeTool) GetCategories() []base.ToolCategory { return f.categories }
func (f *fakeTool) Execute(_ context.Context, args string) (string, error) {
	f.calls++
	f.lastArgs = args
	return f.execOut, f.execErr
}

func TestRegistry_RegisterAndGetToolList(t *testing.T) {
	registry := NewToolRegistry()
	registry.Register(&fakeTool{name: "lookup"}, true)
	registry.Register(&fakeTool{name: "render"}, false)

	list := registry.GetToolList()
	require.Len(t, list, 2)

	names := make(map[string]bool)
	for _, t := range list {
		names[t.GetName()] = true
	}
	assert.True(t, names["lookup"])
	assert.True(t, names["render"])
}

func TestRegistry_FindByName(t *testing.T) {
	registry := NewToolRegistry()
	tool := &fakeTool{name: "lookup"}
	registry.Register(tool, true)

	found := registry.FindByName("lookup")
	require.NotNil(t, found)
	assert.Equal(t, "lookup", found.GetName())

	assert.Nil(t, registry.FindByName("missing"))
}

func TestRegistry_RegisterOverwritesSameName(t *testing.T) {
	registry := NewToolRegistry()
	registry.Register(&fakeTool{name: "lookup"}, true)
	registry.Register(&fakeTool{name: "lookup"}, false)

	list := registry.GetToolList()
	require.Len(t, list, 1)
}

func TestRegistry_EmptyListIsNonNil(t *testing.T) {
	registry := NewToolRegistry()

	list := registry.GetToolList()

	assert.NotNil(t, list)
	assert.Empty(t, list)
}

func TestRegistry_GetAvailableToolsMergesPromoted(t *testing.T) {
	registry := NewToolRegistry()
	registry.Register(&fakeTool{name: "get_os_info", categories: []base.ToolCategory{base.System}}, false)
	registry.Register(&fakeTool{name: "read_file", categories: []base.ToolCategory{base.FsRead}}, true)
	registry.Register(&fakeTool{name: "run_command", categories: []base.ToolCategory{base.Shell}}, true)

	names := func(list []base.ITool[any, any]) []string {
		result := make([]string, 0, len(list))
		for _, item := range list {
			result = append(result, item.GetName())
		}
		return result
	}

	assert.Equal(t, []string{"get_os_info"}, names(registry.GetAvailableTools(nil)))
	assert.Equal(t, []string{"get_os_info", "read_file"}, names(registry.GetAvailableTools([]string{"read_file", "read_file"})))
	assert.Equal(t, []string{"get_os_info", "run_command"}, names(registry.GetAvailableTools([]string{"run_command"})))
}

func TestRegistry_SearchByCategory(t *testing.T) {
	registry := NewToolRegistry()
	registry.Register(&fakeTool{name: "get_os_info", categories: []base.ToolCategory{base.System}}, false)
	registry.Register(&fakeTool{name: "read_file", categories: []base.ToolCategory{base.FsRead}}, true)
	registry.Register(&fakeTool{name: "run_command", categories: []base.ToolCategory{base.Shell}}, true)

	matches := registry.Search([]string{"fs-read"})
	require.Len(t, matches, 1)
	assert.Equal(t, "read_file", matches[0].Name)
	assert.Equal(t, []string{base.FsRead}, matches[0].Categories)

	all := registry.Search(nil)
	require.Len(t, all, 2, "default and already promoted tools are not search results")
	assert.Equal(t, "read_file", all[0].Name)
	assert.Equal(t, "run_command", all[1].Name)
}

func TestManager_GetRegistry(t *testing.T) {
	manager := NewToolManager()

	registry := manager.GetRegistry()

	require.NotNil(t, registry)
	assert.Same(t, toolRegistry, registry)
}

func TestGlobalRegistry_HasBuiltinsRegistered(t *testing.T) {
	manager := NewToolManager()

	require.NotNil(t, manager.GetRegistry().FindByName("get_current_time"))
	require.NotNil(t, manager.GetRegistry().FindByName("get_os_info"))

	names := map[string]bool{}
	for _, t := range manager.GetRegistry().GetToolList() {
		names[t.GetName()] = true
	}
	assert.True(t, names["get_current_time"])
	assert.True(t, names["get_os_info"])
}

func TestManager_Call_ExecutesRegisteredTool(t *testing.T) {
	manager := NewToolManager()
	tool := &fakeTool{name: "lookup", execOut: `{"answer":"42"}`}
	manager.GetRegistry().Register(tool, false)

	call := message.NewToolCallMessage("call-1", "lookup", `{"q":"x"}`)
	result, err := manager.Call(context.Background(), call)

	require.NoError(t, err)
	assert.Equal(t, `{"answer":"42"}`, result)
	assert.Equal(t, 1, tool.calls)
	assert.Equal(t, `{"q":"x"}`, tool.lastArgs)
}

func TestManager_Call_ReturnsErrToolNotFound(t *testing.T) {
	manager := NewToolManager()

	call := message.NewToolCallMessage("call-1", "missing", "{}")
	_, err := manager.Call(context.Background(), call)

	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrToolNotFound)
}

func TestManager_Call_PropagatesToolError(t *testing.T) {
	manager := NewToolManager()
	tool := &fakeTool{name: "lookup", execErr: assert.AnError}
	manager.GetRegistry().Register(tool, false)

	call := message.NewToolCallMessage("call-1", "lookup", `{}`)
	_, err := manager.Call(context.Background(), call)

	require.Error(t, err)
	assert.ErrorIs(t, err, assert.AnError)
}

func TestRegistry_RegisterOwnedTool_RejectsBuiltinName(t *testing.T) {
	registry := NewToolRegistry()
	registry.Register(&fakeTool{name: "lookup"}, true)

	err := registry.RegisterOwnedTool(&fakeTool{name: "lookup"}, "plugin-1", true)

	require.Error(t, err)
}

func TestRegistry_RegisterOwnedTool_RejectsOtherOwner(t *testing.T) {
	registry := NewToolRegistry()

	require.NoError(t, registry.RegisterOwnedTool(&fakeTool{name: "lookup"}, "plugin-1", true))
	err := registry.RegisterOwnedTool(&fakeTool{name: "lookup"}, "plugin-2", true)

	require.Error(t, err)
}

func TestRegistry_UnregisterOwnedTools_RemovesOnlyOwnedTools(t *testing.T) {
	registry := NewToolRegistry()
	registry.Register(&fakeTool{name: "builtin"}, true)
	require.NoError(t, registry.RegisterOwnedTool(&fakeTool{name: "plugin-a"}, "plugin-1", true))
	require.NoError(t, registry.RegisterOwnedTool(&fakeTool{name: "plugin-b"}, "plugin-2", true))

	removed := registry.UnregisterOwnedTools("plugin-1")

	assert.Equal(t, []string{"plugin-a"}, removed)
	assert.Nil(t, registry.FindByName("plugin-a"))
	assert.NotNil(t, registry.FindByName("plugin-b"))
	assert.NotNil(t, registry.FindByName("builtin"))
}

func TestRegistry_AvailableCategories_IncludesPluginCategories(t *testing.T) {
	registry := NewToolRegistry()
	registry.RegisterPluginCategories("plugin-1", map[string]string{"tool:plugin:chat": "chat tools"})

	assert.Contains(t, registry.AvailableCategories(), "tool:plugin:chat")
}

func TestRegistry_MemoryToolsRequirePromotion(t *testing.T) {
	memoryTools := []string{"search_memory", "get_memory_context", "search_sessions", "get_session_summary"}

	namesOf := func(list []base.ITool[any, any]) map[string]bool {
		names := make(map[string]bool, len(list))
		for _, item := range list {
			names[item.GetName()] = true
		}
		return names
	}

	available := namesOf(toolRegistry.GetAvailableTools(nil))
	for _, name := range memoryTools {
		assert.False(t, available[name], "%s must stay hidden before promotion", name)
	}

	promoted := namesOf(toolRegistry.GetAvailableTools([]string{"search_memory"}))
	assert.True(t, promoted["search_memory"])
	assert.False(t, promoted["get_memory_context"])

	found := toolRegistry.Search([]string{"tool:memory"})
	foundNames := make([]string, len(found))
	for i, item := range found {
		foundNames[i] = item.Name
	}
	assert.ElementsMatch(t, memoryTools, foundNames)
}

func TestRegistry_CoreToolsAreAlwaysOn(t *testing.T) {
	coreTools := []string{
		"read_file",
		"list_directory",
		"get_directories",
		"search_files",
		"search_content",
		"write_file",
		"edit_file",
		"run_command",
	}

	available := map[string]bool{}
	for _, item := range toolRegistry.GetAvailableTools(nil) {
		available[item.GetName()] = true
	}

	for _, name := range coreTools {
		assert.True(t, available[name], "%s should be always-on", name)
	}
}
