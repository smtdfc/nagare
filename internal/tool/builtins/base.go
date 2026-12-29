package builtins

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/invopop/jsonschema"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/pkgs/helpers"
)

type ToolCallback[I, O any] = func(ctx context.Context, input *I) (O, error)

type BaseBuiltInTool[I, O any] struct {
	name        string
	description string
	callback    ToolCallback[I, O]
	categories  []base.ToolCategory

	schemaOnce sync.Once
	argSchema  string
}

func (t *BaseBuiltInTool[I, O]) GetName() string {
	return t.name
}

func (t *BaseBuiltInTool[I, O]) GetDescription() string {
	return t.description
}

func (t *BaseBuiltInTool[I, O]) GetArgSchema() string {
	t.schemaOnce.Do(func() {
		var r I
		reflector := &jsonschema.Reflector{
			DoNotReference: true,
		}
		schema := reflector.Reflect(&r)
		// The dialect URL and generated $id are pure token overhead in
		// every tool declaration sent to the provider; drop both.
		schema.ID = ""
		schema.Version = ""

		data, err := json.Marshal(schema)
		if err != nil {
			t.argSchema = "{}"
			return
		}
		t.argSchema = string(data)
	})
	return t.argSchema
}

func (t *BaseBuiltInTool[I, O]) Execute(ctx context.Context, argRaw string) (string, error) {
	args, err := helpers.UnmarshalJson[I](argRaw)
	if err != nil {
		return "{}", apperrors.ErrToolArgsIncorrect
	}

	result, err := t.callback(ctx, args)
	if err != nil {
		return "{}", err
	}

	resultJson, err := helpers.MarshalJson(&result)
	if err != nil {
		return "{}", apperrors.ErrMarshalToolResultFailed
	}

	return resultJson, nil
}

func (t *BaseBuiltInTool[I, O]) GetCategories() []base.ToolCategory {
	return t.categories
}

func DefineTool[I, O any](name, description string, cb ToolCallback[I, O], categories []base.ToolCategory) base.ITool[I, O] {
	return &BaseBuiltInTool[I, O]{
		name:        name,
		description: description,
		callback:    cb,
		categories:  categories,
	}
}
