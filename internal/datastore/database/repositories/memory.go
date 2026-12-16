package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/smtdfc/nagare/core/datastore/database/models"
	"github.com/smtdfc/nagare/core/domains"
	"github.com/smtdfc/nagare/pkgs/message"
	"github.com/uptrace/bun"
)

const (
	defaultMemoryHitLimit = 10
	maxMemoryHitLimit     = 50
	memorySnippetRunes    = 300
)

func clampMemoryLimit(limit int) int {
	if limit <= 0 {
		return defaultMemoryHitLimit
	}
	if limit > maxMemoryHitLimit {
		return maxMemoryHitLimit
	}
	return limit
}

// escapeMemoryQuery turns free-form user input into a safe FTS5 expression:
// every whitespace-separated word becomes a quoted phrase and the phrases
// are AND-ed together.
func escapeMemoryQuery(query string) string {
	terms := make([]string, 0)
	for _, term := range strings.Fields(query) {
		if !strings.ContainsFunc(term, func(r rune) bool {
			return unicode.IsLetter(r) || unicode.IsDigit(r)
		}) {
			continue
		}
		terms = append(terms, `"`+strings.ReplaceAll(message.FoldSearchText(term), `"`, `""`)+`"`)
	}
	return strings.Join(terms, " AND ")
}

func memorySnippet(body string, query string) string {
	runes := []rune(body)
	if len(runes) <= memorySnippetRunes {
		return body
	}

	folded := message.FoldSearchText(body)
	lowerFolded := strings.ToLower(folded)
	matchRune := -1
	for _, term := range strings.Fields(query) {
		index := strings.Index(lowerFolded, strings.ToLower(message.FoldSearchText(term)))
		if index < 0 {
			continue
		}
		runeIndex := utf8.RuneCountInString(folded[:index])
		if matchRune < 0 || runeIndex < matchRune {
			matchRune = runeIndex
		}
	}
	if matchRune > len(runes) {
		matchRune = len(runes)
	}

	start := 0
	if matchRune > 120 {
		start = matchRune - 120
	}
	end := start + memorySnippetRunes
	if end > len(runes) {
		end = len(runes)
		start = end - memorySnippetRunes
	}

	snippet := string(runes[start:end])
	if start > 0 {
		snippet = "…" + snippet
	}
	if end < len(runes) {
		snippet += "…"
	}
	return snippet
}

type memoryHitRow struct {
	MessageID    string    `bun:"message_id"`
	SessionID    string    `bun:"session_id"`
	SessionTitle string    `bun:"session_title"`
	Type         string    `bun:"type"`
	Content      string    `bun:"content"`
	Body         string    `bun:"body"`
	CreatedAt    time.Time `bun:"created_at"`
}

func (m *MessageRepository) SearchMemory(ctx context.Context, filter domains.MemoryFilter) ([]*domains.MemoryHit, error) {
	match := escapeMemoryQuery(filter.Query)
	if match == "" {
		return []*domains.MemoryHit{}, nil
	}

	clauses := []string{"messages_fts MATCH ?"}
	args := []any{match}
	if filter.SessionID != "" {
		clauses = append(clauses, "f.session_id = ?")
		args = append(args, filter.SessionID)
	}
	if filter.After != nil {
		clauses = append(clauses, "m.created_at >= ?")
		args = append(args, *filter.After)
	}
	if filter.Before != nil {
		clauses = append(clauses, "m.created_at <= ?")
		args = append(args, *filter.Before)
	}
	args = append(args, clampMemoryLimit(filter.Limit))

	query := fmt.Sprintf(`SELECT f.message_id AS message_id,
			f.session_id AS session_id,
			COALESCE(s.title, '') AS session_title,
			m.type AS type,
			m.content AS content,
			f.body AS body,
			m.created_at AS created_at
		FROM messages_fts f
		JOIN messages m ON m.id = f.message_id
		LEFT JOIN sessions s ON s.id = f.session_id
		WHERE %s
		ORDER BY bm25(messages_fts) ASC
		LIMIT ?`, strings.Join(clauses, " AND "))

	var rows []*memoryHitRow
	if err := m.db.NewRaw(query, args...).Scan(ctx, &rows); err != nil {
		return nil, err
	}

	hits := make([]*domains.MemoryHit, len(rows))
	for i, row := range rows {
		snippetSource := row.Body
		if decoded, err := decodeMessage(&models.Message{Type: row.Type, Content: row.Content}); err == nil {
			if text, ok := message.SearchableText(decoded); ok {
				snippetSource = text
			}
		}
		hits[i] = &domains.MemoryHit{
			MessageID:    row.MessageID,
			SessionID:    row.SessionID,
			SessionTitle: row.SessionTitle,
			Type:         row.Type,
			Role:         roleOfMessage(row.Type, row.Content),
			Snippet:      memorySnippet(snippetSource, filter.Query),
			CreatedAt:    row.CreatedAt,
		}
	}

	return hits, nil
}

