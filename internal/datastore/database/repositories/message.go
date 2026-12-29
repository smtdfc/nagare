package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/models"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/uptrace/bun"
)

type MessageRepository struct {
	db *bun.DB
}

func encodeMessage(msg message.Message) (*models.Message, error) {
	if msg == nil {
		return nil, fmt.Errorf("message is nil")
	}
	if msg.GetID() == "" {
		return nil, fmt.Errorf("message has an empty id")
	}

	content, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}

	return &models.Message{
		ID:      msg.GetID(),
		Type:    string(msg.GetType()),
		Content: string(content),
	}, nil
}

func decodeMessage(model *models.Message) (message.Message, error) {
	var msg message.Message
	switch message.MessageType(model.Type) {
	case message.Text:
		msg = &message.TextMessage{}
	case message.File:
		msg = &message.FileMessage{}
	case message.AgentStarted:
		msg = &message.AgentStartedMessage{}
	case message.AgentEnded:
		msg = &message.AgentEndedMessage{}
	case message.AgentInvocationError:
		msg = &message.AgentInvocationErrorMessage{}
	case message.ResponseFailed:
		msg = &message.ResponseFailedMessage{}
	case message.ToolCall:
		msg = &message.ToolCallMessage{}
	case message.ToolCallResult:
		msg = &message.ToolCallResultMessage{}
	case message.ToolPromote:
		msg = &message.ToolPromoteMessage{}
	case message.Reasoning:
		msg = &message.ReasoningMessage{}
	case message.HumanApprovalRequest:
		msg = &message.HumanApprovalRequestMessage{}
	case message.CronJobTrigger:
		msg = &message.CronJobTriggerMessage{}
	case message.CronJobCreated:
		msg = &message.CronJobCreatedMessage{}
	default:
		return nil, fmt.Errorf("unknown message type %q", model.Type)
	}

	if err := json.Unmarshal([]byte(model.Content), msg); err != nil {
		return nil, err
	}
	return msg, nil
}

func DecodeMessages(rows []*models.Message) ([]message.Message, error) {
	messages := make([]message.Message, len(rows))
	for i, row := range rows {
		decoded, err := decodeMessage(row)
		if err != nil {
			return nil, err
		}
		messages[i] = decoded
	}
	return messages, nil
}

func (m *MessageRepository) CreateBatch(ctx context.Context, sessionID string, messages []message.Message) error {
	if len(messages) == 0 {
		return nil
	}

	rows := make([]models.Message, len(messages))
	for i, msg := range messages {
		row, err := encodeMessage(msg)
		if err != nil {
			return err
		}
		rows[i] = *row
	}

	base := time.Now()
	return m.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		previous := time.Time{}
		for i := range rows {
			rows[i].SessionID = sessionID
			rows[i].InvokeID = messages[i].GetInvokeID()
			timestamp := messages[i].GetCreatedAt().Truncate(time.Microsecond)
			if timestamp.IsZero() {
				timestamp = base
			}
			if !timestamp.After(previous) {
				timestamp = previous.Add(time.Microsecond)
			}
			rows[i].CreatedAt = timestamp
			rows[i].UpdatedAt = timestamp
			previous = timestamp
		}

		if _, err := tx.NewInsert().Model(&rows).Exec(ctx); err != nil {
			return err
		}

		ftsRows := make([]*models.MessageFTS, 0, len(messages))
		for i, msg := range messages {
			body, ok := message.SearchableText(msg)
			if !ok {
				continue
			}
			ftsRows = append(ftsRows, &models.MessageFTS{
				MessageID: rows[i].ID,
				SessionID: sessionID,
				Body:      message.FoldSearchText(body),
			})
		}
		if len(ftsRows) > 0 {
			if _, err := tx.NewInsert().Model(&ftsRows).Exec(ctx); err != nil {
				return err
			}
		}

		return nil
	})
}

func (m *MessageRepository) AppendMessage(ctx context.Context, sessionID, invokeID string, seq int64, msg message.Message) error {
	row, err := encodeMessage(msg)
	if err != nil {
		return err
	}

	row.SessionID = sessionID
	row.InvokeID = invokeID
	row.Seq = &seq

	timestamp := msg.GetCreatedAt().Truncate(time.Microsecond)
	if timestamp.IsZero() {
		timestamp = time.Now()
	}
	row.CreatedAt = timestamp
	row.UpdatedAt = timestamp

	return m.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var previous models.Message
		err := tx.NewSelect().
			Model(&previous).
			Where("invoke_id = ?", invokeID).
			OrderExpr("seq DESC").
			Limit(1).
			Scan(ctx)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil && !timestamp.After(previous.CreatedAt) {
			timestamp = previous.CreatedAt.Add(time.Microsecond)
			row.CreatedAt = timestamp
			row.UpdatedAt = timestamp
		}

		result, err := tx.NewInsert().Model(row).On("CONFLICT (invoke_id, seq) DO NOTHING").Exec(ctx)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return nil
		}

		if body, ok := message.SearchableText(msg); ok {
			ftsRow := &models.MessageFTS{
				MessageID: row.ID,
				SessionID: sessionID,
				Body:      message.FoldSearchText(body),
			}
			if _, err := tx.NewInsert().Model(ftsRow).Exec(ctx); err != nil {
				return err
			}
		}

		if invokeID != "" {
			if _, err := tx.NewUpdate().
				Model((*models.Invocation)(nil)).
				Set("last_seq = MAX(last_seq, ?)", seq).
				Where("id = ?", invokeID).
				Exec(ctx); err != nil {
				return err
			}
		}

		return nil
	})
}

func (m *MessageRepository) DeleteBySessionID(ctx context.Context, sessionID string) error {
	return m.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().
			Model((*models.MessageFTS)(nil)).
			Where("session_id = ?", sessionID).
			Exec(ctx); err != nil {
			return err
		}

		_, err := tx.NewDelete().
			Model((*models.Message)(nil)).
			Where("session = ?", sessionID).
			Exec(ctx)
		return err
	})
}

func (m *MessageRepository) ArchiveByIDs(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}

	_, err := m.db.NewUpdate().
		Model((*models.Message)(nil)).
		Set("archived_at = ?", time.Now().UTC()).
		Where("id IN (?)", bun.List(ids)).
		Set("updated_at = ?", time.Now().UTC()).
		Exec(ctx)
	return err
}

// @Injectable
func NewMessageRepository(db *bun.DB) *MessageRepository {
	return &MessageRepository{db: db}
}
