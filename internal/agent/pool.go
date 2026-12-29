package agent

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/configuration"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

type Pool struct {
	agents              chan *Agent
	enableToolPromotion bool
}

func (p *Pool) ToolPromotionEnabled() bool {
	return p != nil && p.enableToolPromotion
}

func (p *Pool) Acquire(ctx context.Context) (*Agent, error) {
	select {
	case a := <-p.agents:
		a.State = NewState()
		return a, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *Pool) Release(a *Agent) {
	if a == nil {
		return
	}
	a.State = NewState()
	a.clearCompletionCallback()
	select {
	case p.agents <- a:
	default:
	}
}

// @Injectable
func NewAgentPool(config *configuration.Configuration, logger *logger.Logger) *Pool {
	poolSize := 20
	enableToolPromotion := false
	if config != nil {
		if config.AgentPoolSize > 0 {
			poolSize = config.AgentPoolSize
		}
		enableToolPromotion = config.EnableToolPromotion
	}

	p := &Pool{
		agents:              make(chan *Agent, poolSize),
		enableToolPromotion: enableToolPromotion,
	}
	for i := 0; i < poolSize; i++ {
		p.agents <- NewAgent(logger)
	}
	return p
}
