package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/smtdfc/nagare/core/domains"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/hil"
	"github.com/smtdfc/nagare/core/tool/base"
)

const fallbackToolSchema = `{"type":"object","properties":{}}`

type toolProxy struct {
	manager     *Manager
	serverID    string
	toolName    string
	exposedName string
	description string
	inputSchema string
	categories  []base.ToolCategory
}

func newToolProxy(manager *Manager, entry *session, tool *mcp.Tool, exposedName string) *toolProxy {
	text := tool.Title
	if text == "" {
		text = tool.Description
	}
	if text == "" {
		text = tool.Name
	}
	description := fmt.Sprintf("[MCP: %s] %s", entry.config.Name, text)

	schema, _ := normalizeToolSchema(tool.InputSchema)

	categories := make([]base.ToolCategory, len(entry.config.Categories))
	copy(categories, entry.config.Categories)

	return &toolProxy{
		manager:     manager,
		serverID:    entry.serverID,
		toolName:    tool.Name,
		exposedName: exposedName,
		description: description,
		inputSchema: schema,
		categories:  categories,
	}
}

func normalizeToolSchema(value any) (string, json.RawMessage) {
	if value == nil {
		return fallbackToolSchema, json.RawMessage(fallbackToolSchema)
	}

	raw, err := json.Marshal(value)
	if err != nil {
		return fallbackToolSchema, json.RawMessage(fallbackToolSchema)
	}

	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		return fallbackToolSchema, json.RawMessage(fallbackToolSchema)
	}

	return string(raw), raw
}

func (p *toolProxy) GetName() string {
	return p.exposedName
}

func (p *toolProxy) GetDescription() string {
	return p.description
}

func (p *toolProxy) GetArgSchema() string {
	return p.inputSchema
}

func (p *toolProxy) GetCategories() []base.ToolCategory {
	return p.categories
}

func summarizeArgs(raw string) string {
	summary := strings.Join(strings.Fields(raw), " ")
	runes := []rune(summary)
	if len(runes) <= 200 {
		return summary
	}
	return string(runes[:200]) + "..."
}

func truncateToolResult(text string) string {
	if len(text) <= maxToolResultBytes {
		return text
	}
	cut := text[:maxToolResultBytes]
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	return cut + "\n...[truncated]"
}

func extractTextContent(result *mcp.CallToolResult) string {
	parts := make([]string, 0, len(result.Content))
	for _, item := range result.Content {
		switch v := item.(type) {
		case *mcp.TextContent:
			parts = append(parts, v.Text)
		case *mcp.ImageContent:
			parts = append(parts, "[image content omitted]")
		case *mcp.AudioContent:
			parts = append(parts, "[audio content omitted]")
		case *mcp.EmbeddedResource:
			parts = append(parts, "[embedded resource omitted]")
		default:
			parts = append(parts, "[content omitted]")
		}
	}
	return strings.Join(parts, "\n")
}

func (p *toolProxy) Execute(ctx context.Context, argRaw string) (string, error) {
	entry, config, client, err := p.manager.sessionForCall(p.serverID)
	if err != nil {
		return "", err
	}

	switch config.ApprovalPolicy {
	case domains.McpApprovalDeny:
		return "", apperrors.ErrMcpToolDenied
	case domains.McpApprovalAuto:
	default:
		prompt := fmt.Sprintf("[MCP:%s] %s(%s)", config.Name, p.toolName, summarizeArgs(argRaw))
		if _, err := hil.Request(ctx, prompt); err != nil {
			return "", err
		}
	}

	var arguments map[string]any
	if trimmed := strings.TrimSpace(argRaw); trimmed != "" {
		if err := json.Unmarshal([]byte(trimmed), &arguments); err != nil {
			return "", errors.Join(apperrors.ErrMcpCallFailed, fmt.Errorf("invalid tool arguments: %w", err))
		}
	}
	if arguments == nil {
		arguments = map[string]any{}
	}

	callCtx, cancel := context.WithTimeout(ctx, defaultCallTimeout)
	defer cancel()

	entry.callMu.Lock()
	result, err := client.CallTool(callCtx, &mcp.CallToolParams{Name: p.toolName, Arguments: arguments})
	entry.callMu.Unlock()
	if err != nil {
		return "", errors.Join(apperrors.ErrMcpCallFailed, err)
	}

	text := ""
	if result.StructuredContent != nil {
		if raw, err := json.Marshal(result.StructuredContent); err == nil {
			text = string(raw)
		}
	}
	if text == "" {
		text = extractTextContent(result)
	}

	if result.IsError {
		if text == "" {
			text = "mcp tool returned an error"
		}
		return "", fmt.Errorf("%s", truncateToolResult(text))
	}

	return truncateToolResult(text), nil
}
