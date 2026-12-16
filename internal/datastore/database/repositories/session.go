package repositories

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/smtdfc/nagare/core/datastore/database/models"
	"github.com/smtdfc/nagare/core/domains"
	"github.com/smtdfc/nagare/pkgs/message"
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

const historyPageSize = 50

func (m *SessionRepository) loadSessionWithMessages(
	ctx context.Context,
	id string,
	sessionType domains.SessionType,
) (*models.Session, []*models.Message, error) {
	var model models.Session
	query := m.db.NewSelect().Model(&model).
		Relation("Messages", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Where("archived_at IS NULL").OrderExpr("created_at ASC, seq ASC, id ASC")
		}).
		Where("id = ?", id)
	if sessionType != "" {
		query = query.Where("type = ?", m.mapTypeToModel(sessionType))
	}

	if err := query.Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, ErrNotFound
		}
		return nil, nil, err
	}

	return &model, model.Messages, nil
}

func (m *SessionRepository) GetByIDWithMessages(
	ctx context.Context,
	id string,
	cursor *string,
	sessionType domains.SessionType,
) (*domains.Session, []message.Message, error) {
	model, rows, err := m.loadSessionWithMessages(ctx, id, sessionType)
	if err != nil {
		return nil, nil, err
	}

	if cursor != nil {
		index := -1
		for i, row := range rows {
			if row.ID == *cursor {
				index = i
				break
			}
		}
		if index == -1 {
			return nil, nil, ErrMessageCursorNotFound
		}
		rows = rows[:index]
	}

	if len(rows) > historyPageSize {
		rows = rows[len(rows)-historyPageSize:]
	}

	messages, err := DecodeMessages(rows)
	if err != nil {
		return nil, nil, err
	}
	return m.mapToDomain(model), messages, nil
}

func (m *SessionRepository) GetAllMessages(
	ctx context.Context,
	id string,
	sessionType domains.SessionType,
) (*domains.Session, []message.Message, error) {
	model, rows, err := m.loadSessionWithMessages(ctx, id, sessionType)
	if err != nil {
		return nil, nil, err
	}

	messages, err := DecodeMessages(rows)
	if err != nil {
		return nil, nil, err
	}
	return m.mapToDomain(model), messages, nil
}

func (m *SessionRepository) GetRecentMessages(ctx context.Context, sessionID string, limit int) ([]message.Message, error) {
	if limit <= 0 {
		return nil, nil
	}

	// Only model-input types belong in the invoke window; reasoning and
	// notice messages are UI-only and would crowd out real conversation.
	var recent []*models.Message
	err := m.db.NewSelect().
		Model(&recent).
		Where("session = ?", sessionID).
		Where("archived_at IS NULL").
		Where("type IN (?, ?, ?, ?)",
			string(message.Text),
			string(message.ToolCall),
			string(message.ToolCallResult),
			string(message.CronJobTrigger)).
		OrderExpr("created_at DESC").
		Limit(int64(limit)).
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	var promoted []*models.Message
	err = m.db.NewSelect().
		Model(&promoted).
		Where("session = ?", sessionID).
		Where("archived_at IS NULL").
		Where("type = ?", string(message.ToolPromote)).
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	return DecodeMessages(mergeMessageRows(recent, promoted))
}

// GetChatSnapshot returns the recent live window plus the session's active
// invocation. With afterSeq set it returns only the messages of the latest
// invocation newer than that sequence, so a reconnecting client can fill
// the gap from the database instead of trusting socket delivery.
func (m *SessionRepository) GetChatSnapshot(ctx context.Context, sessionID string, afterSeq *int64) ([]message.Message, *domains.Invocation, error) {
	active, activeErr := m.activeInvocation(ctx, sessionID)
	if activeErr != nil && !errors.Is(activeErr, ErrNotFound) {
		return nil, nil, activeErr
	}
	if errors.Is(activeErr, ErrNotFound) {
		active = nil
	}

	if afterSeq != nil {
		target := active
		if target == nil {
			latest, err := m.latestInvocation(ctx, sessionID)
			if err != nil {
				if errors.Is(err, ErrNotFound) {
					return []message.Message{}, nil, nil
				}
				return nil, nil, err
			}
			target = latest
		}

		var rows []*models.Message
		err := m.db.NewSelect().
			Model(&rows).
			Where("session = ?", sessionID).
			Where("archived_at IS NULL").
			Where("invoke_id = ?", target.ID).
			Where("seq > ?", *afterSeq).
			OrderExpr("seq ASC").
			Scan(ctx)
		if err != nil {
			return nil, nil, err
		}

		messages, err := DecodeMessages(rows)
		if err != nil {
			return nil, nil, err
		}
		return messages, active, nil
	}

	var recent []*models.Message
	err := m.db.NewSelect().
		Model(&recent).
		Where("session = ?", sessionID).
		Where("archived_at IS NULL").
		OrderExpr("created_at DESC, seq DESC, id DESC").
		Limit(int64(historyPageSize)).
		Scan(ctx)
	if err != nil {
		return nil, nil, err
	}

	for i, j := 0, len(recent)-1; i < j; i, j = i+1, j-1 {
		recent[i], recent[j] = recent[j], recent[i]
	}

	messages, err := DecodeMessages(recent)
	if err != nil {
		return nil, nil, err
	}
	return messages, active, nil
}

func (m *SessionRepository) activeInvocation(ctx context.Context, sessionID string) (*domains.Invocation, error) {
	var model models.Invocation
	err := m.db.NewSelect().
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
	return mapInvocationToDomain(&model), nil
}

func (m *SessionRepository) latestInvocation(ctx context.Context, sessionID string) (*domains.Invocation, error) {
	var model models.Invocation
	err := m.db.NewSelect().
		Model(&model).
		Where("session = ?", sessionID).
		OrderExpr("created_at DESC, id DESC").
		Limit(1).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return mapInvocationToDomain(&model), nil
}

// mergeMessageRows unions the recent window with promoted tool messages, which
// must survive the window or the session loses tools discovered earlier.
func mergeMessageRows(groups ...[]*models.Message) []*models.Message {
	total := 0
	for _, group := range groups {
		total += len(group)
	}

	seen := make(map[string]struct{}, total)
	rows := make([]*models.Message, 0, total)
	for _, group := range groups {
		for _, row := range group {
			if _, ok := seen[row.ID]; ok {
				continue
			}
			seen[row.ID] = struct{}{}
			rows = append(rows, row)
		}
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].CreatedAt.Equal(rows[j].CreatedAt) {
			seqI, seqJ := int64(0), int64(0)
			if rows[i].Seq != nil {
				seqI = *rows[i].Seq
			}
			if rows[j].Seq != nil {
				seqJ = *rows[j].Seq
			}
			if seqI != seqJ {
				return seqI < seqJ
			}
			return rows[i].ID < rows[j].ID
		}
		return rows[i].CreatedAt.Before(rows[j].CreatedAt)
	})
	return rows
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

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (m *SessionRepository) Delete(ctx context.Context, id string) error {
	result, err := m.db.NewDelete().Model((*models.Session)(nil)).Where("id = ?", id).Exec(ctx)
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
func NewSessionRepository(db *bun.DB) *SessionRepository {
	return &SessionRepository{db: db}
}
