package settings

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
)

// readJSONMap reads a JSON object file into raw values. A missing file
// counts as an empty object; malformed JSON is an error.
func readJSONMap(path string) (map[string]json.RawMessage, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return map[string]json.RawMessage{}, nil
		}
		return nil, err
	}
	values := map[string]json.RawMessage{}
	if len(data) == 0 {
		return values, nil
	}
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, err
	}
	if values == nil {
		values = map[string]json.RawMessage{}
	}
	return values, nil
}

// writeJSONAtomic writes values as JSON via a temp file in the same
// directory: set permissions, write, sync, then rename over the target.
func writeJSONAtomic(log *slog.Logger, path string, values map[string]json.RawMessage, perm os.FileMode) error {
	if values == nil {
		values = map[string]json.RawMessage{}
	}
	data, err := json.Marshal(values)
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	renamed := false
	defer func() {
		if err := tmp.Close(); err != nil && log != nil {
			log.Debug("close plugin settings temp file failed", "path", tmpName, "err", err)
		}
		if !renamed {
			if err := os.Remove(tmpName); err != nil && !errors.Is(err, fs.ErrNotExist) && log != nil {
				log.Warn("remove plugin settings temp file failed", "path", tmpName, "err", err)
			}
		}
	}()

	if err := tmp.Chmod(perm); err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	renamed = true

	// Best-effort directory sync so the rename itself is durable.
	if dirFile, err := os.Open(dir); err != nil {
		if log != nil {
			log.Debug("open plugin settings directory for sync failed", "path", dir, "err", err)
		}
	} else {
		if err := dirFile.Sync(); err != nil && log != nil {
			log.Debug("sync plugin settings directory failed", "path", dir, "err", err)
		}
		if err := dirFile.Close(); err != nil && log != nil {
			log.Debug("close plugin settings directory failed", "path", dir, "err", err)
		}
	}
	return nil
}
