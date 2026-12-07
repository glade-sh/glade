package apextest

import (
	"crypto/sha256"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/glade-sh/glade/internal/filestamp"
)

// fileDigestTrustAge is how long a file must have been unmodified, by both its
// mtime and ctime, before a matching stat stamp stands in for re-hashing it.
// Filesystem timestamps can be coarser than the gap between two writes, so a
// file touched inside this window requires fresh bytes or a still-valid
// clock proof. Older files are trusted only while dev, inode, size, mtime and ctime
// all still match the stamp taken when their content was hashed.
const fileDigestTrustAge = 2 * time.Second

// fileDigestTrustMaxEntries bounds the process-wide stamp table.
const fileDigestTrustMaxEntries = 1 << 18

type trustedFileDigest struct {
	proof  *fileClockProof // nil for a digest admitted by age alone
	stamp  filestamp.Stamp
	digest [sha256.Size]byte
}

var (
	fileDigestTrustMu            sync.Mutex
	fileDigestTrust              = make(map[string]trustedFileDigest)
	visualforceDigestRoots       = make(map[string]bool)
	recentVisualforceShared      = make(map[string]recentVisualforceInput)
	recentVisualforceSharedBytes int64

	// Test seams.
	fileDigestClock       atomic.Pointer[func() time.Time]
	fileDigestReadHook    atomic.Pointer[func(string)]
	requestDigestStatHook atomic.Pointer[func(string) (filestamp.Stamp, bool)]
	// fileDigestAfterOpenHook runs after a validation read opened its file
	// and before it reads a byte.
	fileDigestAfterOpenHook atomic.Pointer[func(string)]
)

func fileDigestNow() time.Time {
	if now := fileDigestClock.Load(); now != nil {
		return (*now)()
	}
	return time.Now()
}

// requestDigestStat is the stat a request's validation boundaries compare
// against. Tests replace it to model a filesystem whose stamp does not move
// across a same-size write.
func requestDigestStat(path string) (filestamp.Stamp, bool) {
	if stat := requestDigestStatHook.Load(); stat != nil {
		return (*stat)(path)
	}
	return filestamp.Stat(path)
}

// SetFileDigestReadHookForTesting observes every physical read a source
// digest validation performs. The returned function restores the previous
// hook. Cross-package tests use it to prove per-request read counts.
func SetFileDigestReadHookForTesting(hook func(path string)) func() {
	var next *func(string)
	if hook != nil {
		next = &hook
	}
	previous := fileDigestReadHook.Swap(next)
	return func() { fileDigestReadHook.Store(previous) }
}

func resetFileDigestTrust() {
	fileDigestTrustMu.Lock()
	clear(fileDigestTrust)
	clear(visualforceDigestRoots)
	clear(recentVisualforceShared)
	recentVisualforceSharedBytes = 0
	fileDigestTrustMu.Unlock()
}

// trustedCurrentFileDigest returns a previously hashed digest only while the
// filesystem still reports the exact trusted file identity.
func trustedCurrentFileDigest(path string) ([sha256.Size]byte, bool) {
	entry, ok := trustedFileDigestForObservation(path, filestamp.Stamp{}, false)
	return entry.digest, ok
}

// trustedFileDigestForObservation can reuse a stamp already taken at this
// validation boundary. If it cannot prove a hit, check the live path as usual.
func trustedFileDigestForObservation(path string, observed filestamp.Stamp, observedOK bool) (trustedFileDigest, bool) {
	fileDigestTrustMu.Lock()
	entry, hit := fileDigestTrust[path]
	fileDigestTrustMu.Unlock()
	if hit {
		if !observedOK || entry.stamp != observed {
			observed, observedOK = requestDigestStat(path)
		}
		if observedOK && entry.stamp == observed && entry.proof.valid() {
			return entry, true
		}
	}
	return trustedFileDigest{}, false
}

// oldTrustedVisualforceDigest combines the old-file check with the existing
// trusted-digest lookup. Recent files still require byte comparison or hash.
func oldTrustedVisualforceDigest(path string) ([sha256.Size]byte, bool) {
	fileDigestTrustMu.Lock()
	entry, hit := fileDigestTrust[path]
	recent, hasRecent := recentVisualforceShared[path]
	fileDigestTrustMu.Unlock()
	if !hit && !hasRecent {
		return [sha256.Size]byte{}, false
	}
	stamp, ok := filestamp.Stat(path)
	if !ok || !stamp.OlderThan(fileDigestNow(), fileDigestTrustAge) {
		return [sha256.Size]byte{}, false
	}
	if hit && stamp == entry.stamp && entry.proof.valid() {
		return entry.digest, true
	}
	// A snapshot taken while the file was recent becomes trustworthy only
	// after comparing every byte and rechecking the same now-old identity.
	if !hasRecent {
		return [sha256.Size]byte{}, false
	}
	return promoteRecentVisualforceInput(path, stamp, recent)
}

