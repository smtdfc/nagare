package conversation

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

type Invocation struct {
	ID         string
	SessionID  string
	Kind       string
	Model      string
	ProviderID string
	Context    context.Context
	StartedAt  time.Time
	Cancel     context.CancelFunc
}

type InvocationSpec struct {
	ID         string
	SessionID  string
	Kind       string
	Model      string
	ProviderID string
}

type InvocationRegistry struct {
	repo   *repositories.InvocationRepository
	logger *logger.Logger

	mu    sync.Mutex
	items map[string]*Invocation
}

func (r *InvocationRegistry) warn(message string, args ...any) {
	if r.logger != nil {
		r.logger.Warn(message, args...)
	}
}

func (r *InvocationRegistry) Start(parent context.Context, spec InvocationSpec) (*Invocation, error) {
	ctx, cancelFn := context.WithCancel(parent)

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exist := r.items[spec.ID]; exist {
		cancelFn()
		return nil, apperrors.ErrConversationProcessing
	}

	invocation := &Invocation{
		ID:         spec.ID,
		SessionID:  spec.SessionID,
		Kind:       spec.Kind,
		Model:      spec.Model,
		ProviderID: spec.ProviderID,
		Context:    ctx,
		StartedAt:  time.Now(),
		Cancel:     cancelFn,
	}

	if r.repo != nil {
		ledger := &domains.Invocation{
			ID:         spec.ID,
			SessionID:  spec.SessionID,
			Kind:       spec.Kind,
			Model:      spec.Model,
			ProviderID: spec.ProviderID,
		}
		if err := r.repo.CreateRunning(parent, ledger); err != nil {
			r.warn("create invocation ledger failed", "err", err, "invoke_id", spec.ID)
		}
	}

	r.items[spec.ID] = invocation

	return invocation, nil
}

func (r *InvocationRegistry) Cancel(id, sessionID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	invocation, exist := r.items[id]
	if !exist || invocation.SessionID != sessionID {
		return false
	}

	invocation.Cancel()
	return true
}

func (r *InvocationRegistry) Finish(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	invocation, exist := r.items[id]
	if !exist {
		return
	}

	invocation.Cancel()
	delete(r.items, id)
}

func (r *InvocationRegistry) FinishInvocation(invocation *Invocation) {
	if invocation == nil {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.items[invocation.ID] != invocation {
		return
	}

	invocation.Cancel()
	delete(r.items, invocation.ID)
}

func (r *InvocationRegistry) Complete(invocation *Invocation, status, errText string) {
	if invocation == nil {
		return
	}

	if r.repo != nil {
		if err := r.repo.Finalize(context.Background(), invocation.ID, status, errText); err != nil && !errors.Is(err, repositories.ErrNotFound) {
			r.warn("finalize invocation ledger failed", "err", err, "invoke_id", invocation.ID)
		}
	}

	r.FinishInvocation(invocation)
}

func (r *InvocationRegistry) MarkInterrupted(ctx context.Context) (int64, error) {
	if r == nil || r.repo == nil {
		return 0, nil
	}
	return r.repo.MarkRunningInterrupted(ctx)
}

// @Injectable
func NewInvocationRegistry(repo *repositories.InvocationRepository, logger *logger.Logger) *InvocationRegistry {
	return &InvocationRegistry{
		repo:   repo,
		logger: logger,
		items:  make(map[string]*Invocation),
	}
}
