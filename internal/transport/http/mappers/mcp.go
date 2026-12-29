package mappers

import (
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type McpServerMapper struct{}

func hasAuthorizationHeader(headers map[string]string) bool {
	for key := range headers {
		if strings.EqualFold(key, "Authorization") {
			return true
		}
	}
	return false
}

func (m *McpServerMapper) ToDto(entity *domains.McpServer, status *domains.McpSessionStatus) *rest.McpServer {
	if entity == nil {
		return nil
	}

	dto := &rest.McpServer{
		ID:             entity.ID,
		Name:           entity.Name,
		Transport:      entity.Transport,
		Command:        entity.Command,
		Args:           entity.Args,
		Cwd:            entity.Cwd,
		URL:            entity.URL,
		Categories:     entity.Categories,
		ApprovalPolicy: entity.ApprovalPolicy,
		Enabled:        entity.Enabled,
		Status:         domains.McpStateDisconnected,
		HasEnv:         len(entity.Env) > 0,
		HasAuth:        hasAuthorizationHeader(entity.Headers),
	}
	if status != nil {
		dto.Status = status.State
		dto.ToolCount = status.ToolCount
		dto.LastError = status.LastError
	}

	return dto
}

func (m *McpServerMapper) ToStatusDto(status *domains.McpSessionStatus) *rest.McpServerStatus {
	if status == nil {
		return &rest.McpServerStatus{State: domains.McpStateDisconnected}
	}

	return &rest.McpServerStatus{
		State:           status.State,
		ServerName:      status.ServerName,
		ServerVersion:   status.ServerVersion,
		ProtocolVersion: status.ProtocolVersion,
		ToolCount:       status.ToolCount,
		ConnectedAt:     status.ConnectedAt,
		LastError:       status.LastError,
	}
}

func (m *McpServerMapper) ToToolDto(tool *domains.McpTool) *rest.McpTool {
	if tool == nil {
		return nil
	}

	return &rest.McpTool{
		Name:        tool.Name,
		ExposedName: tool.ExposedName,
		Title:       tool.Title,
		Description: tool.Description,
		Categories:  tool.Categories,
		InputSchema: tool.InputSchema,
	}
}

func (m *McpServerMapper) ToToolDtoList(tools []*domains.McpTool) []*rest.McpTool {
	result := make([]*rest.McpTool, len(tools))
	for i, tool := range tools {
		result[i] = m.ToToolDto(tool)
	}
	return result
}

// @Injectable
func NewMcpServerMapper() *McpServerMapper {
	return &McpServerMapper{}
}
