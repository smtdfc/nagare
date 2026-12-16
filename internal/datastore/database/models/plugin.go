package models

import (
	"time"

	"github.com/uptrace/bun"
)

type Plugin struct {
	bun.BaseModel `bun:"table:plugins,alias:p"`

	ID              string `bun:",pk,type:uuid"`
	PackageName     string `bun:",unique,notnull"`
	Name            string `bun:",notnull"`
	Author          string `bun:",default:''"`
	Features        string `bun:",default:''"`
	Version         string `bun:",notnull"`
	Bin             string `bun:",default:''"`
	BinChecksum     string `bun:",default:''"`
	SignatureStatus string `bun:",default:'unsigned'"`
	IsActive        bool   `bun:",default:true"`
	LastStatus      string `bun:",default:'unknown'"`

	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
}
