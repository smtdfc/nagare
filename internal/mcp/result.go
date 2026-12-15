package mcp

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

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

func callResultText(result *mcp.CallToolResult) string {
	if result.StructuredContent != nil {
		if raw, err := json.Marshal(result.StructuredContent); err == nil {
			return string(raw)
		}
	}
	return extractTextContent(result)
}
