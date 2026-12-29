package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/models"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"
)

func ensureColumns(ctx context.Context, db *bun.DB, table string, columns map[string]string) error {
	for name, definition := range columns {
		var count int
		err := db.NewRaw("SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?", table, name).Scan(ctx, &count)
		if err != nil {
			return err
		}
		if count > 0 {
			continue
		}

		_, err = db.ExecContext(ctx, "ALTER TABLE "+table+" ADD COLUMN "+name+" "+definition)
		if err != nil {
			return err
		}
	}
	return nil
}

func hasColumn(ctx context.Context, db *bun.DB, table, name string) (bool, error) {
	var count int
	err := db.NewRaw("SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?", table, name).Scan(ctx, &count)
	return count > 0, err
}

func backfillChannels(ctx context.Context, db *bun.DB) error {
	exists, err := hasColumn(ctx, db, "sessions", "channel_id")
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}

	var legacy []struct {
		SessionID  string         `bun:"session_id"`
		PluginID   sql.NullString `bun:"plugin_id"`
		ExternalID string         `bun:"external_id"`
	}
	err = db.NewRaw("SELECT id AS session_id, plugin_id, channel_id AS external_id FROM sessions WHERE channel_id != ''").Scan(ctx, &legacy)
	if err != nil {
		return err
	}

	for _, row := range legacy {
		var count int
		err := db.NewRaw("SELECT COUNT(*) FROM channels WHERE session_id = ?", row.SessionID).Scan(ctx, &count)
		if err != nil {
			return err
		}
		if count > 0 {
			continue
		}

		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		_, err = db.NewInsert().Model(&models.Channel{
			ID:            id.String(),
			SessionID:     row.SessionID,
			PluginID:      row.PluginID.String,
			ExternalID:    row.ExternalID,
			IsActive:      true,
			AllowMessages: true,
		}).Exec(ctx)
		if err != nil {
			return err
		}
	}

	_, err = db.ExecContext(ctx, "ALTER TABLE sessions DROP COLUMN channel_id")
	return err
}

func RunMigration(db *bun.DB) error {
	ctx := context.Background()
	models := []interface{}{
		(*models.ModelProvider)(nil),
		(*models.Session)(nil),
		(*models.Channel)(nil),
		(*models.McpServer)(nil),
		(*models.Message)(nil),
		(*models.KV)(nil),
		(*models.Plugin)(nil),
		(*models.CronJob)(nil),
		(*models.TokenUsage)(nil),
		(*models.Notification)(nil),
		(*models.Invocation)(nil),
		(*models.Resource)(nil),
	}

	for _, model := range models {
		modelName := reflect.TypeOf(model).Elem().String()
		if _, err := db.NewCreateTable().
			Model(model).
			IfNotExists().
			Exec(ctx); err != nil {
			return fmt.Errorf("create table for %s: %w", modelName, err)
		}
	}

	for i, statement := range []string{
		"CREATE INDEX IF NOT EXISTS idx_token_usages_session_created ON token_usages (session, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_token_usages_provider_model_created ON token_usages (provider, model, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_notifications_read_created ON notifications (is_read, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_notifications_created ON notifications (created_at)",
		"CREATE INDEX IF NOT EXISTS idx_invocations_session_status_created ON invocations (session, status, created_at)",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("create index %d: %w", i+1, err)
		}
	}

	if err := ensureColumns(ctx, db, "notifications", map[string]string{
		"sender": "VARCHAR",
	}); err != nil {
		return err
	}

	hasNotificationSession, err := hasColumn(ctx, db, "notifications", "session_id")
	if err != nil {
		return err
	}
	if hasNotificationSession {
		if _, err := db.ExecContext(ctx, "ALTER TABLE notifications DROP COLUMN session_id"); err != nil {
			return err
		}
	}

	if err := ensureColumns(ctx, db, "model_providers", map[string]string{
		"manual_models": "TEXT",
	}); err != nil {
		return fmt.Errorf("ensure model_providers.manual_models: %w", err)
	}

	if err := ensureColumns(ctx, db, "sessions", map[string]string{
		"current_model":    "VARCHAR",
		"current_provider": "uuid",
	}); err != nil {
		return fmt.Errorf("ensure sessions.current_model/current_provider: %w", err)
	}

	if err := ensureColumns(ctx, db, "messages", map[string]string{
		"archived_at": "TIMESTAMP",
		"invoke_id":   "VARCHAR",
		"seq":         "INTEGER",
	}); err != nil {
		return fmt.Errorf("ensure messages.archived_at/invoke_id/seq: %w", err)
	}

	if _, err := db.ExecContext(ctx, "CREATE UNIQUE INDEX IF NOT EXISTS idx_messages_invoke_seq ON messages (invoke_id, seq)"); err != nil {
		return fmt.Errorf("create index idx_messages_invoke_seq: %w", err)
	}

	if _, err := db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_messages_session_archived ON messages (session, archived_at)"); err != nil {
		return fmt.Errorf("create index idx_messages_session_archived: %w", err)
	}

	if _, err := db.ExecContext(ctx, `CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts USING fts5(
		message_id UNINDEXED,
		session_id UNINDEXED,
		body,
		tokenize = 'unicode61 remove_diacritics 1'
	)`); err != nil {
		return fmt.Errorf("create virtual table messages_fts: %w", err)
	}

	if err := backfillMessagesFTS(ctx, db); err != nil {
		return fmt.Errorf("backfill messages FTS: %w", err)
	}

	if err := backfillChannels(ctx, db); err != nil {
		return fmt.Errorf("backfill channels: %w", err)
	}

	return nil
}

