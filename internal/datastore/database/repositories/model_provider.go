package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/models"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/uptrace/bun"
)

type ModelProviderRepository struct {
	db *bun.DB
}

func (m *ModelProviderRepository) mapToModel(entity *domains.ModelProvider) *models.ModelProvider {
	var comp models.ModelProviderCompatible
	if entity.Compatible == domains.OpenAI {
		comp = models.OpenAI
	}

	manualModels := entity.Models
	if manualModels == nil {
		manualModels = []string{}
	}
	encoded, err := json.Marshal(manualModels)
	if err != nil {
		slog.Warn("encode model provider manual models failed", "provider_id", entity.ID, "err", err)
		encoded = []byte("[]")
	}

	return &models.ModelProvider{
		ID:           entity.ID,
		Name:         entity.Name,
		BaseURL:      entity.BaseURL,
		ApiKey:       entity.APIKey,
		Compatible:   comp,
		ManualModels: string(encoded),
	}
}

func (m *ModelProviderRepository) mapToDomain(model *models.ModelProvider) *domains.ModelProvider {
	var compatible domains.ModelProviderCompatible
	switch model.Compatible {
	case models.OpenAI:
		compatible = domains.OpenAI
	default:
		compatible = domains.OpenAI
	}

	var manualModels []string
	if model.ManualModels != "" {
		if err := json.Unmarshal([]byte(model.ManualModels), &manualModels); err != nil {
			slog.Warn("decode model provider manual models failed", "provider_id", model.ID, "err", err)
		}
	}

	return &domains.ModelProvider{
		ID:         model.ID,
		Name:       model.Name,
		BaseURL:    model.BaseURL,
		APIKey:     model.ApiKey,
		Compatible: compatible,
		Models:     manualModels,
	}
}

func (m *ModelProviderRepository) Create(ctx context.Context, entity *domains.ModelProvider) error {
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

func (m *ModelProviderRepository) GetByID(ctx context.Context, id string) (*domains.ModelProvider, error) {
	var model models.ModelProvider
	if err := m.db.NewSelect().Model(&model).Where("id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return m.mapToDomain(&model), nil
}

func (m *ModelProviderRepository) List(ctx context.Context) ([]*domains.ModelProvider, error) {
	var stored []models.ModelProvider
	if err := m.db.NewSelect().Model(&stored).OrderExpr("created_at ASC, id ASC").Scan(ctx); err != nil {
		return nil, err
	}

	entities := make([]*domains.ModelProvider, len(stored))
	for i := range stored {
		entities[i] = m.mapToDomain(&stored[i])
	}
	return entities, nil
}

func (m *ModelProviderRepository) Update(ctx context.Context, entity *domains.ModelProvider) error {
	model := m.mapToModel(entity)
	result, err := m.db.NewUpdate().Model(model).
		Column("name", "base_url", "api_key", "compatible", "manual_models").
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

func (m *ModelProviderRepository) Delete(ctx context.Context, id string) error {
	result, err := m.db.NewDelete().Model((*models.ModelProvider)(nil)).Where("id = ?", id).Exec(ctx)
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
func NewModelProviderRepository(db *bun.DB) *ModelProviderRepository {
	return &ModelProviderRepository{db: db}
}
