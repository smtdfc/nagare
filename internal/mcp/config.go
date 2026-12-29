package mcp

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
)

const (
	maxToolResultBytes           = 256 * 1024
	maxExposedToolNameLength     = 64
	defaultHistoryToolCategories = "tool:mcp:"
)

var defaultCallTimeout = 60 * time.Second

func NormalizeServerConfig(server *domains.McpServer) {
	server.Name = strings.TrimSpace(server.Name)
	server.Transport = strings.TrimSpace(strings.ToLower(server.Transport))
	server.Command = strings.TrimSpace(server.Command)
	server.Cwd = strings.TrimSpace(server.Cwd)
	server.URL = strings.TrimSpace(server.URL)

	server.ApprovalPolicy = strings.TrimSpace(strings.ToLower(server.ApprovalPolicy))
	if server.ApprovalPolicy == "" {
		server.ApprovalPolicy = domains.McpApprovalAsk
	}

	server.Categories = NormalizeCategories(server.Categories, server.Name)
}

func ValidateServerConfig(server *domains.McpServer) error {
	if server.Name == "" {
		return errors.Join(apperrors.ErrMcpServerInvalid, errors.New("name is required"))
	}

	switch server.Transport {
	case domains.McpTransportStdio:
		if strings.TrimSpace(server.Command) == "" {
			return errors.Join(apperrors.ErrMcpServerInvalid, errors.New("command is required for stdio transport"))
		}
	case domains.McpTransportHTTP:
		if err := validateHTTPURL(server.URL); err != nil {
			return err
		}
	default:
		return errors.Join(apperrors.ErrMcpServerInvalid, fmt.Errorf("transport must be %q or %q", domains.McpTransportStdio, domains.McpTransportHTTP))
	}

	switch server.ApprovalPolicy {
	case domains.McpApprovalAsk, domains.McpApprovalAuto, domains.McpApprovalDeny:
	default:
		return errors.Join(apperrors.ErrMcpServerInvalid, errors.New("approval_policy must be ask, auto or deny"))
	}

	return nil
}

func validateHTTPURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return errors.Join(apperrors.ErrMcpServerInvalid, errors.New("url must be an absolute URL"))
	}

	switch parsed.Scheme {
	case "https":
		return nil
	case "http":
		host := parsed.Hostname()
		if host == "localhost" || host == "::1" {
			return nil
		}
		if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
			return nil
		}
		return errors.Join(apperrors.ErrMcpServerInvalid, errors.New("http url is only allowed for localhost"))
	default:
		return errors.Join(apperrors.ErrMcpServerInvalid, errors.New("url scheme must be https (http only for localhost)"))
	}
}

func NormalizeCategories(categories []string, serverName string) []string {
	out := make([]string, 0, len(categories))
	seen := make(map[string]struct{}, len(categories))
	for _, category := range categories {
		category = strings.ToLower(strings.TrimSpace(category))
		if category == "" {
			continue
		}
		if !strings.HasPrefix(category, "tool:") {
			category = "tool:" + category
		}
		if _, dup := seen[category]; dup {
			continue
		}
		seen[category] = struct{}{}
		out = append(out, category)
	}

	if len(out) == 0 {
		return []string{defaultHistoryToolCategories + SanitizeNamePart(serverName)}
	}

	return out
}

func SanitizeNamePart(s string) string {
	var builder strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
			builder.WriteRune(r)
		default:
			builder.WriteRune('_')
		}
	}

	sanitized := strings.Trim(builder.String(), "_")
	if sanitized == "" {
		return "server"
	}
	return sanitized
}

func ExposedToolName(serverName, toolName string) string {
	base := "mcp_" + SanitizeNamePart(serverName) + "_" + SanitizeNamePart(toolName)
	if len(base) <= maxExposedToolNameLength {
		return base
	}

	hash := sha256.Sum256([]byte(serverName + "/" + toolName))
	suffix := hex.EncodeToString(hash[:])[:8]
	cut := maxExposedToolNameLength - len(suffix) - 1
	return base[:cut] + "_" + suffix
}
