package models

import (
	"time"

	"github.com/uptrace/bun"
)

type TokenUsage struct {
	bun.BaseModel `bun:"table:token_usages,alias:tu"`

	ID         string   `bun:",pk,type:uuid"`
	SessionID  string   `bun:"session,notnull,type:uuid"`
	Session    *Session `bun:"rel:belongs-to,join:session=id"`
	InvokeID   string   `bun:"invoke_id,notnull"`
	ProviderID string   `bun:"provider,nullzero,type:uuid"`
	Model      string   `bun:",notnull"`
	Kind       string   `bun:",notnull,default:'chat'"`
	Status     string   `bun:",notnull,default:'completed'"`

	InputTokens      int64 `bun:",notnull,default:0"`
	CachedTokens     int64 `bun:",notnull,default:0"`
	CacheWriteTokens int64 `bun:",notnull,default:0"`
	OutputTokens     int64 `bun:",notnull,default:0"`
	ReasoningTokens  int64 `bun:",notnull,default:0"`
	TotalTokens      int64 `bun:",notnull,default:0"`

	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
}
