package agent

import (
	"sync"

	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

type Agent struct {
	State      *State
	logger     *logger.Logger
	OnComplete func()

	callbackMu sync.RWMutex
}

func (a *Agent) completionCallback() func() {
	a.callbackMu.RLock()
	defer a.callbackMu.RUnlock()
	return a.OnComplete
}

func (a *Agent) clearCompletionCallback() {
	a.callbackMu.Lock()
	defer a.callbackMu.Unlock()
	a.OnComplete = nil
}

func (a *Agent) WithState(state *State) *Agent {
	a.State = state
	return a
}

func NewAgent(l *logger.Logger) *Agent {
	if l == nil {
		l = logger.NewLogger()
	}

	return &Agent{
		State: nil,

		logger: l,
	}
}
