package services

import (
	"context"
	"errors"
	"io"

	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/resource"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

type ResourceService struct {
	resourceMgr *resource.Manager
	mapper      *mappers.ResourceMapper
	logger      *logger.Logger
}

func (s *ResourceService) Upload(ctx context.Context, reader io.Reader, originalName string) (*rest.UploadResourceResponse, error) {
	entity, err := s.resourceMgr.SaveUpload(ctx, reader, originalName)
	if err != nil {
		if errors.Is(err, apperrors.ErrResourceInvalid) || errors.Is(err, apperrors.ErrResourceTooLarge) || errors.Is(err, apperrors.ErrResourceUnsupportedType) {
			return nil, err
		}
		s.warn("save uploaded resource failed", "err", err, "original_name", originalName)
		return nil, apperrors.ErrSaveResourceFailed
	}

	return &rest.UploadResourceResponse{Resource: s.mapper.ToDto(entity)}, nil
}

func (s *ResourceService) Get(ctx context.Context, id string) (*rest.GetResourceResponse, error) {
	entity, err := s.resourceMgr.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	return &rest.GetResourceResponse{Resource: s.mapper.ToDto(entity)}, nil
}

// Content loads a resource and its bytes for the HTTP content endpoint.
// Reading happens here, in the service layer, so the controller only maps
// the result onto HTTP headers and body.
func (s *ResourceService) Content(ctx context.Context, id string) (*rest.Resource, []byte, error) {
	entity, data, err := s.resourceMgr.Read(ctx, id)
	if err != nil {
		if errors.Is(err, apperrors.ErrResourceNotFound) || errors.Is(err, apperrors.ErrResourceInvalid) || errors.Is(err, apperrors.ErrResourceTooLarge) || errors.Is(err, apperrors.ErrResourceUnsupportedType) {
			return nil, nil, err
		}
		s.warn("read resource content failed", "err", err, "resource_id", id)
		return nil, nil, apperrors.ErrGetResourceFailed
	}

	return s.mapper.ToDto(entity), data, nil
}

func (s *ResourceService) Delete(ctx context.Context, id string) error {
	return s.resourceMgr.Delete(ctx, id)
}

func (s *ResourceService) warn(message string, args ...any) {
	if s.logger != nil {
		s.logger.Warn(message, args...)
	}
}

// @Injectable
func NewResourceService(resourceMgr *resource.Manager, mapper *mappers.ResourceMapper, log *logger.Logger) *ResourceService {
	return &ResourceService{
		resourceMgr: resourceMgr,
		mapper:      mapper,
		logger:      log,
	}
}
