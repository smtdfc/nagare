package models

import (
	"time"

	"github.com/uptrace/bun"
)

type Channel struct {
	bun.BaseModel `bun:"table:channels,alias:ch"`

	ID        string   `bun:",pk,type:uuid"`
	SessionID string   `bun:"session_id,type:uuid,notnull,unique"`
	Session   *Session `bun:"rel:belongs-to,join:session_id=id"`

	PluginID string  `bun:"plugin_id,type:uuid,notnull,unique"`
	Plugin   *Plugin `bun:"rel:belongs-to,join:plugin_id=id"`

	ExternalID    string `bun:"external_id,notnull,default:''"`
	IsActive      bool   `bun:"is_active,notnull,default:true"`
	AllowMessages bool   `bun:"allow_messages,notnull,default:true"`

	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
}
