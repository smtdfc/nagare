package models

import (
	"time"

	"github.com/uptrace/bun"
)

type McpServer struct {
	bun.BaseModel `bun:"table:mcp_servers,alias:ms"`

	ID             string            `bun:",pk,type:uuid"`
	Name           string            `bun:",notnull,unique"`
	Transport      string            `bun:",notnull"`
	Command        string            `bun:",nullzero"`
	Args           []string          `bun:",type:jsonb,nullzero"`
	Env            map[string]string `bun:",type:jsonb,nullzero"`
	Cwd            string            `bun:",nullzero"`
	URL            string            `bun:",nullzero"`
	Headers        map[string]string `bun:",type:jsonb,nullzero"`
	Categories     []string          `bun:",type:jsonb,nullzero"`
	ApprovalPolicy string            `bun:",notnull,default:'ask'"`
	Enabled        bool              `bun:",notnull,default:true"`

	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
}
