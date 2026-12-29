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

type ResourceRepository struct {
	db *bun.DB
}

func (r *ResourceRepository) mapToModel(entity *domains.Resource) *models.Resource {
	return &models.Resource{
		ID:           entity.ID,
		Kind:         entity.Kind,
		Origin:       entity.Origin,
		StorageKey:   entity.StorageKey,
		OriginalName: entity.OriginalName,
		MimeType:     entity.MimeType,
		SizeBytes:    entity.SizeBytes,
		SHA256:       entity.SHA256,
		Width:        entity.Width,
		Height:       entity.Height,
		Metadata:     entity.Metadata,
		CreatedAt:    entity.CreatedAt,
		DeletedAt:    entity.DeletedAt,
	}
}

func (r *ResourceRepository) mapToDomain(model *models.Resource) *domains.Resource {
	return &domains.Resource{
		ID:           model.ID,
		Kind:         model.Kind,
		Origin:       model.Origin,
		StorageKey:   model.StorageKey,
		OriginalName: model.OriginalName,
		MimeType:     model.MimeType,
		SizeBytes:    model.SizeBytes,
		SHA256:       model.SHA256,
		Width:        model.Width,
		Height:       model.Height,
		Metadata:     model.Metadata,
		CreatedAt:    model.CreatedAt,
		DeletedAt:    model.DeletedAt,
	}
}

func (r *ResourceRepository) Create(ctx context.Context, entity *domains.Resource) error {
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

func (r *ResourceRepository) GetByID(ctx context.Context, id string) (*domains.Resource, error) {
	var model models.Resource
	err := r.db.NewSelect().
		Model(&model).
		Where("id = ?", id).
		Where("deleted_at IS NULL").
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return r.mapToDomain(&model), nil
}

func (r *ResourceRepository) SoftDelete(ctx context.Context, id string) error {
	now := time.Now().UTC()
	result, err := r.db.NewUpdate().
		Model((*models.Resource)(nil)).
		Set("deleted_at = ?", now).
		Where("id = ?", id).
		Where("deleted_at IS NULL").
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

// @Injectable
func NewResourceRepository(db *bun.DB) *ResourceRepository {
	return &ResourceRepository{db: db}
}
