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
	"time"
)

// ArchiveCreate packs the given source paths (files or directories) into the
// archive at dest. The format is detected from the dest extension.
func ArchiveCreate(sources []string, dest string) error {
	format := DetectArchiveFormat(dest)
	if format == ArchiveFormatUnknown {
		return fmt.Errorf("unsupported archive format: '%s' (supported: .zip, .tar, .tar.gz, .tgz)", filepath.Ext(dest))
	}

	var entries []archiveEntry
	for _, source := range sources {
		resolved, err := ResolveFilePath(source)
		if err != nil {
			return err
		}
		info, err := os.Stat(resolved)
		if err != nil {
			return fmt.Errorf("source does not exist: %w", err)
		}

		if info.IsDir() {
			// Keep the directory's own name as the archive root, matching
			// how "zip -r" and "tar -cf" behave on the CLI.
			if err := collectDir(resolved, filepath.Base(resolved), &entries); err != nil {
				return err
			}
		} else {
			entries = append(entries, archiveEntry{path: resolved, name: filepath.Base(resolved), size: info.Size()})
		}
	}

	if len(entries) == 0 {
		return fmt.Errorf("no files found in the provided sources")
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}
	if _, err := os.Stat(dest); err == nil {
		return fmt.Errorf("destination already exists: %s", dest)
	}

	out, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("failed to create archive: %w", err)
	}
	defer func() { _ = out.Close() }()

	var writer io.Writer = out
	if format == ArchiveFormatTarGz {
		gz := gzip.NewWriter(out)
		defer func() { _ = gz.Close() }()
		writer = gz
	}

	switch format {
	case ArchiveFormatZip:
		return writeZip(writer, entries)
	default:
		return writeTar(writer, entries)
	}
}

type archiveEntry struct {
	path string
	name string
	size int64
}

// collectDir recursively appends all regular files under current to entries,
// naming them below the prefix that represents the packed root directory.
func collectDir(current string, prefix string, entries *[]archiveEntry) error {
	dirEntries, err := os.ReadDir(current)
	if err != nil {
		return fmt.Errorf("failed to read directory %s: %w", current, err)
	}

	for _, dirEntry := range dirEntries {
		path := filepath.Join(current, dirEntry.Name())
		name := filepath.Join(prefix, dirEntry.Name())
		if dirEntry.IsDir() {
			if err := collectDir(path, name, entries); err != nil {
				return err
			}
			continue
		}
		info, err := dirEntry.Info()
		if err != nil {
			continue
		}
		if info.IsDir() || !dirEntry.Type().IsRegular() {
			continue
		}
		*entries = append(*entries, archiveEntry{path: path, name: name, size: info.Size()})
	}

	return nil
}

// writeZip writes a ZIP archive containing the entries into writer.
func writeZip(writer io.Writer, entries []archiveEntry) error {
	zw := zip.NewWriter(writer)
	defer func() { _ = zw.Close() }()

	seen := map[string]int{}
	for _, entry := range entries {
		name := uniqueName(seen, entry.name)
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		mtime := mtimeOf(entry.path)
		if !mtime.IsZero() {
			header.Modified = mtime
		}

		zf, err := zw.CreateHeader(header)
		if err != nil {
			return fmt.Errorf("failed to create zip entry %s: %w", name, err)
		}
		if err := copyFileInto(zf, entry.path); err != nil {
			return err
		}
	}

	return zw.Close()
}

// writeTar writes a (possibly gzip-compressed) TAR archive of the entries.
func writeTar(writer io.Writer, entries []archiveEntry) error {
	tw := tar.NewWriter(writer)
	defer func() { _ = tw.Close() }()

	seen := map[string]int{}
	for _, entry := range entries {
		name := uniqueName(seen, entry.name)
		header := &tar.Header{Name: name, Size: entry.size, Mode: 0o644}
		mtime := mtimeOf(entry.path)
		if !mtime.IsZero() {
			header.ModTime = mtime
		}
		if err := tw.WriteHeader(header); err != nil {
			return fmt.Errorf("failed to write tar header %s: %w", name, err)
		}
		if err := copyFileInto(tw, entry.path); err != nil {
			return err
		}
	}

	return tw.Close()
}

// copyFileInto streams the file contents into the archive writer.
func copyFileInto(dst io.Writer, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	if _, err := io.Copy(dst, f); err != nil {
		return fmt.Errorf("failed to add %s to archive: %w", path, err)
	}
	return nil
}

// uniqueName deduplicates entry names by appending a numeric suffix.
func uniqueName(seen map[string]int, name string) string {
	seen[name]++
	if seen[name] > 1 {
		ext := filepath.Ext(name)
		return fmt.Sprintf("%s_%d%s", strings.TrimSuffix(name, ext), seen[name], ext)
	}
	return name
}

// mtimeOf resolves the file modification time, ignoring stat errors.
func mtimeOf(path string) (mtime time.Time) {
	info, err := os.Stat(path)
	if err == nil {
		mtime = info.ModTime()
	}
	return mtime
}