// promoteRecentVisualforceInput receives a stamp already shown to be old.
// Both the bytes and the same identity must still match before promotion.
func promoteRecentVisualforceInput(path string, stamp filestamp.Stamp, recent recentVisualforceInput) ([sha256.Size]byte, bool) {
	if !stamp.OlderThan(fileDigestNow(), fileDigestTrustAge) || !recent.matches(path) || !sameVisualforcePathStamp(path, stamp) {
		return [sha256.Size]byte{}, false
	}
	fileDigestTrustMu.Lock()
	if len(fileDigestTrust) >= fileDigestTrustMaxEntries {
		clear(fileDigestTrust)
	}
	fileDigestTrust[path] = trustedFileDigest{stamp: stamp, digest: recent.digest}
	fileDigestTrustMu.Unlock()
	return recent.digest, true
}

// currentFileDigest returns the SHA-256 of the file's current content. A
// matching trusted stamp avoids rereading; all other cases hash the file.
func currentFileDigest(path string) ([sha256.Size]byte, error) {
	digest, err, _, _ := currentFileDigestStamped(path)
	return digest, err
}

// errSourceUnstable reports a file that kept changing, or kept being
// replaced, while it was read.
var errSourceUnstable = errors.New("source changed while it was read")

// fileDigestReadAttempts bounds the rereads of a file that changes under the
// read. An unchanged file is read once.
const fileDigestReadAttempts = 3

// currentFileDigestStamped also reports the stat stamp proven unchanged
// across the read. stamped is false when the platform has no trustworthy
// stamp for the file; such a digest must never be memoized.
func currentFileDigestStamped(path string) ([sha256.Size]byte, error, filestamp.Stamp, bool) {
	entry, trust, err := currentFileDigestWithClockProof(path, filestamp.Stamp{}, false, nil)
	return entry.digest, err, entry.stamp, trust != digestUnstamped
}

// A stable stamp brackets one read. Only admission by age or clock proof
// also allows later validation boundaries to reuse it.
type digestReadTrust uint8

const (
	digestUnstamped digestReadTrust = iota
	digestStamped
	digestAdmitted
)

// currentFileDigestWithClockProof can also promote a recently saved file
// whose exact pre-read stamp was shown to be quiet by a device clock probe.
func currentFileDigestWithClockProof(path string, observed filestamp.Stamp, observedOK bool, proof *fileClockProof) (trustedFileDigest, digestReadTrust, error) {
	if entry, ok := trustedFileDigestForObservation(path, observed, observedOK); ok {
		return entry, digestAdmitted, nil
	}
	return readCurrentFileDigest(path, observed, proof)
}

// readCurrentFileDigest hashes the file path names now. The digest is
// returned only when path, stated after the read, still names the file that
// was opened, under the stamp that file had before its first byte was read.
// That one comparison covers both a write during the read and an editor that
// saves by writing a temporary file and renaming it over path: the old bytes
// stay readable through a descriptor opened before the rename, and they are
// no longer the content of path. A read that fails the check is repeated.
func readCurrentFileDigest(path string, expected filestamp.Stamp, proof *fileClockProof) (trustedFileDigest, digestReadTrust, error) {
	var digest [sha256.Size]byte
	for attempt := 0; attempt < fileDigestReadAttempts; attempt++ {
		file, err := os.Open(path) // #nosec G304 -- indexed source or its fixed metadata companion.
		if err != nil {
			return trustedFileDigest{}, digestUnstamped, err
		}
		if hook := fileDigestReadHook.Load(); hook != nil {
			(*hook)(path)
		}
		if hook := fileDigestAfterOpenHook.Load(); hook != nil {
			(*hook)(path)
		}
		hashedAt := fileDigestNow()
		beforeInfo, before, beforeOK := filestamp.FstatWithInfo(file)
		hash := sha256.New()
		_, copyErr := filestamp.CopyPooled(hash, file)
		_ = file.Close()
		if copyErr != nil {
			return trustedFileDigest{}, digestUnstamped, copyErr
		}
		if beforeInfo == nil {
			return trustedFileDigest{}, digestUnstamped, errSourceUnstable
		}
		hash.Sum(digest[:0])
		liveInfo, live, liveOK := filestamp.StatWithInfo(path)
		if liveInfo == nil || !os.SameFile(beforeInfo, liveInfo) || !sameFileObservation(beforeInfo, liveInfo) {
			continue
		}
		if !beforeOK || !liveOK {
			// No trustworthy stamp here. The identity, size and mtime held.
			return trustedFileDigest{digest: digest}, digestUnstamped, nil
		}
		if before != live {
			continue
		}
		entry := trustedFileDigest{stamp: live, digest: digest}
		old := live.OlderThan(hashedAt, fileDigestTrustAge)
		if !old && live == expected {
			entry.proof = proof
		}
		if old || entry.proof != nil {
			fileDigestTrustMu.Lock()
			if len(fileDigestTrust) >= fileDigestTrustMaxEntries {
				clear(fileDigestTrust)
			}
			fileDigestTrust[path] = entry
			fileDigestTrustMu.Unlock()
			return entry, digestAdmitted, nil
		}
		return entry, digestStamped, nil
	}
	return trustedFileDigest{}, digestUnstamped, errSourceUnstable
}

func sameFileObservation(a, b os.FileInfo) bool {
	return a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}
