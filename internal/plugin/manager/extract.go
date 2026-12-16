package manager

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxPluginFileSize  int64 = 250 * 1024 * 1024
	maxPluginTotalSize int64 = 500 * 1024 * 1024
)

func extractFile(target string, file *zip.File) error {
	if file.UncompressedSize64 > uint64(maxPluginFileSize) {
		return fmt.Errorf("file %s exceeds maximum allowed size", file.Name)
	}

	outFile, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	defer func() { _ = outFile.Close() }()

	reader, err := file.Open()
	if err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()

	written, err := io.Copy(outFile, io.LimitReader(reader, maxPluginFileSize+1))
	if err != nil {
		return err
	}
	if written > maxPluginFileSize {
		return fmt.Errorf("file %s exceeded maximum decompression limit", file.Name)
	}

	mode := file.Mode() & 0755
	if mode&0111 == 0 {
		mode = 0644
	} else {
		mode = 0755
	}

	return os.Chmod(target, mode)
}

func unpackPlugin(archivePath, destDir string) error {
	reader, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("open plugin archive: %w", err)
	}
	defer func() { _ = reader.Close() }()

	absDestDir, err := filepath.Abs(destDir)
	if err != nil {
		return fmt.Errorf("resolve destination directory: %w", err)
	}
	absDestDir = filepath.Clean(absDestDir)
	if err := os.MkdirAll(absDestDir, 0775); err != nil {
		return fmt.Errorf("create destination directory: %w", err)
	}

	var total int64
	for _, file := range reader.File {
		if file.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("illegal symlink in archive: %s", file.Name)
		}
		if filepath.IsAbs(file.Name) {
			return fmt.Errorf("illegal absolute path in archive: %s", file.Name)
		}

		normalized := strings.ReplaceAll(file.Name, "\\", "/")
		if strings.Contains(normalized, "../") || normalized == ".." || strings.HasPrefix(normalized, "/") {
			return fmt.Errorf("illegal path in archive: %s", file.Name)
		}

		target := filepath.Clean(filepath.Join(absDestDir, file.Name))
		if target != absDestDir && !strings.HasPrefix(target, absDestDir+string(filepath.Separator)) {
			return fmt.Errorf("illegal path in archive: %s", file.Name)
		}

		dir := filepath.Dir(target)
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0775); err != nil {
				return err
			}
			continue
		}

		total += int64(file.UncompressedSize64)
		if total > maxPluginTotalSize {
			return fmt.Errorf("archive total uncompressed size exceeds limit")
		}

		if err := os.MkdirAll(dir, 0775); err != nil {
			return err
		}
		if err := extractFile(target, file); err != nil {
			return err
		}
	}

	return nil
}
