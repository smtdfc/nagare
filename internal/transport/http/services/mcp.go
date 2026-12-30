package services

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/mcp"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

type McpService struct {
	mcpMgr *mcp.Manager
	mapper *mappers.McpServerMapper
	logger *logger.Logger
}

func (s *McpService) compose(ctx context.Context, entity *domains.McpServer) *rest.McpServer {
	status, err := s.mcpMgr.Status(ctx, entity.ID)
	if err != nil {
		if s.logger != nil {
			s.logger.Debug("compose mcp server status failed", "err", err, "server_id", entity.ID)
		}
		status = nil
	}
	return s.mapper.ToDto(entity, status)
}

func (s *McpService) List(ctx context.Context) (*rest.ListMcpServersResponse, error) {
	entities, err := s.mcpMgr.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*rest.McpServer, len(entities))
	for i, entity := range entities {
		result[i] = s.compose(ctx, entity)
	}

	return &rest.ListMcpServersResponse{Servers: result}, nil
}

func (s *McpService) Create(ctx context.Context, request *rest.McpServerCreate) (*rest.CreateMcpServerResponse, error) {
	if request == nil {
		return nil, apperrors.ErrBadRequest
	}

	enabled := true
	if request.Enabled != nil {
		enabled = *request.Enabled
	}

	entity := &domains.McpServer{
		Name:           request.Name,
		Transport:      request.Transport,
		Command:        request.Command,
		Args:           request.Args,
		Env:            request.Env,
		Cwd:            request.Cwd,
		URL:            request.URL,
		Headers:        request.Headers,
		Categories:     request.Categories,
		ApprovalPolicy: request.ApprovalPolicy,
		Enabled:        enabled,
	}

	created, err := s.mcpMgr.Create(ctx, entity)
	if err != nil {
		return nil, err
	}

	return &rest.CreateMcpServerResponse{Server: s.compose(ctx, created)}, nil
}

func (s *McpService) Get(ctx context.Context, id string) (*rest.GetMcpServerResponse, error) {
	entity, err := s.mcpMgr.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	return &rest.GetMcpServerResponse{Server: s.compose(ctx, entity)}, nil
}

func (s *McpService) Update(ctx context.Context, id string, request *rest.McpServerUpdate) (*rest.UpdateMcpServerResponse, error) {
	if request == nil {
		return nil, apperrors.ErrBadRequest
	}

	existing, err := s.mcpMgr.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	updated := *existing
	if request.Name != nil {
		updated.Name = *request.Name
	}
	if request.Transport != nil {
		updated.Transport = *request.Transport
	}
	if request.Command != nil {
		updated.Command = *request.Command
	}
	if request.Args != nil {
		updated.Args = request.Args
	}
	if request.Cwd != nil {
		updated.Cwd = *request.Cwd
	}
	if request.URL != nil {
		updated.URL = *request.URL
	}
	if request.Categories != nil {
		updated.Categories = request.Categories
	}
	if request.ApprovalPolicy != nil {
		updated.ApprovalPolicy = *request.ApprovalPolicy
	}
	if request.Enabled != nil {
		updated.Enabled = *request.Enabled
	}

	if request.ClearSecrets {
		updated.Env = nil
		updated.Headers = nil
	} else {
		if len(request.Env) > 0 {
			updated.Env = request.Env
		}
		if len(request.Headers) > 0 {
			updated.Headers = request.Headers
		}
	}

	saved, err := s.mcpMgr.Update(ctx, id, &updated)
	if err != nil {
		return nil, err
	}

	return &rest.UpdateMcpServerResponse{Server: s.compose(ctx, saved)}, nil
}

func (s *McpService) Delete(ctx context.Context, id string) error {
	return s.mcpMgr.Delete(ctx, id)
}

func (s *McpService) Connect(ctx context.Context, id string) (*rest.McpServerStatus, error) {
	if err := s.mcpMgr.Connect(ctx, id); err != nil {
		return nil, err
	}

	return s.Status(ctx, id)
}

func (s *McpService) Disconnect(ctx context.Context, id string) (*rest.McpServerStatus, error) {
	if err := s.mcpMgr.Disconnect(ctx, id); err != nil {
		return nil, err
	}

	return s.Status(ctx, id)
}

func (s *McpService) Status(ctx context.Context, id string) (*rest.McpServerStatus, error) {
	status, err := s.mcpMgr.Status(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.mapper.ToStatusDto(status), nil
}

func (s *McpService) ListTools(ctx context.Context, id string) (*rest.ListMcpToolsResponse, error) {
	tools, err := s.mcpMgr.ListTools(ctx, id)
	if err != nil {
		return nil, err
	}

	return &rest.ListMcpToolsResponse{Tools: s.mapper.ToToolDtoList(tools)}, nil
}

func (s *McpService) RefreshTools(ctx context.Context, id string) (*rest.ListMcpToolsResponse, error) {
	tools, err := s.mcpMgr.RefreshTools(ctx, id)
	if err != nil {
		return nil, err
	}

	return &rest.ListMcpToolsResponse{Tools: s.mapper.ToToolDtoList(tools)}, nil
}

// @Injectable
func NewMcpService(mcpMgr *mcp.Manager, mapper *mappers.McpServerMapper, log *logger.Logger) *McpService {
	return &McpService{mcpMgr: mcpMgr, mapper: mapper, logger: log}
}
