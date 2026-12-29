package agent

import (
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/execution"
	messageutils "github.com/nagare-agent/nagare/v2/internal/messageutils"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider/adapters"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

type InvokeConfig struct {
	Model        string
	SystemPrompt string
	// MaxOutputTokens caps the response output. Zero means the
	// provider adapter default.
	MaxOutputTokens int

	EnableToolPromotion bool
}

func (a *Agent) Invoke(ctx *execution.Context, adapter adapters.Adapter, inputs []message.Message, config *InvokeConfig) (messageutils.MessageChannel, error) {
	if a.State == nil {
		return nil, apperrors.ErrAgentStateEmpty
	}

	if adapter == nil {
		return nil, apperrors.ErrAdapterNotFound
	}

	a.State.AppendMessages(inputs)
	outputChannel := make(chan message.Message)
	go func() {
		err := NewExecutor(ctx, a.logger).
			WithChannel(outputChannel).
			WithAdapter(adapter).
			WithState(a.State).
			WithConfig(config).
			Start()
		if err != nil {
			a.logger.Error("agent execution failed", "error", err)
		}

		if callback := a.completionCallback(); callback != nil {
			callback()
		}
	}()

	return outputChannel, nil
}
