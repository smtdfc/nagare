package models

import (
	"time"

	"github.com/uptrace/bun"
)

type Resource struct {
	bun.BaseModel `bun:"table:resources,alias:r"`

	ID           string     `bun:",pk,type:uuid"`
	Kind         string     `bun:",notnull,default:'file'"`
	Origin       string     `bun:",notnull,default:'upload'"`
	StorageKey   string     `bun:"storage_key,notnull"`
	OriginalName string     `bun:"original_name,nullzero"`
	MimeType     string     `bun:"mime_type,nullzero"`
	SizeBytes    int64      `bun:"size_bytes,notnull,default:0"`
	SHA256       string     `bun:",nullzero"`
	Width        int        `bun:",nullzero"`
	Height       int        `bun:",nullzero"`
	Metadata     string     `bun:",nullzero"`
	CreatedAt    time.Time  `bun:",nullzero,notnull,default:current_timestamp"`
	DeletedAt    *time.Time `bun:"deleted_at,nullzero"`
}
