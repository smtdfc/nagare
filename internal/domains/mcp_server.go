package domains

import (
	"encoding/json"
	"time"
)

const (
	McpTransportStdio = "stdio"
	McpTransportHTTP  = "http"
)

const (
	McpApprovalAsk  = "ask"
	McpApprovalAuto = "auto"
	McpApprovalDeny = "deny"
)

const (
	McpStateDisconnected = "disconnected"
	McpStateConnected    = "connected"
	McpStateError        = "error"
)

type McpServer struct {
	ID             string
	Name           string
	Transport      string
	Command        string
	Args           []string
	Env            map[string]string
	Cwd            string
	URL            string
	Headers        map[string]string
	Categories     []string
	ApprovalPolicy string
	Enabled        bool
}

type McpSessionStatus struct {
	State           string
	ServerName      string
	ServerVersion   string
	ProtocolVersion string
	ToolCount       int
	ConnectedAt     *time.Time
	LastError       string
}

type McpTool struct {
	Name        string
	ExposedName string
	Title       string
	Description string
	Categories  []string
	InputSchema json.RawMessage
}
