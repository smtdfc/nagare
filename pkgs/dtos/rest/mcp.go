package rest

import (
	"encoding/json"
	"time"
)

type McpServer struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Transport      string   `json:"transport"`
	Command        string   `json:"command,omitempty"`
	Args           []string `json:"args,omitempty"`
	Cwd            string   `json:"cwd,omitempty"`
	URL            string   `json:"url,omitempty"`
	Categories     []string `json:"categories,omitempty"`
	ApprovalPolicy string   `json:"approval_policy"`
	Enabled        bool     `json:"enabled"`
	Status         string   `json:"status"`
	ToolCount      int      `json:"tool_count"`
	LastError      string   `json:"last_error,omitempty"`
	HasEnv         bool     `json:"has_env"`
	HasAuth        bool     `json:"has_auth"`
}

type McpServerCreate struct {
	Name           string            `json:"name"`
	Transport      string            `json:"transport"`
	Command        string            `json:"command,omitempty"`
	Args           []string          `json:"args,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
	Cwd            string            `json:"cwd,omitempty"`
	URL            string            `json:"url,omitempty"`
	Headers        map[string]string `json:"headers,omitempty"`
	Categories     []string          `json:"categories,omitempty"`
	ApprovalPolicy string            `json:"approval_policy,omitempty"`
	Enabled        *bool             `json:"enabled,omitempty"`
}

type McpServerUpdate struct {
	Name           *string           `json:"name,omitempty"`
	Transport      *string           `json:"transport,omitempty"`
	Command        *string           `json:"command,omitempty"`
	Args           []string          `json:"args,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
	Cwd            *string           `json:"cwd,omitempty"`
	URL            *string           `json:"url,omitempty"`
	Headers        map[string]string `json:"headers,omitempty"`
	Categories     []string          `json:"categories,omitempty"`
	ApprovalPolicy *string           `json:"approval_policy,omitempty"`
	Enabled        *bool             `json:"enabled,omitempty"`
	ClearSecrets   bool              `json:"clear_secrets,omitempty"`
}

type McpServerStatus struct {
	State           string     `json:"state"`
	ServerName      string     `json:"server_name,omitempty"`
	ServerVersion   string     `json:"server_version,omitempty"`
	ProtocolVersion string     `json:"protocol_version,omitempty"`
	ToolCount       int        `json:"tool_count"`
	ConnectedAt     *time.Time `json:"connected_at,omitempty"`
	LastError       string     `json:"last_error,omitempty"`
}

type McpTool struct {
	Name        string          `json:"name"`
	ExposedName string          `json:"exposed_name"`
	Title       string          `json:"title,omitempty"`
	Description string          `json:"description,omitempty"`
	Categories  []string        `json:"categories,omitempty"`
	InputSchema json.RawMessage `json:"input_schema,omitempty"`
}

// List MCP servers
const (
	ListMcpServersEndpoint = "/api/v1/mcp-servers"
	ListMcpServersMethod   = GET
)

type ListMcpServersResponse struct {
	Servers []*McpServer `json:"servers"`
}

// Create MCP server
const (
	CreateMcpServerEndpoint = "/api/v1/mcp-servers"
	CreateMcpServerMethod   = POST
)

type CreateMcpServerResponse struct {
	Server *McpServer `json:"server"`
}

// Get MCP server
const (
	GetMcpServerEndpoint = "/api/v1/mcp-servers/:id"
	GetMcpServerMethod   = GET
)

type GetMcpServerResponse struct {
	Server *McpServer `json:"server"`
}

// Update MCP server
const (
	UpdateMcpServerEndpoint = "/api/v1/mcp-servers/:id"
	UpdateMcpServerMethod   = PUT
)

type UpdateMcpServerResponse struct {
	Server *McpServer `json:"server"`
}

// Delete MCP server
const (
	DeleteMcpServerEndpoint = "/api/v1/mcp-servers/:id"
	DeleteMcpServerMethod   = DELETE
)

// Connect MCP server
const (
	ConnectMcpServerEndpoint = "/api/v1/mcp-servers/:id/connect"
	ConnectMcpServerMethod   = POST
)

// Disconnect MCP server
const (
	DisconnectMcpServerEndpoint = "/api/v1/mcp-servers/:id/disconnect"
	DisconnectMcpServerMethod   = POST
)

// Get MCP server status
const (
	GetMcpServerStatusEndpoint = "/api/v1/mcp-servers/:id/status"
	GetMcpServerStatusMethod   = GET
)

// List MCP tools
const (
	ListMcpToolsEndpoint = "/api/v1/mcp-servers/:id/tools"
	ListMcpToolsMethod   = GET
)

type ListMcpToolsResponse struct {
	Tools []*McpTool `json:"tools"`
}

// Refresh MCP tools
const (
	RefreshMcpToolsEndpoint = "/api/v1/mcp-servers/:id/tools/refresh"
	RefreshMcpToolsMethod   = POST
)
