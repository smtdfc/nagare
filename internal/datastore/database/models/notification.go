package models

import (
	"time"

	"github.com/uptrace/bun"
)

type Notification struct {
	bun.BaseModel `bun:"table:notifications,alias:n"`

	ID       string `bun:",pk,type:uuid"`
	Type     string `bun:",notnull"`
	Title    string `bun:",notnull"`
	Body     string `bun:",notnull,default:''"`
	Level    string `bun:",notnull,default:'info'"`
	Sender   string `bun:",nullzero,default:''"`
	IsRead   bool   `bun:"is_read,notnull,default:false"`
	Metadata string `bun:",nullzero"`

	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
}
