package modelprovider

import (
	"context"
	"errors"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider/adapters"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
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

// normalizeModels trims, drops empties and de-duplicates model IDs,
// preserving first-seen order.
func normalizeModels(models []string) []string {
	normalized := make([]string, 0, len(models))
	seen := make(map[string]struct{}, len(models))
	for _, model := range models {
		model = strings.TrimSpace(model)
		if model == "" {
			continue
		}
		if _, dup := seen[model]; dup {
			continue
		}
		seen[model] = struct{}{}
		normalized = append(normalized, model)
	}
	return normalized
}

func (m *Manager) AddProvider(ctx context.Context, entity *domains.ModelProvider) (*domains.ModelProvider, error) {
	entity.Models = normalizeModels(entity.Models)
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
	existing, err := m.GetProvider(ctx, entity.ID)
	if err != nil {
		return nil, err
	}
	if entity.APIKey == "" {
		entity.APIKey = existing.APIKey
	}
	// A nil Models list means "not sent": keep the manually added models
	// so plain provider edits do not wipe them.
	if entity.Models == nil {
		entity.Models = existing.Models
	}
	entity.Models = normalizeModels(entity.Models)

	err = m.modelProviderRepo.Update(ctx, entity)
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
	entity, err := m.GetProvider(ctx, id)
	if err != nil {
		return nil, err
	}
	manual := normalizeModels(entity.Models)

	adapter, err := m.GetAdapter(ctx, id)
	if err != nil {
		return nil, err
	}
	if adapter == nil {
		return manual, nil
	}

	fetched, err := adapter.GetModels(ctx)
	if err != nil {
		if len(manual) > 0 {
			m.logError("fetch models failed, serving manually added models", "err", err, "id", id)
			return manual, nil
		}
		return nil, err
	}

	merged := make([]string, 0, len(fetched)+len(manual))
	seen := make(map[string]struct{}, len(fetched)+len(manual))
	for _, model := range append(fetched, manual...) {
		model = strings.TrimSpace(model)
		if model == "" {
			continue
		}
		if _, dup := seen[model]; dup {
			continue
		}
		seen[model] = struct{}{}
		merged = append(merged, model)
	}
	return merged, nil
}

// @Injectable
func NewModelProviderManager(logger *logger.Logger, modelProviderRepo *repositories.ModelProviderRepository) *Manager {
	return &Manager{
		logger:            logger,
		modelProviderRepo: modelProviderRepo,
	}
}
