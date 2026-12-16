package helpers

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBase64(t *testing.T) {
	assert.Equal(t, "aGVsbG8=", Base64("hello"))
	assert.Equal(t, "", Base64(""))
	// Round-trip through the standard encoding.
	decoded, err := base64.StdEncoding.DecodeString(Base64("nagare"))
	require.NoError(t, err)
	assert.Equal(t, "nagare", string(decoded))
}

func TestPathExists(t *testing.T) {
	dir := t.TempDir()

	exists, err := PathExists(filepath.Join(dir, "nope"))
	require.NoError(t, err)
	assert.False(t, exists)

	file := filepath.Join(dir, "file.txt")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))

	exists, err = PathExists(file)
	require.NoError(t, err)
	assert.True(t, exists)

	// A path whose parent is a file -> stat error other than NotExist.
	exists, err = PathExists(filepath.Join(file, "child"))
	assert.False(t, exists)
	require.Error(t, err)
}
