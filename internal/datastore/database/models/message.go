package models

import (
	"time"

	"github.com/uptrace/bun"
)

type Message struct {
	bun.BaseModel `bun:"table:messages,alias:s"`

	ID        string   `bun:",pk,type:uuid"`
	Type      string   `bun:",default:'unknown'"`
	Content   string   `bun:",default:'{}'"`
	SessionID string   `bun:"session,nullzero,type:uuid"`
	Session   *Session `bun:"rel:belongs-to,join:session=id"`

	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`

	// ArchivedAt is set by compaction instead of deleting the row, so the
	// message stays available to memory search.
	ArchivedAt *time.Time `bun:"archived_at,nullzero"`
}
