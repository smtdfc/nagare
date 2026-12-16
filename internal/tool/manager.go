package tool

import (
	"context"

	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/tool/builtins"
	"github.com/smtdfc/nagare/pkgs/message"
)

type Manager struct {
}

func (t *Manager) Call(ctx context.Context, call *message.ToolCallMessage) (string, error) {
	toolName := call.Name
	registry := t.GetRegistry()

	tool := registry.FindByName(toolName)
	if tool == nil {
		return "", apperrors.ErrToolNotFound
	}
	result, err := tool.Execute(ctx, call.RawArguments)
	if err != nil {
		return "", err
	}

	return result, nil
}

func (t *Manager) GetRegistry() *Registry {
	return toolRegistry
}

func (t *Manager) SearchTools(categories []string) []builtins.SearchToolMatch {
	return t.GetRegistry().Search(categories)
}

// @Injectable
func NewToolManager() *Manager {

	return &Manager{}
}
