package system

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MaxArchiveExtractBytes caps the total uncompressed size of an extraction to
// protect against archive bombs. The agent must never write unbounded output
// to the host filesystem.
const MaxArchiveExtractBytes = 2 << 30 // 2 GiB

// ArchiveFormat enumerates the archive formats supported by the helper.
type ArchiveFormat string

const (
	ArchiveFormatZip     ArchiveFormat = "zip"
	ArchiveFormatTar     ArchiveFormat = "tar"
	ArchiveFormatTarGz   ArchiveFormat = "tar.gz"
	ArchiveFormatUnknown ArchiveFormat = "unknown"
)

// DetectArchiveFormat infers the archive format from a file extension.
func DetectArchiveFormat(path string) ArchiveFormat {
	lower := strings.ToLower(path)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return ArchiveFormatZip
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return ArchiveFormatTarGz
	case strings.HasSuffix(lower, ".tar"):
		return ArchiveFormatTar
	default:
		return ArchiveFormatUnknown
	}
}

// ArchiveSourceFiles returns every regular file under source: the file
// itself when source is a file, otherwise all files in its directory tree.
func ArchiveSourceFiles(source string) ([]string, error) {
	resolved, err := ResolveFilePath(source)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(resolved)
	if err != nil {
		return nil, fmt.Errorf("source does not exist: %w", err)
	}
	if !info.IsDir() {
		return []string{resolved}, nil
	}

	var files []string
	walkErr := filepath.WalkDir(resolved, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // unreadable entries are skipped
		}
		if entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}

	return files, nil
}
