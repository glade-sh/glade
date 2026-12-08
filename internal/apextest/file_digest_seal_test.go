package apextest

import (
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/filestamp"
)

// recentSealFixture writes one file, keeps it recent for every validation,
// and reports its physical reads.
func recentSealFixture(t *testing.T, content string) (path string, captured [sha256.Size]byte, stamp filestamp.Stamp, reads *int) {
	t.Helper()
	skipWithoutStamps(t)
	resetFileDigestTrust()
	coarseFileClock(t)
	oldNow, oldHook, oldStat := fileDigestClock.Load(), fileDigestReadHook.Load(), requestDigestStatHook.Load()
	t.Cleanup(func() {
		fileDigestClock.Store(oldNow)
		fileDigestReadHook.Store(oldHook)
		requestDigestStatHook.Store(oldStat)
		resetFileDigestTrust()
	})
	path = filepath.Join(t.TempDir(), "A.cls")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	stamp, ok := filestamp.Stat(path)
	if !ok {
		t.Fatal("missing stamp")
	}
	setFileDigestClockForTesting(func() time.Time { return time.Unix(0, max(stamp.Mtime, stamp.Ctime)) })
	return path, sha256.Sum256([]byte(content)), stamp, countReads(t, path)
}

// holdStamp models a coarse filesystem that reports stamp on both sides of a
// same-size write.
func holdStamp(path string, stamp filestamp.Stamp) {
	stat := func(p string) (filestamp.Stamp, bool) {
		if p == path {
			return stamp, true
		}
		return filestamp.Stat(p)
	}
	requestDigestStatHook.Store(&stat)
}

func TestSealingRequestReadsRecentFileOnce(t *testing.T) {
	path, captured, _, reads := recentSealFixture(t, "first")
	var request requestFileDigests
	request.beginSealing()
	for range 10 {
		if got, err := request.current(path, captured); err != nil || got != captured {
			t.Fatalf("boundary digest = %x, %v", got, err)
		}
	}
	if *reads != 0 {
		t.Fatalf("boundaries read a recent file %d times before the seal", *reads)
	}
	if err := request.seal(); err != nil {
		t.Fatal(err)
	}
	if *reads != 1 {
		t.Fatalf("seal read the file %d times, want 1", *reads)
	}
	// A publication the request finishes later reuses the sealed digest.
	if got, err := request.current(path, captured); err != nil || got != captured || *reads != 1 {
		t.Fatalf("after seal: digest %x, %v, reads %d", got, err, *reads)
	}
	if err := request.seal(); err != nil || *reads != 1 {
		t.Fatalf("second seal: %v, reads %d", err, *reads)
	}
}

func TestSealReadsPendingInputAfterSharedDigestAdmission(t *testing.T) {
	path, captured, stamp, reads := recentSealFixture(t, "first")
	var request requestFileDigests
	request.beginSealing()
	if got, err := request.current(path, captured); err != nil || got != captured || *reads != 0 {
		t.Fatalf("pending boundary = %x, %v after %d reads", got, err, *reads)
	}

	// While this request is pending, another reader sees an old enough
	// stamp to admit its digest to the process-wide table.
	now := time.Unix(0, max(stamp.Ctime, stamp.Mtime)).Add(fileDigestTrustAge)
	setFileDigestClockForTesting(func() time.Time { return now })
	if got, err := currentFileDigest(path); err != nil || got != captured || *reads != 1 {
		t.Fatalf("shared digest = %x, %v after %d reads", got, err, *reads)
	}
	if err := request.seal(); err != nil || *reads != 2 {
		t.Fatalf("seal = %v after %d reads, want one shared read and one seal read", err, *reads)
	}
}

func TestSealingRequestRejectsSameStampEditAfterAnyBoundary(t *testing.T) {
	for _, boundariesBefore := range []int{0, 1, 5} {
		path, captured, stamp, reads := recentSealFixture(t, "first")
		holdStamp(path, stamp)
		var request requestFileDigests
		request.beginSealing()
		for range boundariesBefore {
			if _, err := request.current(path, captured); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
			t.Fatal(err)
		}
		// The stamp cannot show the write, so no boundary can either.
		if got, err := request.current(path, captured); err != nil || got != captured {
			t.Fatalf("boundary after the write = %x, %v", got, err)
		}
		err := request.seal()
		var mismatch *SourceSnapshotMismatchError
		if !errors.As(err, &mismatch) || mismatch.File != path {
			t.Fatalf("%d boundaries before the write: seal = %v", boundariesBefore, err)
		}
		if *reads != 1 {
			t.Fatalf("%d boundaries before the write: %d reads, want 1", boundariesBefore, *reads)
		}
	}
}

