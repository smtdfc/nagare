package notification

import (
	"context"

	"github.com/smtdfc/nagare/core/datastore/database/repositories"
	"github.com/smtdfc/nagare/core/domains"
	"github.com/smtdfc/nagare/pkgs/logger"
)

// Manager persists notifications emitted by other domains. Notify never
// fails the caller: a notification is best-effort by design.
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
