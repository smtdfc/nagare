package resource

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestManager(t *testing.T) *Manager {
	t.Helper()

	dir := t.TempDir()
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(dir, "main.db"),
		ResourcesDir:     filepath.Join(dir, "resources"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	return NewManager(repositories.NewResourceRepository(db), &filesystem.DataPaths{
		ResourcesDir: filepath.Join(dir, "resources"),
	}, logger.NewLogger())
}

func samplePNG(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func TestManager_SaveUploadImageAndReadBack(t *testing.T) {
	mgr := newTestManager(t)
	ctx := context.Background()
	data := samplePNG(t)

	entity, err := mgr.SaveUpload(ctx, bytes.NewReader(data), "photo.png")
	require.NoError(t, err)
	assert.Equal(t, "image", entity.Kind)
	assert.Equal(t, "image/png", entity.MimeType)
	assert.Equal(t, int64(len(data)), entity.SizeBytes)
	assert.Equal(t, 3, entity.Width)
	assert.Equal(t, 2, entity.Height)
	assert.NotEmpty(t, entity.SHA256)
	assert.Contains(t, entity.StorageKey, entity.ID)

	loaded, got, err := mgr.ReadImage(ctx, entity.ID)
	require.NoError(t, err)
	assert.Equal(t, entity.ID, loaded.ID)
	assert.Equal(t, data, got)
}

func TestManager_SaveUploadDetectsKindAndReadImageGuard(t *testing.T) {
	mgr := newTestManager(t)
	ctx := context.Background()

	entity, err := mgr.SaveUpload(ctx, bytes.NewReader([]byte("not an image")), "fake.png")
	require.NoError(t, err)
	assert.Equal(t, "file", entity.Kind)

	loaded, data, err := mgr.Read(ctx, entity.ID)
	require.NoError(t, err)
	assert.Equal(t, entity.ID, loaded.ID)
	assert.Equal(t, "not an image", string(data))

	_, _, err = mgr.ReadImage(ctx, entity.ID)
	assert.ErrorIs(t, err, apperrors.ErrResourceUnsupportedType)

	_, err = mgr.Get(ctx, "../secret")
	_ = err
	_, _, err = mgr.Open(ctx, "missing")
	assert.ErrorIs(t, err, apperrors.ErrResourceNotFound)
}

func TestManager_ImportFile(t *testing.T) {
	mgr := newTestManager(t)
	ctx := context.Background()

	source := filepath.Join(t.TempDir(), "shot.png")
	require.NoError(t, os.WriteFile(source, samplePNG(t), 0o644))

	entity, err := mgr.ImportFile(ctx, source, "tool", `{"tool":"screenshot"}`)
	require.NoError(t, err)
	assert.Equal(t, "image", entity.Kind)
	assert.Equal(t, "tool", entity.Origin)
	assert.Contains(t, entity.StorageKey, "artifacts")
}
