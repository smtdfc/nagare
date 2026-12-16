package modelprovider

import (
	"context"
	"errors"

	"github.com/smtdfc/nagare/core/datastore/database/repositories"
	"github.com/smtdfc/nagare/core/domains"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/modelprovider/adapters"
	"github.com/smtdfc/nagare/pkgs/logger"
)

type Manager struct {
	logger            *logger.Logger
	modelProviderRepo *repositories.ModelProviderRepository
}

func (m *Manager) logError(message string, args ...any) {
	if m.logger == nil {
		return
	}
	m.logger.Error(message, args...)
}

func (m *Manager) AddProvider(ctx context.Context, entity *domains.ModelProvider) (*domains.ModelProvider, error) {
	err := m.modelProviderRepo.Create(ctx, entity)
	if err != nil {
		m.logError("add model provider failed", "err", err)
		return nil, apperrors.ErrAddModelProviderFailed
	}

	return entity, nil
}

func (m *Manager) GetProvider(ctx context.Context, id string) (*domains.ModelProvider, error) {
	entity, err := m.modelProviderRepo.GetByID(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrModelProviderNotFound
	}
	if err != nil {
		m.logError("get model provider failed", "err", err, "id", id)
		return nil, apperrors.ErrGetModelProviderFailed
	}

	return entity, nil
}

func (m *Manager) ListProviders(ctx context.Context) ([]*domains.ModelProvider, error) {
	entities, err := m.modelProviderRepo.List(ctx)
	if err != nil {
		m.logError("list model providers failed", "err", err)
		return nil, apperrors.ErrListModelProvidersFailed
	}

	return entities, nil
}

func (m *Manager) UpdateProvider(ctx context.Context, entity *domains.ModelProvider) (*domains.ModelProvider, error) {
	if entity.APIKey == "" {
		existing, err := m.GetProvider(ctx, entity.ID)
		if err != nil {
			return nil, err
		}
		entity.APIKey = existing.APIKey
	}

	err := m.modelProviderRepo.Update(ctx, entity)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrModelProviderNotFound
	}
	if err != nil {
		m.logError("update model provider failed", "err", err, "id", entity.ID)
		return nil, apperrors.ErrUpdateModelProviderFailed
	}

	return entity, nil
}

func (m *Manager) DeleteProvider(ctx context.Context, id string) (*domains.ModelProvider, error) {
	entity, err := m.GetProvider(ctx, id)
	if err != nil {
		return nil, err
	}

	err = m.modelProviderRepo.Delete(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrModelProviderNotFound
	}
	if err != nil {
		m.logError("delete model provider failed", "err", err, "id", id)
		return nil, apperrors.ErrDeleteModelProviderFailed
	}

	return entity, nil
}

func (m *Manager) GetAdapter(ctx context.Context, id string) (adapters.Adapter, error) {
	modelProvider, err := m.GetProvider(ctx, id)
	if err != nil {
		return nil, err
	}

	if modelProvider.Compatible == domains.OpenAI {
		return adapters.NewOpenAIAdapter(
			modelProvider.BaseURL,
			modelProvider.APIKey,
			m.logger,
		), nil
	}
	return nil, nil
}

func (m *Manager) GetModels(ctx context.Context, id string) ([]string, error) {
	adapter, err := m.GetAdapter(ctx, id)
	if err != nil {
		return nil, err
	}

	return adapter.GetModels(ctx)
}

// @Injectable
func NewModelProviderManager(logger *logger.Logger, modelProviderRepo *repositories.ModelProviderRepository) *Manager {
	return &Manager{
		logger:            logger,
		modelProviderRepo: modelProviderRepo,
	}
}
