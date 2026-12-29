package repositories

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/models"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/uptrace/bun"
)

type NotificationRepository struct {
	db *bun.DB
}

func (r *NotificationRepository) mapToModel(entity *domains.Notification) *models.Notification {
	return &models.Notification{
		ID:        entity.ID,
		Type:      entity.Type,
		Title:     entity.Title,
		Body:      entity.Body,
		Level:     entity.Level,
		Sender:    entity.Sender,
		IsRead:    entity.IsRead,
		Metadata:  entity.Metadata,
		CreatedAt: entity.CreatedAt,
	}
}

func (r *NotificationRepository) mapToDomain(model *models.Notification) *domains.Notification {
	return &domains.Notification{
		ID:        model.ID,
		Type:      model.Type,
		Title:     model.Title,
		Body:      model.Body,
		Level:     model.Level,
		Sender:    model.Sender,
		IsRead:    model.IsRead,
		Metadata:  model.Metadata,
		CreatedAt: model.CreatedAt,
	}
}

func (r *NotificationRepository) Create(ctx context.Context, entity *domains.Notification) error {
	if entity.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		entity.ID = id.String()
	}

	model := r.mapToModel(entity)
	if _, err := r.db.NewInsert().Model(model).Exec(ctx); err != nil {
		return err
	}

	entity.CreatedAt = model.CreatedAt
	return nil
}

const (
	defaultNotificationListLimit = 20
	maxNotificationListLimit     = 100
)

func (r *NotificationRepository) List(ctx context.Context, filter domains.NotificationFilter) ([]*domains.Notification, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = defaultNotificationListLimit
	}
	if limit > maxNotificationListLimit {
		limit = maxNotificationListLimit
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	var stored []*models.Notification
	query := r.db.NewSelect().
		Model(&stored).
		OrderExpr("created_at DESC, id DESC").
		Limit(int64(limit)).
		Offset(int64(offset))
	if filter.UnreadOnly {
		query = query.Where("is_read = ?", false)
	}

	if err := query.Scan(ctx); err != nil {
		return nil, err
	}

	notifications := make([]*domains.Notification, len(stored))
	for i, model := range stored {
		notifications[i] = r.mapToDomain(model)
	}

	return notifications, nil
}

func (r *NotificationRepository) UnreadCount(ctx context.Context) (int64, error) {
	count, err := r.db.NewSelect().
		Model((*models.Notification)(nil)).
		Where("is_read = ?", false).
		Count(ctx)
	return count, err
}

func (r *NotificationRepository) MarkRead(ctx context.Context, id string) error {
	result, err := r.db.NewUpdate().
		Model((*models.Notification)(nil)).
		Set("is_read = ?", true).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *NotificationRepository) MarkAllRead(ctx context.Context) (int64, error) {
	result, err := r.db.NewUpdate().
		Model((*models.Notification)(nil)).
		Set("is_read = ?", true).
		Where("is_read = ?", false).
		Exec(ctx)
	if err != nil {
		return 0, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return affected, nil
}

func (r *NotificationRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.NewDelete().
		Model((*models.Notification)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// @Injectable
func NewNotificationRepository(db *bun.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}
