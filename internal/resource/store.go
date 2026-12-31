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
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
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

var errTooLarge = errors.New("resource exceeds size limit")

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
	ext := ""
	if detectedKind == domains.ResourceKindImage {
		imageExt, supported := imageExtensions[contentType]
		if !supported {
			cleanup()
			return nil, apperrors.ErrResourceUnsupportedType
		}
		ext = imageExt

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
	}

	entity := &domains.Resource{
		Kind:         detectedKind,
		Origin:       origin,
		OriginalName: sanitizeOriginalName(originalName),
		MimeType:     contentType,
		SizeBytes:    written,
		SHA256:       hex.EncodeToString(hasher.Sum(nil)),
		Width:        width,
		Height:       height,
		Metadata:     metadata,
	}
	stored, err := m.commitStored(ctx, tmpPath, dir, ext, entity)
	if err != nil {
		cleanup()
		return nil, err
	}
	return stored, nil
}

func (m *Manager) commitStored(ctx context.Context, tmpPath, dir, ext string, entity *domains.Resource) (*domains.Resource, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	relDir, err := filepath.Rel(m.paths.ResourcesDir, dir)
	if err != nil {
		return nil, err
	}
	storageKey := filepath.Join(relDir, id.String()+ext)
	finalPath, err := m.resolvePath(storageKey)
	if err != nil {
		return nil, err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return nil, err
	}

	entity.ID = id.String()
	entity.StorageKey = filepath.ToSlash(storageKey)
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