func roleOfMessage(messageType, content string) string {
	if message.MessageType(messageType) != message.Text {
		return ""
	}

	var probe struct {
		Role string `json:"role"`
	}
	if err := json.Unmarshal([]byte(content), &probe); err != nil {
		return ""
	}
	return probe.Role
}

var memoryContextTypes = []string{
	string(message.Text),
	string(message.ToolCall),
	string(message.ToolCallResult),
	string(message.CronJobTrigger),
}

func (m *MessageRepository) GetContextAround(ctx context.Context, messageID string, before, after int) ([]message.Message, error) {
	if before < 0 {
		before = 0
	}
	if after < 0 {
		after = 0
	}

	var target models.Message
	if err := m.db.NewSelect().Model(&target).Where("id = ?", messageID).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var beforeRows []*models.Message
	if before > 0 {
		err := m.db.NewSelect().
			Model(&beforeRows).
			Where("session = ?", target.SessionID).
			Where("type IN (?)", bun.List(memoryContextTypes)).
			Where("(created_at < ? OR (created_at = ? AND id < ?))", target.CreatedAt, target.CreatedAt, target.ID).
			OrderExpr("created_at DESC, id DESC").
			Limit(int64(before)).
			Scan(ctx)
		if err != nil {
			return nil, err
		}
	}

	var afterRows []*models.Message
	if after > 0 {
		err := m.db.NewSelect().
			Model(&afterRows).
			Where("session = ?", target.SessionID).
			Where("type IN (?)", bun.List(memoryContextTypes)).
			Where("(created_at > ? OR (created_at = ? AND id > ?))", target.CreatedAt, target.CreatedAt, target.ID).
			OrderExpr("created_at ASC, id ASC").
			Limit(int64(after)).
			Scan(ctx)
		if err != nil {
			return nil, err
		}
	}

	rows := make([]*models.Message, 0, len(beforeRows)+1+len(afterRows))
	for i := len(beforeRows) - 1; i >= 0; i-- {
		rows = append(rows, beforeRows[i])
	}
	rows = append(rows, &target)
	rows = append(rows, afterRows...)

	return DecodeMessages(rows)
}

func (m *MessageRepository) GetLatestSummary(ctx context.Context, sessionID string) (string, error) {
	var rows []*models.Message
	err := m.db.NewSelect().
		Model(&rows).
		Where("session = ?", sessionID).
		Where("type = ?", string(message.Text)).
		Where("archived_at IS NULL").
		OrderExpr("created_at DESC, id DESC").
		Limit(20).
		Scan(ctx)
	if err != nil {
		return "", err
	}

	decoded, err := DecodeMessages(rows)
	if err != nil {
		return "", err
	}

	for _, msg := range decoded {
		text, ok := msg.(*message.TextMessage)
		if !ok || text.Role != message.System {
			continue
		}
		if strings.HasPrefix(text.Content, message.ConversationSummaryPrefix) {
			return strings.TrimSpace(strings.TrimPrefix(text.Content, message.ConversationSummaryPrefix)), nil
		}
	}

	return "", nil
}

type sessionSearchRow struct {
	ID        string    `bun:"id"`
	Title     string    `bun:"title"`
	UpdatedAt time.Time `bun:"updated_at"`
}

func escapeLikePattern(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}

func (m *SessionRepository) SearchSessions(ctx context.Context, query string, limit int) ([]*domains.SessionSearchHit, error) {
	match := escapeMemoryQuery(query)
	condition := "s.title LIKE ? ESCAPE '\\'"
	args := []any{"%" + escapeLikePattern(query) + "%"}
	if match != "" {
		condition += " OR s.id IN (SELECT session_id FROM messages_fts WHERE messages_fts MATCH ?)"
		args = append(args, match)
	}
	args = append(args, clampMemoryLimit(limit))

	sqlQuery := fmt.Sprintf(`SELECT s.id AS id, s.title AS title, s.updated_at AS updated_at
		FROM sessions s
		WHERE %s
		ORDER BY s.updated_at DESC
		LIMIT ?`, condition)

	var rows []*sessionSearchRow
	if err := m.db.NewRaw(sqlQuery, args...).Scan(ctx, &rows); err != nil {
		return nil, err
	}

	hits := make([]*domains.SessionSearchHit, len(rows))
	for i, row := range rows {
		hits[i] = &domains.SessionSearchHit{
			ID:        row.ID,
			Title:     row.Title,
			UpdatedAt: row.UpdatedAt,
		}
	}

	return hits, nil
}
