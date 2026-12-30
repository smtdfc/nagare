package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

const fallbackToolSchema = `{"type":"object","properties":{}}`

type MCPToolCaller interface {
	ApprovalPolicy(serverID string) (string, error)
	CallTool(ctx context.Context, serverID, toolName string, args map[string]any) (string, error)
}

type Tool struct {
	caller      MCPToolCaller
	serverID    string
	serverName  string
	toolName    string
	exposedName string
	description string
	inputSchema string
	categories  []base.ToolCategory
}

func NormalizeToolSchema(value any) (string, json.RawMessage) {
	if value == nil {
		return fallbackToolSchema, json.RawMessage(fallbackToolSchema)
	}

	raw, err := json.Marshal(value)
	if err != nil {
		slog.Warn("marshal mcp tool schema failed", "err", err)
		return fallbackToolSchema, json.RawMessage(fallbackToolSchema)
	}

	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		slog.Warn("decode mcp tool schema failed", "err", err)
		return fallbackToolSchema, json.RawMessage(fallbackToolSchema)
	}

	return string(raw), raw
}

func NewTool(caller MCPToolCaller, serverID, serverName, toolName, exposedName, title, description string, inputSchema any, categories []string) *Tool {
	text := title
	if text == "" {
		text = description
	}
	if text == "" {
		text = toolName
	}

	schema, _ := NormalizeToolSchema(inputSchema)

	cats := make([]base.ToolCategory, len(categories))
	copy(cats, categories)

	return &Tool{
		caller:      caller,
		serverID:    serverID,
		serverName:  serverName,
		toolName:    toolName,
		exposedName: exposedName,
		description: fmt.Sprintf("[MCP: %s] %s", serverName, text),
		inputSchema: schema,
		categories:  cats,
	}
}

func (t *Tool) ServerID() string {
	return t.serverID
}

func (t *Tool) GetName() string {
	return t.exposedName
}

func (t *Tool) GetDescription() string {
	return t.description
}

func (t *Tool) GetArgSchema() string {
	return t.inputSchema
}

func (t *Tool) GetCategories() []base.ToolCategory {
	return t.categories
}

func summarizeArgs(raw string) string {
	summary := strings.Join(strings.Fields(raw), " ")
	runes := []rune(summary)
	if len(runes) <= 200 {
		return summary
	}
	return string(runes[:200]) + "..."
}

func (t *Tool) Execute(ctx context.Context, argRaw string) (string, error) {
	policy, err := t.caller.ApprovalPolicy(t.serverID)
	if err != nil {
		return "", err
	}

	switch policy {
	case domains.McpApprovalDeny:
		return "", apperrors.ErrMcpToolDenied
	case domains.McpApprovalAuto:
	default:
		prompt := fmt.Sprintf("[MCP:%s] %s(%s)", t.serverName, t.toolName, summarizeArgs(argRaw))
		if _, err := hil.Request(ctx, prompt); err != nil {
			return "", err
		}
	}

	var arguments map[string]any
	if trimmed := strings.TrimSpace(argRaw); trimmed != "" {
		if err := json.Unmarshal([]byte(trimmed), &arguments); err != nil {
			return "", fmt.Errorf("invalid tool arguments: %w", err)
		}
	}
	if arguments == nil {
		arguments = map[string]any{}
	}

	return t.caller.CallTool(ctx, t.serverID, t.toolName, arguments)
}
