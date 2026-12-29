package adapters

import (
	"context"

	messageutils "github.com/nagare-agent/nagare/v2/internal/messageutils"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

// DefaultMaxOutputTokens is sent when no explicit per-response output
// budget is configured. It is large enough for agentic turns with
// reasoning and tool calls, without reserving a whole model context
// window against the account balance on prepaid providers.
const DefaultMaxOutputTokens = 16384

type InvokeConfig struct {
	Model string
	Tools []base.ITool[any, any]
	// MaxOutputTokens caps the response output. Zero means
	// DefaultMaxOutputTokens.
	MaxOutputTokens int
}

type Adapter interface {
	Invoke(ctx context.Context, inputs []message.Message, config *InvokeConfig) (messageutils.MessageChannel, error)
	GetModels(ctx context.Context) ([]string, error)
}