func decodeMemoryMessage(row *models.Message) (message.Message, error) {
	var decoded message.Message
	switch message.MessageType(row.Type) {
	case message.Text:
		decoded = &message.TextMessage{}
	case message.ToolCall:
		decoded = &message.ToolCallMessage{}
	case message.ToolCallResult:
		decoded = &message.ToolCallResultMessage{}
	case message.CronJobTrigger:
		decoded = &message.CronJobTriggerMessage{}
	default:
		return nil, nil
	}

	if err := json.Unmarshal([]byte(row.Content), decoded); err != nil {
		return nil, err
	}

	return decoded, nil
}

func backfillMessagesFTS(ctx context.Context, db *bun.DB) error {
	for {
		var rows []*models.Message
		err := db.NewSelect().
			Model(&rows).
			Where("type IN (?, ?, ?, ?)",
				string(message.Text),
				string(message.ToolCall),
				string(message.ToolCallResult),
				string(message.CronJobTrigger)).
			Where("id NOT IN (SELECT message_id FROM messages_fts)").
			Limit(500).
			Scan(ctx)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}

		stored := make([]*models.MessageFTS, 0, len(rows))
		for _, row := range rows {
			decoded, err := decodeMemoryMessage(row)
			if err != nil {
				return err
			}
			if decoded == nil {
				continue
			}
			body, ok := message.SearchableText(decoded)
			if !ok {
				continue
			}
			stored = append(stored, &models.MessageFTS{
				MessageID: row.ID,
				SessionID: row.SessionID,
				Body:      message.FoldSearchText(body),
			})
		}
		if len(stored) == 0 {
			return nil
		}

		if _, err := db.NewInsert().Model(&stored).Exec(ctx); err != nil {
			return err
		}
	}
}

// sqliteDSN builds the sqlite file URI for a database path. Slashes are
// normalized first: building the URL from a backslash Windows path makes
// net/url escape it (file://C:%5CUsers%5C...), which drivers misread as
// a host header and fail to open the database.
func sqliteDSN(dbPath string) string {
	slashed := filepath.ToSlash(dbPath)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	dsn := url.URL{
		Scheme:   "file",
		Path:     slashed,
		RawQuery: "cache=shared&mode=rwc",
	}
	return dsn.String()
}

// @Injectable
func InitDatabase(paths *filesystem.DataPaths) (*bun.DB, error) {
	if paths == nil || paths.MainDatabaseFile == "" {
		return nil, apperrors.ErrDatabasePathEmpty
	}

	sqldb, err := sql.Open(sqliteshim.ShimName, sqliteDSN(paths.MainDatabaseFile))
	if err != nil {
		return nil, err
	}

	db := bun.NewDB(sqldb, sqlitedialect.New())

	err = RunMigration(db)
	if err != nil {
		return nil, fmt.Errorf("run database migration: %w", err)
	}

	return db, nil
}
