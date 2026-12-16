package manager

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeArchive(t *testing.T, names ...string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "plugin.nagare_plugin")
	file, err := os.Create(path)
	require.NoError(t, err)

	writer := zip.NewWriter(file)
	for _, name := range names {
		entry, err := writer.Create(name)
		require.NoError(t, err)
		_, err = entry.Write([]byte("content"))
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	require.NoError(t, file.Close())

	return path
}

func TestUnpackPlugin_ExtractsFiles(t *testing.T) {
	archive := writeArchive(t, "metadata.json", "bin/nagare-plugin")
	dest := t.TempDir()

	require.NoError(t, unpackPlugin(archive, dest))

	_, err := os.Stat(filepath.Join(dest, "metadata.json"))
	assert.NoError(t, err)
	_, err = os.Stat(filepath.Join(dest, "bin", "nagare-plugin"))
	assert.NoError(t, err)
}

func TestUnpackPlugin_RejectsPathTraversal(t *testing.T) {
	archive := writeArchive(t, "../escape.txt")

	err := unpackPlugin(archive, t.TempDir())

	require.Error(t, err)
}

func TestInstallDestination_RejectsEscapingBinary(t *testing.T) {
	_, err := installDestination(filepath.Join(t.TempDir(), "plugin"), "../binary")

	require.Error(t, err)
}
