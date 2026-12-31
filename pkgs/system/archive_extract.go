package system

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ArchiveExtract unpacks the archive at path into dest, creating dest when
// missing. Entry paths are validated against zip-slip attacks and the total
// uncompressed size is capped. It returns the destination directory contents
// were unpacked into.
func ArchiveExtract(path string, dest string) (string, error) {
	format := DetectArchiveFormat(path)
	if format == ArchiveFormatUnknown {
		return "", fmt.Errorf("unsupported archive format: '%s'", filepath.Ext(path))
	}

	if dest == "" {
		dest = filepath.Dir(path)
	}
	dest = filepath.Clean(dest)

	if err := os.MkdirAll(dest, 0o755); err != nil {
		return "", fmt.Errorf("failed to create destination directory: %w", err)
	}

	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("failed to open archive: %w", err)
	}
	defer func() { _ = f.Close() }()

	var total int64
	switch format {
	case ArchiveFormatZip:
		sizeRaw, err := fStat(f)
		if err != nil {
			return "", fmt.Errorf("failed to stat archive: %w", err)
		}
		zr, err := zip.NewReader(f, sizeRaw)
		if err != nil {
			return "", fmt.Errorf("failed to read zip archive: %w", err)
		}
		for _, entry := range zr.File {
			if strings.HasSuffix(entry.Name, "/") {
				continue // directory entry, created lazily by file entries
			}
			rc, err := entry.Open()
			if err != nil {
				return "", fmt.Errorf("failed to open zip entry %s: %w", entry.Name, err)
			}
			err = extractEntry(rc, entry.Name, dest, &total)
			_ = rc.Close()
			if err != nil {
				return "", err
			}
		}
	default:
		var tr *tar.Reader
		if format == ArchiveFormatTarGz {
			gz, err := gzip.NewReader(f)
			if err != nil {
				return "", fmt.Errorf("failed to read gzip archive: %w", err)
			}
			defer func() { _ = gz.Close() }()
			tr = tar.NewReader(gz)
		} else {
			tr = tar.NewReader(f)
		}

		for {
			header, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return "", fmt.Errorf("failed to read tar entry: %w", err)
			}
			if header.Typeflag == tar.TypeDir {
				dir, err := safeJoin(dest, header.Name)
				if err != nil {
					return "", err
				}
				if err := os.MkdirAll(dir, os.FileMode(header.Mode)); err != nil {
					return "", fmt.Errorf("failed to create directory %s: %w", header.Name, err)
				}
				continue
			}
			if header.Typeflag != tar.TypeReg {
				continue
			}
			if err := extractEntry(tr, header.Name, dest, &total); err != nil {
				return "", err
			}
		}
	}

	return dest, nil
}

func fStat(f *os.File) (int64, error) {
	info, err := f.Stat()
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// safeJoin validates that a relative entry name stays inside dest.
func safeJoin(dest string, name string) (string, error) {
	if strings.ContainsRune(name, 0) {
		return "", fmt.Errorf("invalid entry name: %s", name)
	}
	cleaned := filepath.Clean(name)
	if filepath.IsAbs(cleaned) || strings.HasPrefix(cleaned, "..") {
		return "", fmt.Errorf("entry '%s' escapes the destination directory (zip-slip blocked)", name)
	}
	return filepath.Join(dest, cleaned), nil
}

// extractEntry streams one entry into dest under the given name.
func extractEntry(reader io.Reader, name string, dest string, total *int64) error {
	target, err := safeJoin(dest, name)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("failed to create parent directory for %s: %w", name, err)
	}

	out, err := os.Create(target)
	if err != nil {
		return fmt.Errorf("failed to create file for entry %s: %w", name, err)
	}
	defer func() { _ = out.Close() }()

	buf := make([]byte, 32*1024)
	for {
		n, readErr := reader.Read(buf)
		if n > 0 {
			*total += int64(n)
			if *total > MaxArchiveExtractBytes {
				return fmt.Errorf("archive exceeds the %d byte extraction limit (possible archive bomb)", MaxArchiveExtractBytes)
			}
			if _, writeErr := out.Write(buf[:n]); writeErr != nil {
				return fmt.Errorf("failed to write entry %s: %w", name, writeErr)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return fmt.Errorf("failed to read entry %s: %w", name, readErr)
		}
	}

	return nil
}
