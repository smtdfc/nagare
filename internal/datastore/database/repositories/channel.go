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

type ChannelRepository struct {
	db *bun.DB
}

func (m *ChannelRepository) mapToModel(entity *domains.Channel) *models.Channel {
	return &models.Channel{
		ID:            entity.ID,
		SessionID:     entity.SessionID,
		PluginID:      entity.PluginID,
		ExternalID:    entity.ExternalID,
		IsActive:      entity.IsActive,
		AllowMessages: entity.AllowMessages,
	}
}

func (m *ChannelRepository) mapToDomain(model *models.Channel) *domains.Channel {
	entity := &domains.Channel{
		ID:            model.ID,
		SessionID:     model.SessionID,
		PluginID:      model.PluginID,
		ExternalID:    model.ExternalID,
		IsActive:      model.IsActive,
		AllowMessages: model.AllowMessages,
	}
	if model.Session != nil {
		entity.SessionTitle = model.Session.Title
		entity.CurrentProviderID = model.Session.CurrentProviderID
		entity.CurrentModel = model.Session.CurrentModel
	}

	if model.Plugin != nil {
		entity.PluginName = model.Plugin.Name
	}

	return entity
}

func (m *ChannelRepository) Create(ctx context.Context, entity *domains.Channel) error {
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

func (m *ChannelRepository) GetByID(ctx context.Context, id string) (*domains.Channel, error) {
	var model models.Channel
	err := m.db.NewSelect().Model(&model).
		Relation("Session").
		Relation("Plugin").
		Where("ch.id = ?", id).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return m.mapToDomain(&model), nil
}

func (m *ChannelRepository) GetBySessionID(ctx context.Context, sessionID string) (*domains.Channel, error) {
	var model models.Channel
	err := m.db.NewSelect().Model(&model).
		Relation("Session").
		Relation("Plugin").
		Where("ch.session_id = ?", sessionID).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return m.mapToDomain(&model), nil
}

func (m *ChannelRepository) FindByPluginAndExternalID(ctx context.Context, pluginID, externalID string) (*domains.Channel, error) {
	var model models.Channel
	err := m.db.NewSelect().Model(&model).
		Where("plugin_id = ?", pluginID).
		Where("external_id = ?", externalID).
		Limit(1).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return m.mapToDomain(&model), nil
}

func (m *ChannelRepository) List(ctx context.Context) ([]*domains.Channel, error) {
	var stored []models.Channel
	err := m.db.NewSelect().Model(&stored).
		Relation("Session").
		Relation("Plugin").
		OrderExpr("ch.created_at ASC, ch.id ASC").
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	entities := make([]*domains.Channel, len(stored))
	for i := range stored {
		entities[i] = m.mapToDomain(&stored[i])
	}
	return entities, nil
}

func (m *ChannelRepository) Update(ctx context.Context, entity *domains.Channel) error {
	model := m.mapToModel(entity)
	result, err := m.db.NewUpdate().Model(model).
		Column("plugin_id", "external_id", "is_active", "allow_messages").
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

func (m *ChannelRepository) DeleteBySessionID(ctx context.Context, sessionID string) error {
	_, err := m.db.NewDelete().Model((*models.Channel)(nil)).Where("session_id = ?", sessionID).Exec(ctx)
	return err
}

// @Injectable
func NewChannelRepository(db *bun.DB) *ChannelRepository {
	return &ChannelRepository{db: db}
}
