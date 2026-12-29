package memory

import (
	"context"
	"errors"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

type Manager struct {
	messageRepo *repositories.MessageRepository
	sessionRepo *repositories.SessionRepository
}

func (m *Manager) SearchMemory(ctx context.Context, filter domains.MemoryFilter) ([]*domains.MemoryHit, error) {
	return m.messageRepo.SearchMemory(ctx, filter)
}

func (m *Manager) GetContextAround(ctx context.Context, messageID string, before, after int) ([]message.Message, error) {
	messages, err := m.messageRepo.GetContextAround(ctx, messageID, before, after)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrMemoryMessageNotFound
	}
	return messages, err
}

func (m *Manager) GetLatestSummary(ctx context.Context, sessionID string) (string, error) {
	return m.messageRepo.GetLatestSummary(ctx, sessionID)
}

func (m *Manager) SearchSessions(ctx context.Context, query string, limit int) ([]*domains.SessionSearchHit, error) {
	return m.sessionRepo.SearchSessions(ctx, query, limit)
}

// @Injectable
func NewManager(messageRepo *repositories.MessageRepository, sessionRepo *repositories.SessionRepository) *Manager {
	return &Manager{
		messageRepo: messageRepo,
		sessionRepo: sessionRepo,
	}
}
