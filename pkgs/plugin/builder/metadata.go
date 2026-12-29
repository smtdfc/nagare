package builder

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"github.com/nagare-agent/nagare/v2/pkgs/helpers"
	"github.com/nagare-agent/nagare/v2/pkgs/plugin/metadata"
)

func loadMetadata(metadataFile string) (*metadata.PluginMetadata, error) {
	_, err := os.Stat(metadataFile)
	if errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("metadata file not exist")
	}

	metadataContent, err := os.ReadFile(metadataFile)
	if err != nil {
		return nil, err
	}

	pluginMetadata, err := helpers.UnmarshalJson[metadata.PluginMetadata](string(metadataContent))
	if err != nil {
		return nil, err
	}

	return pluginMetadata, nil
}

func validateMetadata(pluginMetadata *metadata.PluginMetadata) error {
	return pluginMetadata.Validate()
}

func loadConfigSchema(cwd, relPath string) (*metadata.ConfigSchema, error) {
	return metadata.LoadConfigSchema(filepath.Join(cwd, filepath.FromSlash(relPath)))
}

func copyConfigSchema(cwd, pkgDir, relPath string) error {
	content, err := os.ReadFile(filepath.Join(cwd, filepath.FromSlash(relPath)))
	if err != nil {
		return err
	}
	dest := filepath.Join(pkgDir, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	return os.WriteFile(dest, content, 0644)
}

func savePackageMetadata(pkgDir, binFile string, pluginMetadata metadata.PluginMetadata) error {
	relPath, err := filepath.Rel(pkgDir, binFile)
	if err != nil {
		return err
	}

	relPath = filepath.ToSlash(relPath)
	pluginMetadata.Bin = metadata.PluginBinaryMetadata{
		runtime.GOOS: relPath,
	}

	raw, err := helpers.MarshalJson(pluginMetadata)
	if err != nil {
		return err
	}

	newPluginMetadataFile := filepath.Join(pkgDir, "metadata.json")
	return os.WriteFile(newPluginMetadataFile, []byte(raw), 0664)
}
