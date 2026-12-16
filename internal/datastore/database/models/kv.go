package models

import (
	"time"

	"github.com/uptrace/bun"
)

type KV struct {
	bun.BaseModel `bun:"table:kv,alias:st"`

	Scope string `bun:",pk,notnull"`
	Key   string `bun:",pk,notnull"`
	Value string `bun:",nullzero"`

	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
}
