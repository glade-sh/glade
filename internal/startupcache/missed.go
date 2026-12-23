package startupcache

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
)

// missedRuntimeFile holds the digest of the runtime key that found no entry
// last time.
const missedRuntimeFile = "missed-runtime"

// MissedBefore reports whether the last run that called it for this project
// had the same runtime key, and remembers the key for the next run. It also
// reports true when it cannot remember, so the caller writes the entry now.
func MissedBefore(projectRoot, subdir, runtimeKey string) bool {
	sum := sha256.Sum256([]byte(runtimeKey)) // precheck:allow short form of the cache key kept on disk
	digest := hex.EncodeToString(sum[:])
	cacheRoot, err := openPrivateTestCacheDir(projectRoot, subdir)
	if err != nil {
		return true
	}
	defer cacheRoot.Close()
	if file, err := cacheRoot.Open(missedRuntimeFile); err == nil {
		previous, err := io.ReadAll(io.LimitReader(file, 2*int64(len(digest))))
		_ = file.Close()
		if err == nil && string(previous) == digest {
			return true
		}
	}
	tmp, tmpName, err := createTestCacheTemp(cacheRoot, "missed-runtime-", ".tmp")
	if err != nil {
		return true
	}
	_, writeErr := tmp.WriteString(digest)
	closeErr := tmp.Close()
	if writeErr != nil || closeErr != nil || cacheRoot.Rename(tmpName, missedRuntimeFile) != nil {
		_ = cacheRoot.Remove(tmpName)
		return true
	}
	return false
}