func TestSealingRequestReadsAtTheBoundaryThatSeesANewStamp(t *testing.T) {
	path, captured, _, reads := recentSealFixture(t, "first")
	var request requestFileDigests
	request.beginSealing()
	if _, err := request.current(path, captured); err != nil {
		t.Fatal(err)
	}
	ctimeTick(t, path)
	if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := request.current(path, captured)
	if err != nil || got != sha256.Sum256([]byte("other")) || *reads != 1 {
		t.Fatalf("boundary after a stamp-moving write = %x, %v, reads %d", got, err, *reads)
	}
}

func TestSealingRequestStillSealsAfterIdenticalRewrite(t *testing.T) {
	path, captured, _, reads := recentSealFixture(t, "first")
	var request requestFileDigests
	request.beginSealing()
	if _, err := request.current(path, captured); err != nil {
		t.Fatal(err)
	}
	ctimeTick(t, path)
	if err := os.WriteFile(path, []byte("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := request.current(path, captured); err != nil || got != captured {
		t.Fatalf("boundary after an identical rewrite = %x, %v", got, err)
	}
	stamp, _ := filestamp.Stat(path)
	holdStamp(path, stamp)
	if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := request.seal(); err == nil {
		t.Fatalf("seal accepted a same-stamp edit after an identical rewrite (%d reads)", *reads)
	}
}

func TestSealedDigestDoesNotDecideALaterPhase(t *testing.T) {
	path, captured, stamp, reads := recentSealFixture(t, "first")
	holdStamp(path, stamp)
	var request requestFileDigests
	request.beginSealing()
	if _, err := request.current(path, captured); err != nil {
		t.Fatal(err)
	}
	if err := request.seal(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	request.beginSealing()
	if _, err := request.current(path, captured); err != nil {
		t.Fatal(err)
	}
	if err := request.seal(); err == nil || *reads != 2 {
		t.Fatalf("second phase seal = %v after %d reads, want a mismatch on its own read", err, *reads)
	}
}

func TestSealingRequestProvesOldFileAtFirstBoundary(t *testing.T) {
	skipWithoutStamps(t)
	trustedClock(t)
	path := filepath.Join(t.TempDir(), "A.cls")
	if err := os.WriteFile(path, []byte("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	reads := countReads(t, path)
	captured := sha256.Sum256([]byte("first"))
	var request requestFileDigests
	request.beginSealing()
	for range 3 {
		if got, err := request.current(path, captured); err != nil || got != captured {
			t.Fatalf("boundary digest = %x, %v", got, err)
		}
	}
	if err := request.seal(); err != nil || *reads != 1 {
		t.Fatalf("seal = %v, reads %d, want the first boundary's single read", err, *reads)
	}
}

func TestSealRechecksDigestsAfterClockProofDrops(t *testing.T) {
	for _, cause := range []string{"rollback", "expiry"} {
		t.Run(cause, func(t *testing.T) {
			path, captured, stamp, reads := recentSealFixture(t, "first")
			now := fileClockTime{wall: stamp.Ctime + 1}
			tick := now.wall
			clock := &fileClock{
				now:   func() fileClockTime { return now },
				probe: func(uint64) (int64, bool) { return tick, true },
			}
			previous := fileClockProbeHook.Swap(clock)
			t.Cleanup(func() { fileClockProbeHook.Store(previous) })
			holdStamp(path, stamp)

			var first, shared requestFileDigests
			for _, request := range []*requestFileDigests{&first, &shared} {
				request.beginSealing()
				if got, err := request.current(path, captured); err != nil || got != captured || *reads != 1 {
					t.Fatalf("proof boundary = %x, %v after %d reads, want one shared read", got, err, *reads)
				}
			}
			// Drop the original proof and observe a new one that cannot prove
			// this stamp. After a rollback the wall clock may recover before
			// the digest is looked up, so checking its age alone is insufficient.
			tick = stamp.Ctime
			if cause == "rollback" {
				now = fileClockTime{wall: tick, monotonic: time.Millisecond}
			} else {
				now.monotonic = fileClockProbeTTL + 1
			}
			if bound := clock.observe(stamp.Dev, stamp.Ctime); !bound.ok || bound.ctime != tick {
				t.Fatalf("probe was not dropped: %+v", bound)
			}
			now.wall = stamp.Ctime + 2
			if _, ok := trustedCurrentFileDigest(path); ok {
				t.Error("the shared trust table still accepts the dropped proof")
			}

			sameStampEdit(t, path, "other")
			var next requestFileDigests
			next.beginSealing()
			for _, request := range []*requestFileDigests{&first, &next} {
				if got, err := request.current(path, captured); err != nil || got != captured || *reads != 1 {
					t.Fatalf("boundary after proof dropped = %x, %v after %d reads, want deferral", got, err, *reads)
				}
			}
			// shared goes straight to the seal so an invalidated proof is
			// rechecked even without another boundary for the file.
			for i, request := range []*requestFileDigests{&shared, &first, &next} {
				var mismatch *SourceSnapshotMismatchError
				if err := request.seal(); !errors.As(err, &mismatch) || mismatch.File != path {
					t.Errorf("seal %d = %v, want a source mismatch for %s", i, err, path)
				}
			}
			if *reads != 4 {
				t.Errorf("read %d times, want one initial read and one at each seal", *reads)
			}
		})
	}
}

// A probe can be the only evidence for bytes that later look old. Neither a
// shared hit nor a trip through the disk cache may turn that into age proof.
func TestClockProvenDigestKeepsItsOriginalProof(t *testing.T) {
	path, captured, stamp, reads := recentSealFixture(t, "first")
	holdStamp(path, stamp)
	now := fileClockTime{wall: stamp.Ctime + 1}
	clock := &fileClock{
		now:   func() fileClockTime { return now },
		probe: func(uint64) (int64, bool) { return now.wall, true },
	}
	previous := fileClockProbeHook.Swap(clock)
	t.Cleanup(func() { fileClockProbeHook.Store(previous) })
	var first, shared requestFileDigests
	first.beginSealing()
	if got, err := first.current(path, captured); err != nil || got != captured {
		t.Fatalf("first boundary = %x, %v", got, err)
	}
	root := privateVisualforceDigestTestRoot(t)
	if err := saveVisualforceDigestCache(root, []string{path}); err != nil {
		t.Fatal(err)
	}

	// The next request sees an old stamp, but its digest still came from
	// the earlier clock-proven read. Only an actual old read is age proof.
	setFileDigestClockForTesting(func() time.Time {
		return time.Unix(0, max(stamp.Ctime, stamp.Mtime)).Add(fileDigestTrustAge)
	})
	shared.beginSealing()
	if got, err := shared.current(path, captured); err != nil || got != captured || *reads != 1 {
		t.Fatalf("shared boundary = %x, %v after %d reads", got, err, *reads)
	}
	now.wall--
	if _, ok := trustedCurrentFileDigest(path); ok {
		t.Error("shared lookup accepted its proof across a rollback")
	}
	now.wall++
	if _, ok := oldTrustedVisualforceDigest(path); ok {
		t.Error("Visualforce accepted a dropped proof after wall time recovered")
	}
	sameStampEdit(t, path, "other")
	var mismatch *SourceSnapshotMismatchError
	if err := shared.seal(); !errors.As(err, &mismatch) || mismatch.File != path {
		t.Errorf("seal after a shared hit = %v, want source mismatch", err)
	}

	resetFileDigestTrust()
	if err := loadVisualforceDigestCache(root, []string{path}); err != nil {
		t.Fatal(err)
	}
	if _, ok := trustedCurrentFileDigest(path); ok {
		t.Error("reloading the disk cache restored a process-local clock proof")
	}
}

// A request that never seals has no later read to rely on.
func TestUnsealedRequestReadsRecentFileAtEveryBoundary(t *testing.T) {
	path, captured, stamp, reads := recentSealFixture(t, "first")
	holdStamp(path, stamp)
	var request requestFileDigests
	if got, err := request.current(path, captured); err != nil || got != captured {
		t.Fatalf("first boundary = %x, %v", got, err)
	}
	if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := request.current(path, captured); err != nil || got != sha256.Sum256([]byte("other")) || *reads != 2 {
		t.Fatalf("second boundary = %x, %v, reads %d", got, err, *reads)
	}
}

// coarseFileClock models a filesystem whose clock has not ticked since the
// files under test were written: no probe can show a file to be quiet.
func coarseFileClock(t *testing.T) {
	t.Helper()
	setFileClockProbe(t, func(uint64) (int64, bool) { return 0, false })
}

// tickedFileClock models a filesystem clock that has moved past every file.
func tickedFileClock(t *testing.T) {
	t.Helper()
	const tick = 1<<63 - 1
	clock := &fileClock{
		now:   func() fileClockTime { return fileClockTime{wall: tick} },
		probe: func(uint64) (int64, bool) { return tick, true },
	}
	previous := fileClockProbeHook.Swap(clock)
	t.Cleanup(func() { fileClockProbeHook.Store(previous) })
}

func setFileClockProbe(t *testing.T, probe func(uint64) (int64, bool)) {
	t.Helper()
	previous := fileClockProbeHook.Swap(&fileClock{probe: probe})
	t.Cleanup(func() { fileClockProbeHook.Store(previous) })
}
