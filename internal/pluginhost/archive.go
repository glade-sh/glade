package pluginhost

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type extractedArchive struct {
	dir   string
	files map[string]extractedFile
}

type extractedFile struct {
	path string
	mode os.FileMode
}

type archiveLimits struct {
	compressedBytes int64
	entries         int
	entryBytes      int64
	expandedBytes   int64
	expansionRatio  int64
}

func extractArchive(archivePath, parent string) (extractedArchive, error) {
	return extractArchiveWithLimits(archivePath, parent, archiveLimits{
		compressedBytes: maxPluginArchiveBytes,
		entries:         maxPluginArchiveEntries,
		entryBytes:      maxPluginArchiveEntryBytes,
		expandedBytes:   maxPluginArchiveExpandedBytes,
		expansionRatio:  maxPluginArchiveExpansionRatio,
	})
}

func extractArchiveWithLimits(archivePath, parent string, limits archiveLimits) (extractedArchive, error) {
	file, err := os.Open(archivePath)
	if err != nil {
		return extractedArchive{}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return extractedArchive{}, err
	}
	if info.Size() > limits.compressedBytes {
		return extractedArchive{}, fmt.Errorf("plugin archive exceeds %d compressed bytes", limits.compressedBytes)
	}
	gz, err := gzip.NewReader(&archiveLimitReader{
		reader:     file,
		remaining:  limits.compressedBytes,
		limitError: fmt.Errorf("plugin archive exceeds %d compressed bytes", limits.compressedBytes),
	})
	if err != nil {
		return extractedArchive{}, err
	}
	defer gz.Close()
	tmp, err := os.MkdirTemp(parent, ".extract-*")
	if err != nil {
		return extractedArchive{}, err
	}
	root, err := os.OpenRoot(tmp)
	if err != nil {
		os.RemoveAll(tmp)
		return extractedArchive{}, err
	}
	defer root.Close()
	out := extractedArchive{dir: tmp, files: map[string]extractedFile{}}
	cleanup := true
	defer func() {
		if cleanup {
			os.RemoveAll(tmp)
		}
	}()
	expandedLimit := limits.expandedBytes
	ratioLimited := info.Size() <= expandedLimit/limits.expansionRatio
	if ratioLimited {
		expandedLimit = info.Size() * limits.expansionRatio
	}
	expandedLimitError := fmt.Errorf("plugin archive exceeds %d expanded bytes", limits.expandedBytes)
	if ratioLimited {
		expandedLimitError = fmt.Errorf("plugin archive exceeds %d:1 expansion ratio", limits.expansionRatio)
	}
	tr := tar.NewReader(&archiveLimitReader{
		reader:     gz,
		remaining:  expandedLimit,
		limitError: expandedLimitError,
	})
	entryCount := 0
	expandedBytes := int64(0)
	archiveNodes := map[string]struct{}{}
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return extractedArchive{}, err
		}
		entryCount++
		if entryCount > limits.entries {
			return extractedArchive{}, fmt.Errorf("plugin archive exceeds %d entries", limits.entries)
		}
		name, err := safeArchivePath(header.Name)
		if err != nil {
			return extractedArchive{}, err
		}
		if err := accountArchiveNodes(archiveNodes, name, limits.entries); err != nil {
			return extractedArchive{}, err
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if header.Size != 0 {
				return extractedArchive{}, fmt.Errorf("archive directory %q contains data", header.Name)
			}
			if err := root.MkdirAll(name, os.FileMode(header.Mode&0o777)); err != nil {
				return extractedArchive{}, err
			}
		case tar.TypeReg, tar.TypeRegA:
			if header.Size < 0 || header.Size > limits.entryBytes {
				return extractedArchive{}, fmt.Errorf("archive entry %q exceeds %d bytes", header.Name, limits.entryBytes)
			}
			if header.Size > expandedLimit-expandedBytes {
				if ratioLimited {
					return extractedArchive{}, fmt.Errorf("plugin archive exceeds %d:1 expansion ratio", limits.expansionRatio)
				}
				return extractedArchive{}, fmt.Errorf("plugin archive exceeds %d expanded bytes", limits.expandedBytes)
			}
			expandedBytes += header.Size
			if parent := path.Dir(name); parent != "." {
				if err := root.MkdirAll(parent, 0o755); err != nil {
					return extractedArchive{}, err
				}
			}
			mode := os.FileMode(header.Mode & 0o777)
			if mode == 0 {
				mode = 0o644
			}
			if err := writeArchiveFile(root, name, tr, header.Size, mode); err != nil {
				return extractedArchive{}, err
			}
			out.files[name] = extractedFile{path: filepath.Join(tmp, filepath.FromSlash(name)), mode: mode}
		default:
			return extractedArchive{}, fmt.Errorf("unsupported archive entry %q", header.Name)
		}
	}
	// Check the resolved name while still in the private extraction directory.
	// The filesystem may treat archive names that differ in case as aliases.
	if info, err := root.Stat("plugin.json"); err == nil {
		if !info.Mode().IsRegular() || info.Size() > maxPluginManifestBytes {
			return extractedArchive{}, fmt.Errorf("plugin.json must be a regular file of at most %d bytes", maxPluginManifestBytes)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return extractedArchive{}, err
	}
	cleanup = false
	return out, nil
}

