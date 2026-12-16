package base

import "context"

type ITool[I, O any] interface {
	GetName() string
	GetDescription() string
	GetArgSchema() string
	GetCategories() []ToolCategory
	Execute(ctx context.Context, argRaw string) (string, error)
}
