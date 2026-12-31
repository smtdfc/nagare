package resource

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

type Manager struct {
	repo      *repositories.ResourceRepository
	paths     *filesystem.DataPaths
	logger    *logger.Logger
	maxUpload int64
}

func (m *Manager) Get(ctx context.Context, id string) (*domains.Resource, error) {
	if strings.TrimSpace(id) == "" {
		return nil, apperrors.ErrResourceInvalid
	}
	entity, err := m.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrResourceNotFound
		}
		return nil, err
	}
	return entity, nil
}

func (m *Manager) Open(ctx context.Context, id string) (*domains.Resource, *os.File, error) {
	entity, err := m.Get(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	path, err := m.resolvePath(entity.StorageKey)
	if err != nil {
		return nil, nil, err
	}

	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil, apperrors.ErrResourceNotFound
		}
		return nil, nil, err
	}

	return entity, file, nil
}

func (m *Manager) Read(ctx context.Context, id string) (*domains.Resource, []byte, error) {
	entity, file, err := m.Open(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, m.maxUpload+1))
	if err != nil {
		return nil, nil, err
	}
	if int64(len(data)) > m.maxUpload && m.maxUpload > 0 {
		return nil, nil, apperrors.ErrResourceTooLarge
	}
	return entity, data, nil
}

func (m *Manager) ReadImage(ctx context.Context, id string) (*domains.Resource, []byte, error) {
	entity, err := m.Get(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if entity.Kind != domains.ResourceKindImage {
		return nil, nil, apperrors.ErrResourceUnsupportedType
	}
	return m.Read(ctx, id)
}

func (m *Manager) Delete(ctx context.Context, id string) error {
	entity, err := m.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrResourceNotFound
		}
		return err
	}

	if err := m.repo.SoftDelete(ctx, id); err != nil {
		return err
	}

	path, err := m.resolvePath(entity.StorageKey)
	if err != nil {
		m.logWarn("resolve resource path for delete failed", "resource_id", id, "storage_key", entity.StorageKey, "err", err)
		return nil
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		m.logWarn("remove resource file failed", "resource_id", id, "path", path, "err", err)
	}
	return nil
}

func (m *Manager) logWarn(message string, args ...any) {
	if m.logger != nil {
		m.logger.Warn(message, args...)
	}
}

// @Injectable
func NewManager(repo *repositories.ResourceRepository, paths *filesystem.DataPaths, logger *logger.Logger) *Manager {
	return &Manager{
		repo:      repo,
		paths:     paths,
		logger:    logger,
		maxUpload: defaultMaxUploadBytes,
	}
}
