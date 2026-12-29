package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/models"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/uptrace/bun"
)

type CronJobRepository struct {
	db *bun.DB
}

func (m *CronJobRepository) mapToModel(entity *domains.CronJob) *models.CronJob {
	return &models.CronJob{
		ID:          entity.ID,
		Name:        entity.Name,
		SessionID:   entity.SessionID,
		Prompt:      entity.Prompt,
		CronExpr:    entity.CronExpr,
		IsActive:    entity.IsActive,
		NextRunTime: entity.NextRunTime,
		LastRunTime: entity.LastRunTime,
	}
}

func (m *CronJobRepository) mapToDomain(model *models.CronJob) *domains.CronJob {
	return &domains.CronJob{
		ID:          model.ID,
		Name:        model.Name,
		SessionID:   model.SessionID,
		Prompt:      model.Prompt,
		CronExpr:    model.CronExpr,
		IsActive:    model.IsActive,
		NextRunTime: model.NextRunTime,
		LastRunTime: model.LastRunTime,
	}
}

func (m *CronJobRepository) Create(ctx context.Context, entity *domains.CronJob) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}

	model := m.mapToModel(entity)
	model.ID = id.String()
	if _, err := m.db.NewInsert().Model(model).Exec(ctx); err != nil {
		return err
	}

	entity.ID = model.ID
	return nil
}

func (m *CronJobRepository) GetByID(ctx context.Context, id string) (*domains.CronJob, error) {
	var model models.CronJob
	if err := m.db.NewSelect().Model(&model).Where("id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return m.mapToDomain(&model), nil
}

// List returns every cronjob, or only those of one session when sessionID is set.
func (m *CronJobRepository) List(ctx context.Context, sessionID string) ([]*domains.CronJob, error) {
	var stored []models.CronJob
	query := m.db.NewSelect().Model(&stored).OrderExpr("created_at ASC, id ASC")
	if sessionID != "" {
		query = query.Where("session_id = ?", sessionID)
	}

	if err := query.Scan(ctx); err != nil {
		return nil, err
	}

	entities := make([]*domains.CronJob, len(stored))
	for i := range stored {
		entities[i] = m.mapToDomain(&stored[i])
	}

	return entities, nil
}

func (m *CronJobRepository) ListDue(ctx context.Context, at time.Time) ([]*domains.CronJob, error) {
	var stored []models.CronJob
	if err := m.db.NewSelect().Model(&stored).
		Where("is_active = ?", true).
		Where("next_run_time IS NOT NULL AND next_run_time <= ?", at).
		OrderExpr("next_run_time ASC").
		Scan(ctx); err != nil {
		return nil, err
	}

	entities := make([]*domains.CronJob, len(stored))
	for i := range stored {
		entities[i] = m.mapToDomain(&stored[i])
	}

	return entities, nil
}

func (m *CronJobRepository) Update(ctx context.Context, entity *domains.CronJob) error {
	model := m.mapToModel(entity)
	result, err := m.db.NewUpdate().Model(model).
		Column("name", "session_id", "prompt", "cron_expr", "is_active", "next_run_time", "last_run_time").
		Set("updated_at = ?", time.Now()).
		WherePK().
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

func (m *CronJobRepository) Delete(ctx context.Context, id string) error {
	result, err := m.db.NewDelete().Model((*models.CronJob)(nil)).Where("id = ?", id).Exec(ctx)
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

// @Injectable
func NewCronJobRepository(db *bun.DB) *CronJobRepository {
	return &CronJobRepository{db: db}
}
