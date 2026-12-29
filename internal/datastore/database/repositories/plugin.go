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

type PluginRepository struct {
	db *bun.DB
}

func (m *PluginRepository) mapToModel(entity *domains.Plugin) *models.Plugin {
	return &models.Plugin{
		ID:              entity.ID,
		PackageName:     entity.PackageName,
		Name:            entity.Name,
		Author:          entity.Author,
		Features:        entity.FeaturesString(),
		Version:         entity.Version,
		Bin:             entity.Bin,
		BinChecksum:     entity.BinChecksum,
		SignatureStatus: entity.SignatureStatus,
		IsActive:        entity.IsActive,
		LastStatus:      entity.LastStatus,
	}
}

func (m *PluginRepository) mapToDomain(model *models.Plugin) *domains.Plugin {
	return &domains.Plugin{
		ID:              model.ID,
		PackageName:     model.PackageName,
		Name:            model.Name,
		Author:          model.Author,
		Features:        domains.ParseFeatures(model.Features),
		Version:         model.Version,
		Bin:             model.Bin,
		BinChecksum:     model.BinChecksum,
		SignatureStatus: model.SignatureStatus,
		IsActive:        model.IsActive,
		LastStatus:      model.LastStatus,
	}
}

func (m *PluginRepository) Create(ctx context.Context, entity *domains.Plugin) error {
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

func (m *PluginRepository) GetByID(ctx context.Context, id string) (*domains.Plugin, error) {
	var model models.Plugin
	if err := m.db.NewSelect().Model(&model).Where("id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return m.mapToDomain(&model), nil
}

func (m *PluginRepository) GetByPackageName(ctx context.Context, packageName string) (*domains.Plugin, error) {
	var model models.Plugin
	if err := m.db.NewSelect().Model(&model).Where("package_name = ?", packageName).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return m.mapToDomain(&model), nil
}

func (m *PluginRepository) List(ctx context.Context) ([]*domains.Plugin, error) {
	var stored []models.Plugin
	if err := m.db.NewSelect().Model(&stored).OrderExpr("created_at ASC, id ASC").Scan(ctx); err != nil {
		return nil, err
	}

	entities := make([]*domains.Plugin, len(stored))
	for i := range stored {
		entities[i] = m.mapToDomain(&stored[i])
	}

	return entities, nil
}

func (m *PluginRepository) ListActive(ctx context.Context) ([]*domains.Plugin, error) {
	var stored []models.Plugin
	if err := m.db.NewSelect().Model(&stored).Where("is_active = ?", true).OrderExpr("created_at ASC, id ASC").Scan(ctx); err != nil {
		return nil, err
	}

	entities := make([]*domains.Plugin, len(stored))
	for i := range stored {
		entities[i] = m.mapToDomain(&stored[i])
	}

	return entities, nil
}

func (m *PluginRepository) Update(ctx context.Context, entity *domains.Plugin) error {
	model := m.mapToModel(entity)
	result, err := m.db.NewUpdate().Model(model).
		Column("package_name", "name", "author", "features", "version", "bin", "bin_checksum", "signature_status", "is_active", "last_status").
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

func (m *PluginRepository) Delete(ctx context.Context, id string) error {
	result, err := m.db.NewDelete().Model((*models.Plugin)(nil)).Where("id = ?", id).Exec(ctx)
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
func NewPluginRepository(db *bun.DB) *PluginRepository {
	return &PluginRepository{db: db}
}
