package notification

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

type Manager struct {
	repo   *repositories.NotificationRepository
	logger *logger.Logger
}

func (m *Manager) Notify(ctx context.Context, notification *domains.Notification) {
	if m == nil || m.repo == nil || notification == nil {
		return
	}

	if notification.Level == "" {
		notification.Level = domains.NotificationLevelInfo
	}
	if err := m.repo.Create(ctx, notification); err != nil && m.logger != nil {
		m.logger.Warn("record notification failed", "err", err, "type", notification.Type)
	}
}

// @Injectable
func NewManager(repo *repositories.NotificationRepository, logger *logger.Logger) *Manager {
	return &Manager{
		repo:   repo,
		logger: logger,
	}
}