type archiveLimitReader struct {
	reader     io.Reader
	remaining  int64
	limitError error
}

func (r *archiveLimitReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if r.remaining == 0 {
		var extra [1]byte
		if n, err := io.ReadFull(r.reader, extra[:]); n > 0 {
			return 0, r.limitError
		} else if err != nil {
			return 0, err
		}
	}
	if int64(len(p)) > r.remaining {
		p = p[:r.remaining]
	}
	n, err := r.reader.Read(p)
	r.remaining -= int64(n)
	return n, err
}

func accountArchiveNodes(nodes map[string]struct{}, name string, limit int) error {
	for {
		// Each known node already has all its parents in the map.
		if _, ok := nodes[name]; ok {
			return nil
		}
		if len(nodes) >= limit {
			return fmt.Errorf("plugin archive exceeds %d entries", limit)
		}
		nodes[name] = struct{}{}
		slash := strings.LastIndexByte(name, '/')
		if slash < 0 {
			return nil
		}
		name = name[:slash]
	}
}

func writeArchiveFile(root *os.Root, name string, r io.Reader, size int64, mode os.FileMode) error {
	out, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.CopyN(out, r, size); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return root.Chmod(name, mode)
}

func safeArchivePath(name string) (string, error) {
	if len(name) > maxPluginArchivePathBytes {
		return "", fmt.Errorf("archive path exceeds %d bytes", maxPluginArchivePathBytes)
	}
	if name == "" || filepath.IsAbs(name) || strings.HasPrefix(name, "/") || strings.Contains(name, `\`) {
		return "", fmt.Errorf("unsafe archive path %q", name)
	}
	clean := filepath.ToSlash(filepath.Clean(name))
	if clean == "." || clean == "" || strings.HasPrefix(clean, "../") || clean == ".." || strings.Contains(clean, "/../") {
		return "", fmt.Errorf("unsafe archive path %q", name)
	}
	return clean, nil
}

func readChecksums(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(&archiveLimitReader{
		reader:     file,
		remaining:  maxPluginChecksumBytes,
		limitError: fmt.Errorf("checksums.txt exceeds %d bytes", maxPluginChecksumBytes),
	})
	scanner.Buffer(make([]byte, 1024), maxPluginChecksumLineBytes)
	checksums := map[string]string{}
	rows := 0
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		rows++
		if rows > maxPluginArchiveEntries {
			return nil, fmt.Errorf("checksums.txt exceeds %d checksum rows", maxPluginArchiveEntries)
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("invalid checksums.txt line %d", lineNo)
		}
		if len(fields[0]) != sha256.Size*2 {
			return nil, fmt.Errorf("invalid sha256 on checksums.txt line %d", lineNo)
		}
		if _, err := hex.DecodeString(fields[0]); err != nil {
			return nil, fmt.Errorf("invalid sha256 on checksums.txt line %d", lineNo)
		}
		name, err := safeArchivePath(fields[1])
		if err != nil {
			return nil, err
		}
		checksums[name] = strings.ToLower(fields[0])
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read checksums.txt: %w", err)
	}
	if len(checksums) == 0 {
		return nil, errors.New("checksums.txt is empty")
	}
	return checksums, nil
}

func verifyArchiveChecksums(dir string, files map[string]extractedFile, checksums map[string]string) error {
	for name, want := range checksums {
		path := filepath.Join(dir, filepath.FromSlash(name))
		sum, err := fileSHA256(path)
		if err != nil {
			return err
		}
		if sum != want {
			return fmt.Errorf("checksum mismatch for %s", name)
		}
	}
	for name := range files {
		if name == "checksums.txt" {
			continue
		}
		if _, ok := checksums[name]; !ok {
			return fmt.Errorf("archive file %s is missing from checksums.txt", name)
		}
	}
	return nil
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
