package models

import (
	"time"

	"github.com/uptrace/bun"
)

type Invocation struct {
	bun.BaseModel `bun:"table:invocations,alias:iv"`

	ID         string     `bun:",pk,type:uuid"`
	SessionID  string     `bun:"session,notnull,type:uuid"`
	Session    *Session   `bun:"rel:belongs-to,join:session=id"`
	Kind       string     `bun:",notnull,default:'chat'"`
	Status     string     `bun:",notnull,default:'running'"`
	Model      string     `bun:",nullzero"`
	ProviderID string     `bun:"provider,nullzero,type:uuid"`
	Error      string     `bun:",nullzero"`
	CreatedAt  time.Time  `bun:",nullzero,notnull,default:current_timestamp"`
	StartedAt  *time.Time `bun:"started_at,nullzero"`
	FinishedAt *time.Time `bun:"finished_at,nullzero"`
	LastSeq    int64      `bun:"last_seq,notnull,default:0"`
}
