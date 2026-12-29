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

type McpServerRepository struct {
	db *bun.DB
}

func (m *McpServerRepository) mapToModel(entity *domains.McpServer) *models.McpServer {
	return &models.McpServer{
		ID:             entity.ID,
		Name:           entity.Name,
		Transport:      entity.Transport,
		Command:        entity.Command,
		Args:           entity.Args,
		Env:            entity.Env,
		Cwd:            entity.Cwd,
		URL:            entity.URL,
		Headers:        entity.Headers,
		Categories:     entity.Categories,
		ApprovalPolicy: entity.ApprovalPolicy,
		Enabled:        entity.Enabled,
	}
}

func (m *McpServerRepository) mapToDomain(model *models.McpServer) *domains.McpServer {
	return &domains.McpServer{
		ID:             model.ID,
		Name:           model.Name,
		Transport:      model.Transport,
		Command:        model.Command,
		Args:           model.Args,
		Env:            model.Env,
		Cwd:            model.Cwd,
		URL:            model.URL,
		Headers:        model.Headers,
		Categories:     model.Categories,
		ApprovalPolicy: model.ApprovalPolicy,
		Enabled:        model.Enabled,
	}
}

func (m *McpServerRepository) Create(ctx context.Context, entity *domains.McpServer) error {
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

func (m *McpServerRepository) GetByID(ctx context.Context, id string) (*domains.McpServer, error) {
	var model models.McpServer
	err := m.db.NewSelect().Model(&model).Where("id = ?", id).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return m.mapToDomain(&model), nil
}

func (m *McpServerRepository) GetByName(ctx context.Context, name string) (*domains.McpServer, error) {
	var model models.McpServer
	err := m.db.NewSelect().Model(&model).Where("name = ?", name).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return m.mapToDomain(&model), nil
}

func (m *McpServerRepository) List(ctx context.Context) ([]*domains.McpServer, error) {
	var stored []models.McpServer
	err := m.db.NewSelect().Model(&stored).OrderExpr("created_at ASC, id ASC").Scan(ctx)
	if err != nil {
		return nil, err
	}

	entities := make([]*domains.McpServer, len(stored))
	for i := range stored {
		entities[i] = m.mapToDomain(&stored[i])
	}
	return entities, nil
}

func (m *McpServerRepository) Update(ctx context.Context, entity *domains.McpServer) error {
	model := m.mapToModel(entity)
	result, err := m.db.NewUpdate().Model(model).
		Column("name", "transport", "command", "args", "env", "cwd", "url", "headers", "categories", "approval_policy", "enabled").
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

func (m *McpServerRepository) Delete(ctx context.Context, id string) error {
	result, err := m.db.NewDelete().Model((*models.McpServer)(nil)).Where("id = ?", id).Exec(ctx)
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
func NewMcpServerRepository(db *bun.DB) *McpServerRepository {
	return &McpServerRepository{db: db}
}
