package plugin

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/smtdfc/nagare/core/eventbus"
	"github.com/smtdfc/nagare/core/tool/base"
)

const callTimeout = 60 * time.Second

type Tool struct {
	name        string
	description string
	schema      string
	categories  []base.ToolCategory
	pluginID    string
	eventBus    *eventbus.EventBus
}

func NewTool(
	name string,
	schema string,
	description string,
	categories []string,
	pluginID string,
	bus *eventbus.EventBus,
) *Tool {
	converted := make([]base.ToolCategory, len(categories))
	copy(converted, categories)

	return &Tool{
		name:        name,
		description: description,
		schema:      schema,
		categories:  converted,
		pluginID:    pluginID,
		eventBus:    bus,
	}
}

func (t *Tool) GetName() string {
	return t.name
}

func (t *Tool) GetDescription() string {
	return t.description
}

func (t *Tool) GetArgSchema() string {
	return t.schema
}

func (t *Tool) GetCategories() []base.ToolCategory {
	return t.categories
}

func (t *Tool) Execute(ctx context.Context, args string) (string, error) {
	requestID := uuid.NewString()

	result := make(chan eventbus.PluginToolCallResultEventPayload, 1)
	subscription, err := t.eventBus.Subscribe(eventbus.PluginToolCallResultEvent, func(payload any) {
		switch value := payload.(type) {
		case eventbus.PluginToolCallResultEventPayload:
			if value.RequestID == requestID {
				result <- value
			}
		case *eventbus.PluginToolCallResultEventPayload:
			if value != nil && value.RequestID == requestID {
				result <- *value
			}
		}
	})
	if err != nil {
		return "{}", err
	}
	defer subscription.Unsubscribe()

	err = t.eventBus.Publish(eventbus.PluginToolCallEvent, eventbus.PluginToolCallEventPayload{
		RequestID: requestID,
		PluginID:  t.pluginID,
		Name:      t.name,
		Args:      args,
	})
	if err != nil {
		return "{}", err
	}

	timer := time.NewTimer(callTimeout)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return "{}", ctx.Err()
	case <-timer.C:
		return "{}", errors.New("plugin tool call timed out")
	case payload := <-result:
		if payload.Error != "" {
			return "{}", errors.New(payload.Error)
		}
		return payload.Result, nil
	}
}
