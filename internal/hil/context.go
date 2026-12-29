package hil

import (
	"context"
	"errors"

	"github.com/nagare-agent/nagare/v2/internal/eventbus"
)

var (
	ErrActionDenied        = errors.New("hil: action denied")
	ErrApprovalUnavailable = errors.New("hil: approval unavailable")
)

type requestContextKey struct{}

type requestContext struct {
	manager   *Manager
	sessionID string
	invokeID  string
}

func WithManager(ctx context.Context, manager *Manager, sessionID, invokeID string) context.Context {
	return context.WithValue(ctx, requestContextKey{}, &requestContext{
		manager:   manager,
		sessionID: sessionID,
		invokeID:  invokeID,
	})
}

func Request(ctx context.Context, prompt string) (eventbus.Approval, error) {
	value, ok := ctx.Value(requestContextKey{}).(*requestContext)
	if !ok || value.manager == nil {
		return eventbus.Approval{}, ErrApprovalUnavailable
	}

	approval, err := value.manager.Request(ctx, value.sessionID, value.invokeID, prompt)
	if err != nil {
		return eventbus.Approval{}, err
	}
	if !approval.Approved {
		return eventbus.Approval{}, ErrActionDenied
	}

	return approval, nil
}
