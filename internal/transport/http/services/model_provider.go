package services

import (
	"context"

	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type ModelProviderService struct {
	modelProviderMapper *mappers.ModelProviderMapper
	modelProviderMgr    *modelprovider.Manager
}

func (m *ModelProviderService) AddModelProvider(ctx context.Context, request *rest.AddModelProviderRequest) (*rest.AddModelProviderResponse, error) {
	if request == nil {
		return nil, apperrors.ErrBadRequest
	}

	entity := m.modelProviderMapper.ToDomainFromCreateDto(&request.ModelProvider)
	data, err := m.modelProviderMgr.AddProvider(ctx, entity)
	if err != nil {
		return nil, err
	}

	return &rest.AddModelProviderResponse{
		ModelProvider: m.modelProviderMapper.ToDto(data),
	}, nil
}

func (m *ModelProviderService) GetModelProvider(ctx context.Context, request *rest.GetModelProviderRequest) (*rest.GetModelProviderResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	data, err := m.modelProviderMgr.GetProvider(ctx, request.ID)
	if err != nil {
		return nil, err
	}

	return &rest.GetModelProviderResponse{
		ModelProvider: m.modelProviderMapper.ToDto(data),
	}, nil
}

func (m *ModelProviderService) ListModelProviders(ctx context.Context) (*rest.ListModelProvidersResponse, error) {
	data, err := m.modelProviderMgr.ListProviders(ctx)
	if err != nil {
		return nil, err
	}

	return &rest.ListModelProvidersResponse{
		ModelProviders: m.modelProviderMapper.ToDtoList(data),
	}, nil
}

func (m *ModelProviderService) UpdateModelProvider(ctx context.Context, request *rest.UpdateModelProviderRequest) (*rest.UpdateModelProviderResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	entity := m.modelProviderMapper.ToDomainFromUpdateDto(&request.ModelProvider)
	entity.ID = request.ID
	data, err := m.modelProviderMgr.UpdateProvider(ctx, entity)
	if err != nil {
		return nil, err
	}

	return &rest.UpdateModelProviderResponse{
		ModelProvider: m.modelProviderMapper.ToDto(data),
	}, nil
}

func (m *ModelProviderService) DeleteModelProvider(ctx context.Context, request *rest.DeleteModelProviderRequest) (*rest.DeleteModelProviderResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	_, err := m.modelProviderMgr.DeleteProvider(ctx, request.ID)
	if err != nil {
		return nil, err
	}

	return &rest.DeleteModelProviderResponse{}, nil
}

func (m *ModelProviderService) GetModels(ctx context.Context, request *rest.GetModelsRequest) (*rest.GetModelsResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	data, err := m.modelProviderMgr.GetModels(ctx, request.ID)
	if err != nil {
		return nil, err
	}

	return &rest.GetModelsResponse{
		Models: data,
	}, nil
}

// @Injectable
func NewModelProviderService(modelProviderMapper *mappers.ModelProviderMapper, modelProviderMgr *modelprovider.Manager) *ModelProviderService {
	return &ModelProviderService{
		modelProviderMapper: modelProviderMapper,
		modelProviderMgr:    modelProviderMgr,
	}
}
