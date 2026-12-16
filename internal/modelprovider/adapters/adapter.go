package adapters

import (
	"context"

	messageutils "github.com/smtdfc/nagare/core/messageutils"
	"github.com/smtdfc/nagare/core/tool/base"
	"github.com/smtdfc/nagare/pkgs/message"
)

type InvokeConfig struct {
	Model string
	Tools []base.ITool[any, any]
}

type Adapter interface {
	Invoke(ctx context.Context, inputs []message.Message, config *InvokeConfig) (messageutils.MessageChannel, error)
	GetModels(ctx context.Context) ([]string, error)
}
