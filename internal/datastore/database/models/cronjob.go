package models

import (
	"time"

	"github.com/uptrace/bun"
)

type CronJob struct {
	bun.BaseModel `bun:"table:cronjobs,alias:cj"`

	ID          string     `bun:",pk,type:uuid"`
	Name        string     `bun:",notnull"`
	SessionID   string     `bun:"session_id,type:uuid,notnull"`
	Prompt      string     `bun:",notnull,default:''"`
	CronExpr    string     `bun:",notnull"`
	IsActive    bool       `bun:",notnull"`
	NextRunTime *time.Time `bun:"next_run_time,nullzero"`
	LastRunTime *time.Time `bun:"last_run_time,nullzero"`

	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
}
