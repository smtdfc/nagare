package helpers

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDataDir_EnvOverride(t *testing.T) {
	t.Setenv("NAGARE_DATA_DIR", "/custom/dir")
	assert.Equal(t, "/custom/dir", DataDir())
}

func TestDataDir_Default(t *testing.T) {
	t.Setenv("NAGARE_DATA_DIR", "")
	dir := DataDir()
	assert.NotEmpty(t, dir)
	assert.True(t, filepath.IsAbs(dir))
	assert.Equal(t, ".nagare", filepath.Base(dir))
}

func TestConstants(t *testing.T) {
	assert.Equal(t, "nagare:authentication", AuthKeyName)
	assert.Equal(t, "nagare", TokenIssuer)
	assert.Equal(t, "user", DefaultOwner)
	assert.Equal(t, int64(48*60*60)*int64(1e9), DefaultTTL.Nanoseconds())
}

func TestKeyStore_Ensure_GeneratesAndReuses(t *testing.T) {
	dir := t.TempDir()
	store := NewKeyStore(dir)

	first, err := store.Ensure("mykey")
	require.NoError(t, err)
	require.NotEmpty(t, first.Public)
	require.NotEmpty(t, first.Private)

	second, err := store.Ensure("mykey")
	require.NoError(t, err)
	assert.Equal(t, first.Public, second.Public)
	assert.Equal(t, first.Private, second.Private)
}

func TestKeyStore_PathUsesBase64Names(t *testing.T) {
	dir := t.TempDir()
	store := NewKeyStore(dir)

	pub, pri := store.paths("mykey")
	assert.Equal(t, filepath.Join(dir, "keys", "bXlrZXk=", "bXlrZXlfcHVi"), pub)
	assert.Equal(t, filepath.Join(dir, "keys", "bXlrZXk=", "bXlrZXlfcHJpdmF0ZQ=="), pri)
}

func TestKeyStore_PersistsAcrossInstances(t *testing.T) {
	dir := t.TempDir()

	first, err := NewKeyStore(dir).Ensure("mykey")
	require.NoError(t, err)

	reloaded, err := NewKeyStore(dir).Ensure("mykey")
	require.NoError(t, err)
	assert.Equal(t, first.Private, reloaded.Private)
}

func TestKeyStore_FilePermissions(t *testing.T) {
	dir := t.TempDir()
	_, err := NewKeyStore(dir).Ensure("mykey")
	require.NoError(t, err)

	pub, pri := NewKeyStore(dir).paths("mykey")
	for _, path := range []string{pub, pri} {
		info, statErr := os.Stat(path)
		require.NoError(t, statErr)
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	}
}
