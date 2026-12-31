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

type SessionRepository struct {
	db *bun.DB
}

func (m *SessionRepository) mapTypeToModel(sessionType domains.SessionType) models.SessionType {
	switch sessionType {
	case domains.PluginSession:
		return models.PluginSession
	default:
		return models.UserSession
	}
}

func (m *SessionRepository) mapTypeToDomain(sessionType models.SessionType) domains.SessionType {
	switch sessionType {
	case models.PluginSession:
		return domains.PluginSession
	default:
		return domains.UserSession
	}
}

func (m *SessionRepository) mapToModel(entity *domains.Session) *models.Session {
	sessionType := m.mapTypeToModel(entity.Type)

	return &models.Session{
		ID:                entity.ID,
		Title:             entity.Title,
		Type:              sessionType,
		PluginID:          entity.PluginID,
		CurrentModel:      entity.CurrentModel,
		CurrentProviderID: entity.CurrentProviderID,
	}
}

func (m *SessionRepository) mapToDomain(model *models.Session) *domains.Session {
	sessionType := m.mapTypeToDomain(model.Type)

	return &domains.Session{
		ID:                model.ID,
		Title:             model.Title,
		Type:              sessionType,
		PluginID:          model.PluginID,
		CurrentModel:      model.CurrentModel,
		CurrentProviderID: model.CurrentProviderID,
	}
}

func (m *SessionRepository) Create(ctx context.Context, entity *domains.Session) error {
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

func (m *SessionRepository) GetByID(ctx context.Context, id string) (*domains.Session, error) {
	var model models.Session
	if err := m.db.NewSelect().Model(&model).Where("id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return m.mapToDomain(&model), nil
}

func (m *SessionRepository) ListByType(ctx context.Context, sessionType domains.SessionType) ([]*domains.Session, error) {
	var stored []models.Session
	query := m.db.NewSelect().Model(&stored).OrderExpr("created_at ASC, id ASC")
	if sessionType != "" {
		query = query.Where("type = ?", m.mapTypeToModel(sessionType))
	}
	if err := query.Scan(ctx); err != nil {
		return nil, err
	}

	entities := make([]*domains.Session, len(stored))
	for i := range stored {
		entities[i] = m.mapToDomain(&stored[i])
	}
	return entities, nil
}

func (m *SessionRepository) Update(ctx context.Context, entity *domains.Session) error {
	model := m.mapToModel(entity)
	result, err := m.db.NewUpdate().Model(model).
		Column("title", "type", "plugin_id", "current_model", "current_provider").
		Set("updated_at = ?", time.Now()).
		WherePK().
		Exec(ctx)
	if err != nil {
		return err
	}

	return ensureAffected(result)
}

func (m *SessionRepository) Delete(ctx context.Context, id string) error {
	result, err := m.db.NewDelete().Model((*models.Session)(nil)).Where("id = ?", id).Exec(ctx)
	if err != nil {
		return err
	}

	return ensureAffected(result)
}

// @Injectable
func NewSessionRepository(db *bun.DB) *SessionRepository {
	return &SessionRepository{db: db}
}
