package resource

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

const (
	defaultMaxUploadBytes = 10 << 20
	maxImagePixels        = 40_000_000
	sniffLength           = 512
)

var imageExtensions = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

func detectKind(contentType string) string {
	switch {
	case strings.HasPrefix(contentType, "image/"):
		return domains.ResourceKindImage
	case strings.HasPrefix(contentType, "audio/"):
		return domains.ResourceKindAudio
	case strings.HasPrefix(contentType, "video/"):
		return domains.ResourceKindVideo
	default:
		return domains.ResourceKindFile
	}
}

func sanitizeOriginalName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	if name == "" || name == "." {
		return ""
	}
	return name
}

var errTooLarge = errors.New("resource exceeds size limit")

type Manager struct {
	repo      *repositories.ResourceRepository
	paths     *filesystem.DataPaths
	logger    *logger.Logger
	maxUpload int64
}

func (m *Manager) storageDir(kind, origin string) string {
	if origin == domains.ResourceOriginTool || origin == domains.ResourceOriginPlugin {
		return filepath.Join(m.paths.ResourcesDir, "artifacts")
	}
	switch kind {
	case domains.ResourceKindImage:
		return filepath.Join(m.paths.ResourcesDir, "images")
	case domains.ResourceKindAudio:
		return filepath.Join(m.paths.ResourcesDir, "audio")
	case domains.ResourceKindVideo:
		return filepath.Join(m.paths.ResourcesDir, "video")
	default:
		return filepath.Join(m.paths.ResourcesDir, "files")
	}
}

func (m *Manager) resolvePath(storageKey string) (string, error) {
	if storageKey == "" || filepath.IsAbs(storageKey) {
		return "", apperrors.ErrResourceInvalid
	}

	root := filepath.Clean(m.paths.ResourcesDir)
	target := filepath.Clean(filepath.Join(root, storageKey))
	rel, err := filepath.Rel(root, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", apperrors.ErrResourceInvalid
	}
	return target, nil
}

func (m *Manager) store(ctx context.Context, kind, origin string, reader io.Reader, originalName string, metadata string) (*domains.Resource, error) {
	if m.repo == nil || m.paths == nil || m.paths.ResourcesDir == "" {
		return nil, apperrors.ErrSaveResourceFailed
	}
	if origin == "" {
		origin = domains.ResourceOriginUpload
	}

	detectedKind := kind
	if detectedKind == "" {
		peek := make([]byte, sniffLength)
		n, err := io.ReadFull(reader, peek)
		if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
			m.logWarn("read resource prefix failed", "err", err)
		}
		if n > 0 {
			detectedKind = detectKind(http.DetectContentType(peek[:n]))
			reader = io.MultiReader(bytes.NewReader(peek[:n]), reader)
		} else {
			detectedKind = domains.ResourceKindFile
		}
	}

	dir := m.storageDir(detectedKind, origin)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	tmp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return nil, err
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		if err := os.Remove(tmpPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			m.logWarn("remove temporary resource file failed", "path", tmpPath, "err", err)
		}
	}

	limit := m.maxUpload
	if limit <= 0 {
		limit = defaultMaxUploadBytes
	}

	hasher := sha256.New()
	writer := io.MultiWriter(tmp, hasher)
	var sniffed []byte
	written, copyErr := io.Copy(writer, &sniffReader{reader: reader, limit: limit, sniffed: &sniffed})
	closeErr := tmp.Close()
	if copyErr != nil {
		cleanup()
		if errors.Is(copyErr, errTooLarge) {
			return nil, apperrors.ErrResourceTooLarge
		}
		return nil, copyErr
	}
	if closeErr != nil {
		cleanup()
		return nil, closeErr
	}

	contentType := http.DetectContentType(sniffed)
	width, height := 0, 0
	if detectedKind == domains.ResourceKindImage {
		ext, supported := imageExtensions[contentType]
		if !supported {
			cleanup()
			return nil, apperrors.ErrResourceUnsupportedType
		}

		config, _, err := image.DecodeConfig(bytes.NewReader(sniffed))
		if err != nil {
			// Sniff bytes alone may not cover the image header for every
			// format; fall back to decoding the stored bytes.
			data, readErr := os.ReadFile(tmpPath)
			if readErr != nil {
				cleanup()
				return nil, readErr
			}
			config, _, err = image.DecodeConfig(bytes.NewReader(data))
			if err != nil {
				cleanup()
				return nil, apperrors.ErrResourceUnsupportedType
			}
		}
		width, height = config.Width, config.Height
		if width <= 0 || height <= 0 || int64(width)*int64(height) > maxImagePixels {
			cleanup()
			return nil, apperrors.ErrResourceInvalid
		}

		id, err := uuid.NewV7()
		if err != nil {
			cleanup()
			return nil, err
		}

		relDir, err := filepath.Rel(m.paths.ResourcesDir, dir)
		if err != nil {
			cleanup()
			return nil, err
		}
		storageKey := filepath.Join(relDir, id.String()+ext)
		finalPath, err := m.resolvePath(storageKey)
		if err != nil {
			cleanup()
			return nil, err
		}
		if err := os.Rename(tmpPath, finalPath); err != nil {
			cleanup()
			return nil, err
		}
		tmpPath = ""

		entity := &domains.Resource{
			ID:           id.String(),
			Kind:         detectedKind,
			Origin:       origin,
			StorageKey:   filepath.ToSlash(storageKey),
			OriginalName: sanitizeOriginalName(originalName),
			MimeType:     contentType,
			SizeBytes:    written,
			SHA256:       hex.EncodeToString(hasher.Sum(nil)),
			Width:        width,
			Height:       height,
			Metadata:     metadata,
		}
		if err := m.repo.Create(ctx, entity); err != nil {
			if removeErr := os.Remove(finalPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
				m.logWarn("remove resource file after persist failure failed", "path", finalPath, "err", removeErr)
			}
			return nil, err
		}
		return entity, nil
	}

	id, err := uuid.NewV7()
	if err != nil {
		cleanup()
		return nil, err
	}
	relDir, err := filepath.Rel(m.paths.ResourcesDir, dir)
	if err != nil {
		cleanup()
		return nil, err
	}
	storageKey := filepath.Join(relDir, id.String())
	finalPath, err := m.resolvePath(storageKey)
	if err != nil {
		cleanup()
		return nil, err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		cleanup()
		return nil, err
	}

	entity := &domains.Resource{
		ID:           id.String(),
		Kind:         detectedKind,
		Origin:       origin,
		StorageKey:   filepath.ToSlash(storageKey),
		OriginalName: sanitizeOriginalName(originalName),
		MimeType:     contentType,
		SizeBytes:    written,
		SHA256:       hex.EncodeToString(hasher.Sum(nil)),
		Metadata:     metadata,
	}
	if err := m.repo.Create(ctx, entity); err != nil {
		if removeErr := os.Remove(finalPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			m.logWarn("remove resource file after persist failure failed", "path", finalPath, "err", removeErr)
		}
		return nil, err
	}
	return entity, nil
}

func (m *Manager) SaveUpload(ctx context.Context, reader io.Reader, originalName string) (*domains.Resource, error) {
	return m.store(ctx, "", domains.ResourceOriginUpload, reader, originalName, "")
}

func (m *Manager) ImportFile(ctx context.Context, sourcePath, origin, metadata string) (*domains.Resource, error) {
	file, err := os.Open(sourcePath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	if origin == "" {
		origin = domains.ResourceOriginTool
	}
	return m.store(ctx, "", origin, file, filepath.Base(sourcePath), metadata)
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
