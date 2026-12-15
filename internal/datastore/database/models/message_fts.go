package models

import "github.com/uptrace/bun"

// MessageFTS maps the FTS5 virtual table backing memory search. The table
// itself is created by raw SQL in the migration because Bun cannot create
// virtual tables.
type MessageFTS struct {
	bun.BaseModel `bun:"table:messages_fts"`

	MessageID string `bun:"message_id"`
	SessionID string `bun:"session_id"`
	Body      string `bun:"body"`
}
