package filesystem

import (
	"os"
	"path/filepath"

	"github.com/nagare-agent/nagare/v2/internal/configuration"
)

type DataDirInitializer struct {
	isInit bool
	config *configuration.Configuration

	Paths *DataPaths
}

func (d *DataDirInitializer) Init() error {
	if d.isInit {
		return nil
	}

	paths := &DataPaths{
		DataDir: d.config.DataDir,
	}

	paths.DatabasesDir = filepath.Join(paths.DataDir, "databases")
	paths.MainDatabaseFile = filepath.Join(paths.DatabasesDir, "main.db")
	paths.ResourcesDir = filepath.Join(paths.DataDir, "resources")
	dirs := []string{
		paths.DataDir,
		paths.DatabasesDir,
		paths.ResourcesDir,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
		if err := os.Chmod(dir, 0o700); err != nil {
			return err
		}
	}

	d.Paths = paths
	d.isInit = true
	return nil
}

// @Injectable
func NewDataDirInitializer(config *configuration.Configuration) *DataDirInitializer {
	return &DataDirInitializer{
		config: config,
		isInit: false,
	}
}
