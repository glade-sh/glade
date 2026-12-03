package pluginhost

import (
	"errors"
	"fmt"
	"io"
)

const (
	// These budgets cover untrusted registry and archive data before integrity
	// and manifest validation can establish that the plugin is legitimate.
	maxPluginRegistryBytes         int64 = 16 << 20
	maxPluginArchiveBytes          int64 = 128 << 20
	maxPluginArchiveEntries              = 4096
	maxPluginArchiveEntryBytes     int64 = 128 << 20
	maxPluginArchiveExpandedBytes  int64 = 256 << 20
	maxPluginArchiveExpansionRatio int64 = 100
	maxPluginArchivePathBytes            = 4096
	maxPluginManifestBytes               = 1 << 20
	maxPluginChecksumLineBytes           = maxPluginArchivePathBytes + 80
	maxPluginChecksumBytes               = maxPluginArchiveEntries * maxPluginChecksumLineBytes
)

func copyWithByteLimit(dst io.Writer, src io.Reader, limit int64, resource string) (int64, error) {
	written, err := io.Copy(dst, io.LimitReader(src, limit))
	if err != nil {
		return written, err
	}
	if written < limit {
		return written, nil
	}
	var extra [1]byte
	if _, err := io.ReadFull(src, extra[:]); err == nil {
		return written, fmt.Errorf("%s exceeds %d bytes", resource, limit)
	} else if !errors.Is(err, io.EOF) {
		return written, err
	}
	return written, nil
}
