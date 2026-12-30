package hil

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/internal/queues"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

type pendingApproval struct {
	result    chan eventbus.Approval
	sessionID string
	pluginID  string
	channelID string
}

func (p *pendingApproval) accepts(approval eventbus.Approval) bool {
	if approval.PluginID != "" {
		return p.pluginID != "" &&
			approval.PluginID == p.pluginID &&
			approval.ChannelID == p.channelID &&
			approval.SessionID == p.sessionID
	}
	return approval.SessionID == p.sessionID
}

const defaultTimeout = 5 * time.Minute

type Manager struct {
	logger      *logger.Logger
	eventBus    *eventbus.EventBus
	queue       queues.ConversationMessageQueue
	pluginQueue queues.PluginMessageQueue
	sessionRepo *repositories.SessionRepository
	channelRepo *repositories.ChannelRepository
	timeout     time.Duration

	mu        sync.Mutex
	pending   map[string]*pendingApproval
	startOnce sync.Once
	startErr  error
	sub       *eventbus.Subscription
}

func (m *Manager) startWorker() error {
	m.startOnce.Do(func() {
		m.sub, m.startErr = m.eventBus.Subscribe(eventbus.ApprovalEvent, m.dispatch)
	})
	return m.startErr
}

func (m *Manager) dispatch(payload any) {
	var approval eventbus.Approval
	switch value := payload.(type) {
	case eventbus.Approval:
		approval = value
	case *eventbus.Approval:
		if value == nil {
			return
		}
		approval = *value
	default:
		return
	}

	m.mu.Lock()
	pending := m.pending[approval.RequestID]
	m.mu.Unlock()
	if pending == nil || !pending.accepts(approval) {
		if m.logger != nil {
			m.logger.Warn("dropped approval with mismatched principal", "request_id", approval.RequestID, "plugin_id", approval.PluginID, "session_id", approval.SessionID)
		}
		return
	}

	select {
	case pending.result <- approval:
	default:
	}
}

func (m *Manager) Request(
	ctx context.Context,
	sessionID string,
	invokeID string,
	prompt string,
) (eventbus.Approval, error) {
	if err := m.startWorker(); err != nil {
		return eventbus.Approval{}, err
	}

	requestID := uuid.NewString()
	result := make(chan eventbus.Approval, 1)

	pluginID, channelID := m.resolvePluginTarget(ctx, sessionID)

	m.mu.Lock()
	m.pending[requestID] = &pendingApproval{
		result:    result,
		sessionID: sessionID,
		pluginID:  pluginID,
		channelID: channelID,
	}
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.pending, requestID)
		m.mu.Unlock()
	}()

	request := message.NewHumanApprovalRequestMessage(requestID, prompt)
	request.SetInvokeID(invokeID)

	if err := m.queue.Push(ctx, queues.ConversationMessageChunk{
		InvokeID:  invokeID,
		SessionID: sessionID,
		Role:      eventbus.ConversationRoleUser,
		Chunk:     request,
	}); err != nil {
		return eventbus.Approval{}, err
	}

	if m.pluginQueue != nil {
		if err := m.pluginQueue.Push(ctx, queues.PluginConversationChunk{
			InvokeID:  invokeID,
			SessionID: sessionID,
			ChannelID: channelID,
			PluginID:  pluginID,
			Role:      eventbus.ConversationRoleUser,
			Chunk:     request,
		}); err != nil && m.logger != nil {
			m.logger.Warn("queue plugin approval chunk failed", "err", err, "session_id", sessionID)
		}
	}

	timer := time.NewTimer(m.timeout)
	defer timer.Stop()

	select {
	case approval := <-result:
		return approval, nil
	case <-timer.C:
		return eventbus.Approval{}, apperrors.ErrApprovalTimeout
	case <-ctx.Done():
		return eventbus.Approval{}, ctx.Err()
	}
}

func (m *Manager) validateApproval(approval eventbus.Approval) error {
	m.mu.Lock()
	pending := m.pending[approval.RequestID]
	m.mu.Unlock()

	if pending == nil {
		return apperrors.ErrApprovalRequestNotFound
	}
	if !pending.accepts(approval) {
		return apperrors.ErrApprovalPrincipalMismatch
	}
	return nil
}

func (m *Manager) Respond(_ context.Context, approval eventbus.Approval) error {
	if err := m.validateApproval(approval); err != nil {
		return err
	}
	return m.eventBus.Publish(eventbus.ApprovalEvent, approval)
}

func (m *Manager) RespondFromPlugin(_ context.Context, pluginID, channelID, sessionID string, approval eventbus.Approval) error {
	approval.PluginID = pluginID
	approval.ChannelID = channelID
	approval.SessionID = sessionID
	if err := m.validateApproval(approval); err != nil {
		return err
	}
	return m.eventBus.Publish(eventbus.ApprovalEvent, approval)
}

func (m *Manager) Close() {
	if m.sub != nil {
		m.sub.Unsubscribe()
	}
	m.mu.Lock()
	m.pending = make(map[string]*pendingApproval)
	m.mu.Unlock()
}

func (m *Manager) resolvePluginTarget(ctx context.Context, sessionID string) (string, string) {
	pluginID := ""
	if m.sessionRepo != nil {
		if session, err := m.sessionRepo.GetByID(ctx, sessionID); err == nil {
			pluginID = session.PluginID
		} else if !errors.Is(err, repositories.ErrNotFound) && m.logger != nil {
			m.logger.Warn("load session for plugin target failed", "session_id", sessionID, "err", err)
		}
	}

	channelID := ""
	if m.channelRepo != nil {
		if channel, err := m.channelRepo.GetBySessionID(ctx, sessionID); err == nil && channel != nil {
			channelID = channel.ExternalID
			if pluginID == "" {
				pluginID = channel.PluginID
			}
		} else if err != nil && !errors.Is(err, repositories.ErrNotFound) && m.logger != nil {
			m.logger.Warn("load channel for plugin target failed", "session_id", sessionID, "err", err)
		}
	}

	return pluginID, channelID
}

// @Injectable
func NewManager(
	log *logger.Logger,
	eventBus *eventbus.EventBus,
	queue queues.ConversationMessageQueue,
	pluginQueue queues.PluginMessageQueue,
	sessionRepo *repositories.SessionRepository,
	channelRepo *repositories.ChannelRepository,
) *Manager {
	ttl := defaultTimeout

	return &Manager{
		logger:      log,
		eventBus:    eventBus,
		queue:       queue,
		pluginQueue: pluginQueue,
		sessionRepo: sessionRepo,
		channelRepo: channelRepo,
		timeout:     ttl,
		pending:     make(map[string]*pendingApproval),
	}
}
