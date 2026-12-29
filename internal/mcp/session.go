package mcp

import (
	"os/exec"
	"sync"
	"time"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/nagare-agent/nagare/v2/internal/domains"
)

type session struct {
	mu              sync.Mutex
	callMu          sync.Mutex
	serverID        string
	config          *domains.McpServer
	client          *mcp.ClientSession
	cmd             *exec.Cmd
	serverName      string
	serverVersion   string
	protocolVersion string
	discovered      []*mcp.Tool
	tools           []*domains.McpTool
	connectedAt     time.Time
	lastError       string
}
