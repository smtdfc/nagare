package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/models"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/uptrace/bun"
)

type InvocationRepository struct {
	db *bun.DB
}

func mapInvocationToDomain(model *models.Invocation) *domains.Invocation {
	return &domains.Invocation{
		ID:         model.ID,
		SessionID:  model.SessionID,
		Kind:       model.Kind,
		Status:     model.Status,
		Model:      model.Model,
		ProviderID: model.ProviderID,
		Error:      model.Error,
		CreatedAt:  model.CreatedAt,
		StartedAt:  model.StartedAt,
		FinishedAt: model.FinishedAt,
		LastSeq:    model.LastSeq,
	}
}

func (r *InvocationRepository) mapToDomain(model *models.Invocation) *domains.Invocation {
	return mapInvocationToDomain(model)
}

func (r *InvocationRepository) CreateRunning(ctx context.Context, entity *domains.Invocation) error {
	now := time.Now().UTC()
	entity.Status = domains.InvocationStatusRunning
	entity.StartedAt = &now

	model := &models.Invocation{
		ID:         entity.ID,
		SessionID:  entity.SessionID,
		Kind:       entity.Kind,
		Status:     entity.Status,
		Model:      entity.Model,
		ProviderID: entity.ProviderID,
		StartedAt:  entity.StartedAt,
	}

	if _, err := r.db.NewInsert().Model(model).Exec(ctx); err != nil {
		return err
	}

	entity.CreatedAt = model.CreatedAt
	return nil
}

func (r *InvocationRepository) Finalize(ctx context.Context, id, status, errorText string) error {
	now := time.Now().UTC()
	result, err := r.db.NewUpdate().
		Model((*models.Invocation)(nil)).
		Set("status = ?", status).
		Set("error = ?", errorText).
		Set("finished_at = ?", now).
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

func (r *InvocationRepository) GetActiveBySession(ctx context.Context, sessionID string) (*domains.Invocation, error) {
	var model models.Invocation
	err := r.db.NewSelect().
		Model(&model).
		Where("session = ?", sessionID).
		Where("status = ?", domains.InvocationStatusRunning).
		OrderExpr("created_at DESC, id DESC").
		Limit(1).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return r.mapToDomain(&model), nil
}

func (r *InvocationRepository) MarkRunningInterrupted(ctx context.Context) (int64, error) {
	now := time.Now().UTC()
	result, err := r.db.NewUpdate().
		Model((*models.Invocation)(nil)).
		Set("status = ?", domains.InvocationStatusInterrupted).
		Set("error = ?", "process restarted").
		Set("finished_at = ?", now).
		Where("status = ?", domains.InvocationStatusRunning).
		Exec(ctx)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

// @Injectable
func NewInvocationRepository(db *bun.DB) *InvocationRepository {
	return &InvocationRepository{db: db}
}
