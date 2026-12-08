package apextest

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/filestamp"
	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// A coarse filesystem can report the same full stamp across a same-size edit.
// A request that does not seal has no later read, so it reads at each call.
func TestRequestFileDigestsRehashesRacyStamp(t *testing.T) {
	path, _, stamp, _ := recentSealFixture(t, "first")
	var request requestFileDigests
	first, err := request.digest(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	holdStamp(path, stamp)
	second, err := request.digest(path)
	if err != nil {
		t.Fatal(err)
	}
	if second != sha256.Sum256([]byte("other")) || first == second {
		t.Fatalf("digest after same-stamp edit = %x, first = %x", second, first)
	}
}

func TestRequestFileDigestsReusesOldStamp(t *testing.T) {
	skipWithoutStamps(t)
	trustedClock(t)
	path := filepath.Join(t.TempDir(), "A.cls")
	if err := os.WriteFile(path, []byte("source"), 0o600); err != nil {
		t.Fatal(err)
	}
	reads := countReads(t, path)
	var request requestFileDigests
	for range 2 {
		if _, err := request.digest(path); err != nil {
			t.Fatal(err)
		}
	}
	if *reads != 1 {
		t.Fatalf("old file read %d times, want 1", *reads)
	}
}

// atomicSave replaces path the way an editor does: write a temporary file
// beside it and rename it over path.
func atomicSave(t *testing.T, path, content string) {
	t.Helper()
	temp := path + ".tmp-save"
	if err := os.WriteFile(temp, []byte(content), 0o644); err != nil {
		t.Error(err)
		return
	}
	if err := os.Rename(temp, path); err != nil {
		t.Error(err)
	}
}

// saveAfterOpen runs save once, after the next validation read of path has
// opened the file and before it reads a byte.
func saveAfterOpen(t *testing.T, path string, save func()) (saved func() bool) {
	t.Helper()
	var once sync.Once
	var done atomic.Bool
	hook := func(opened string) {
		if opened != path {
			return
		}
		once.Do(func() {
			save()
			done.Store(true)
		})
	}
	previous := fileDigestAfterOpenHook.Swap(&hook)
	t.Cleanup(func() { fileDigestAfterOpenHook.Store(previous) })
	return done.Load
}

// Finding: an atomic save between the seal opening a source and reading it
// left the old bytes readable through the open descriptor, and the seal
// accepted them although the path already named the new file.
func TestSealRejectsAtomicSaveBetweenOpenAndRead(t *testing.T) {
	path, captured, _, reads := recentSealFixture(t, "first")
	var request requestFileDigests
	request.beginSealing()
	if _, err := request.current(path, captured); err != nil {
		t.Fatal(err)
	}
	saved := saveAfterOpen(t, path, func() { atomicSave(t, path, "other") })
	err := request.seal()
	if !saved() {
		t.Fatal("the seal never opened the pending file")
	}
	var mismatch *SourceSnapshotMismatchError
	if !errors.As(err, &mismatch) || mismatch.File != path {
		t.Fatalf("seal accepted the bytes of a file the path no longer names: %v", err)
	}
	if *reads != 2 {
		t.Fatalf("seal read the file %d times, want the replaced read and one reread", *reads)
	}
	if !request.rejected() {
		t.Fatal("request is not rejected")
	}
}

// The same save with the captured bytes is not a change: the seal reads the
// new file and accepts it.
func TestSealAcceptsAtomicSaveOfIdenticalBytes(t *testing.T) {
	path, captured, _, reads := recentSealFixture(t, "first")
	var request requestFileDigests
	request.beginSealing()
	if _, err := request.current(path, captured); err != nil {
		t.Fatal(err)
	}
	saveAfterOpen(t, path, func() { atomicSave(t, path, "first") })
	if err := request.seal(); err != nil || *reads != 2 {
		t.Fatalf("seal = %v after %d reads, want acceptance on the reread", err, *reads)
	}
}

// A file that is replaced under every read cannot be proven and is rejected.
func TestSealRejectsSourceThatNeverSettles(t *testing.T) {
	path, captured, _, reads := recentSealFixture(t, "first")
	var request requestFileDigests
	request.beginSealing()
	if _, err := request.current(path, captured); err != nil {
		t.Fatal(err)
	}
	hook := func(opened string) {
		if opened == path {
			atomicSave(t, path, "first")
		}
	}
	previous := fileDigestAfterOpenHook.Swap(&hook)
	t.Cleanup(func() { fileDigestAfterOpenHook.Store(previous) })
	err := request.seal()
	var mismatch *SourceSnapshotMismatchError
	if !errors.As(err, &mismatch) || !errors.Is(err, errSourceUnstable) || *reads != fileDigestReadAttempts {
		t.Fatalf("seal = %v after %d reads", err, *reads)
	}
}

func TestRunRejectsAtomicSaveDuringSealRead(t *testing.T) {
	skipWithoutStamps(t)
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(resetFileDigestTrust)
	resetFileDigestTrust()
	f := writeRequestReadFixture(t, 2)
	target := f.sources[0]
	edited := strings.Replace(f.contents[target], "return 0;", "return 7;", 1)
	saved := saveAfterOpen(t, target, func() { atomicSave(t, target, edited) })
	run := RunCasesContext(context.Background(), f.index, f.options, f.cases)
	if !saved() {
		t.Fatal("the run never read the racy source")
	}
	if run.Summary().CompileErrors == 0 ||
		!strings.Contains(testreportRunDetails(run), "source snapshot mismatch for "+filepath.ToSlash(target)) {
		t.Fatalf("run passed on bytes the path no longer names: %s", testreportRunDetails(run))
	}
}

func TestSealQueuesPublicationsUntilAccepted(t *testing.T) {
	path, captured, _, _ := recentSealFixture(t, "first")
	var request requestFileDigests
	request.beginSealing()
	if _, err := request.current(path, captured); err != nil {
		t.Fatal(err)
	}
	var order []int
	request.publish(func() { order = append(order, 1) })
	request.publish(func() { order = append(order, 2) })
	if len(order) != 0 {
		t.Fatalf("published %v before the seal", order)
	}
	if err := request.seal(); err != nil {
		t.Fatal(err)
	}
	request.publish(func() { order = append(order, 3) })
	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 3 {
		t.Fatalf("publication order = %v, want 1 2 3", order)
	}
}

func TestSealDropsPublicationsWhenRejected(t *testing.T) {
	for _, rejectedBy := range []string{"seal", "boundary"} {
		t.Run(rejectedBy, func(t *testing.T) {
			path, captured, stamp, _ := recentSealFixture(t, "first")
			var request requestFileDigests
			request.beginSealing()
			if _, err := request.current(path, captured); err != nil {
				t.Fatal(err)
			}
			published := 0
			request.publish(func() { published++ })
			if rejectedBy == "seal" {
				holdStamp(path, stamp)
			} else {
				ctimeTick(t, path)
			}
			if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
				t.Fatal(err)
			}
			if rejectedBy == "boundary" {
				if got, err := request.current(path, captured); err != nil || got == captured {
					t.Fatalf("boundary after a stamp-moving write = %x, %v", got, err)
				}
			}
			if err := request.seal(); err == nil {
				t.Fatal("seal accepted a changed file")
			}
			request.publish(func() { published++ })
			if published != 0 {
				t.Fatalf("a rejected request published %d writes", published)
			}
		})
	}
}

func TestUnsealedRequestPublishesAtOnce(t *testing.T) {
	var request requestFileDigests
	published := 0
	request.publish(func() { published++ })
	(*requestFileDigests)(nil).publish(func() { published++ })
	if published != 2 {
		t.Fatalf("published %d writes, want 2", published)
	}
}

// A file that moves after an accepted seal does not undo the decision, and
// nothing more is published for the generation.
func TestAcceptedSealStandsAndStopsPublishingAfterDrift(t *testing.T) {
	path, captured, _, _ := recentSealFixture(t, "first")
	var request requestFileDigests
	request.beginSealing()
	if _, err := request.current(path, captured); err != nil {
		t.Fatal(err)
	}
	if err := request.seal(); err != nil {
		t.Fatal(err)
	}
	ctimeTick(t, path)
	if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := request.current(path, captured); err != nil || got == captured {
		t.Fatalf("boundary after the seal = %x, %v", got, err)
	}
	published := 0
	request.publish(func() { published++ })
	if err := request.seal(); err != nil || published != 0 {
		t.Fatalf("seal = %v, published %d", err, published)
	}
}

func TestBoundaryChecksCapturedAbsence(t *testing.T) {
	skipWithoutStamps(t)
	path := filepath.Join(t.TempDir(), "A.cls-meta.xml")
	var request requestFileDigests
	request.beginSealing()
	if err := request.absent(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("<ApexClass/>"), 0o600); err != nil {
		t.Fatal(err)
	}
	var mismatch *SourceSnapshotMismatchError
	if err := request.absent(path); !errors.As(err, &mismatch) || mismatch.File != path {
		t.Fatalf("boundary accepted a companion that appeared: %v", err)
	}
	if err := request.seal(); !errors.As(err, &mismatch) || mismatch.File != path {
		t.Fatalf("seal accepted a request a boundary rejected: %v", err)
	}
}

// sameStampEdit rewrites path with same-size content and restores its mtime,
// the write a coarse filesystem cannot show. Use it with holdRequestStamp.
func sameStampEdit(t *testing.T, path, content string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Error(err)
		return
	}
	if int64(len(content)) != info.Size() {
		t.Errorf("edit of %s changes its size", path)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Error(err)
	}
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Error(err)
	}
}

func sameStampEditAtStage(t *testing.T, stage, path, content string) (edited func() bool) {
	t.Helper()
	var once sync.Once
	var done atomic.Bool
	t.Cleanup(setSnapshotValidationHookForTesting(func(current string) {
		if current != stage {
			return
		}
		once.Do(func() {
			sameStampEdit(t, path, content)
			done.Store(true)
		})
	}))
	return done.Load
}

// rebuild rebuilds the fixture index and artifacts from the files on disk.
func (f *requestReadFixture) rebuild(t *testing.T) {
	t.Helper()
	p, err := project.Load(f.root)
	if err != nil {
		t.Fatal(err)
	}
	s, err := gladeschema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index, artifacts := typesys.BuildWithArtifacts(p, s)
	for _, diag := range index.Diagnostics {
		if diag.Severity == diagnostic.Error {
			t.Fatalf("fixture diagnostics: %#v", index.Diagnostics)
		}
	}
	f.index = index
	f.options.BuildArtifacts = &artifacts
	f.options.SourceDigests = artifacts.SourceDigests
	f.options.ProjectSnapshot = &p
	f.cases = Discover(index, Options{})
}

// invalidRequestFixture is a fixture whose first service does not compile,
// with the same-size source that repairs it.
func invalidRequestFixture(t *testing.T) (f *requestReadFixture, target, repaired string) {
	t.Helper()
	f = writeRequestReadFixture(t, 2)
	target = f.sources[0]
	repaired = f.contents[target]
	invalid := strings.Replace(repaired, "return 0;", "return q;", 1)
	if invalid == repaired || len(invalid) != len(repaired) {
		t.Fatalf("fixture source has no same-size invalid form: %q", repaired)
	}
	if err := os.WriteFile(target, []byte(invalid), 0o644); err != nil {
		t.Fatal(err)
	}
	f.contents[target] = invalid
	f.rebuild(t)
	return f, target, repaired
}

// Finding: the warm-up returned the semantic gate's compile diagnostics
// before the seal. A source repaired under an unchanged stamp while the gate
// ran was reported as still invalid.
func TestWarmUpSealsBeforeReportingDiagnostics(t *testing.T) {
	skipWithoutStamps(t)
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(resetFileDigestTrust)
	resetFileDigestTrust()
	f, target, repaired := invalidRequestFixture(t)
	holdRequestStamp(t, target)

	err := WarmRuntimeWithBuildArtifacts(context.Background(), f.index, f.options.BuildArtifacts)
	var mismatch *SourceSnapshotMismatchError
	if err == nil || errors.As(err, &mismatch) {
		t.Fatalf("warm-up of an invalid, unchanged source = %v, want its compile diagnostic", err)
	}
	// That warm-up was accepted and published its diagnostics. Start clean.
	InvalidateRuntimeCaches()
	if err := os.RemoveAll(filepath.Join(f.root, ".glade")); err != nil {
		t.Fatal(err)
	}

	didEdit := sameStampEditAtStage(t, "semantic_before_cache_publication", target, repaired)
	reads, stop := f.countReads(t)
	err = WarmRuntimeWithBuildArtifacts(context.Background(), f.index, f.options.BuildArtifacts)
	stop()
	if !didEdit() {
		t.Fatal("warm-up never reached semantic_before_cache_publication")
	}
	if !errors.As(err, &mismatch) || mismatch.File != target {
		t.Fatalf("warm-up reported diagnostics of a source that was repaired during validation: %v", err)
	}
	if reads[target] != 1 {
		t.Fatalf("warm-up read the source %d times, want 1", reads[target])
	}
	assertNoGenerationPublished(t, f.root)
}

// The run form of the same finding.
func TestRunSealsBeforeReportingDiagnostics(t *testing.T) {
	skipWithoutStamps(t)
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(resetFileDigestTrust)
	resetFileDigestTrust()
	f, target, repaired := invalidRequestFixture(t)
	holdRequestStamp(t, target)

	unchanged := RunCasesContext(context.Background(), f.index, f.options, f.cases)
	if details := testreportRunDetails(unchanged); unchanged.Summary().CompileErrors == 0 || strings.Contains(details, "source snapshot mismatch") {
		t.Fatalf("run of an invalid, unchanged source: %s", details)
	}
	InvalidateRuntimeCaches()

	didEdit := sameStampEditAtStage(t, "semantic_before_cache_publication", target, repaired)
	run := RunCasesContext(context.Background(), f.index, f.options, f.cases)
	if !didEdit() {
		t.Fatal("run never reached semantic_before_cache_publication")
	}
	if !strings.Contains(testreportRunDetails(run), "source snapshot mismatch for "+filepath.ToSlash(target)) {
		t.Fatalf("run reported diagnostics of a source that was repaired during validation: %s", testreportRunDetails(run))
	}
	assertNoGenerationPublished(t, f.root)
}

// assertNoGenerationPublished fails when any shared cache, in memory or under
// root, holds state derived from a generation.
func assertNoGenerationPublished(t *testing.T, root string) {
	t.Helper()
	runtimeCacheMu.RLock()
	runtimes := len(runtimeCache)
	runtimeCacheMu.RUnlock()
	setupCacheMu.RLock()
	setups := len(setupCache)
	setupCacheMu.RUnlock()
	testCacheMu.RLock()
	tests := len(testCache)
	testCacheMu.RUnlock()
	semaDiagnosticsCacheMu.RLock()
	diagnostics := len(semaDiagnosticsCache)
	semaDiagnosticsCacheMu.RUnlock()
	if semantic := semanticResults.Stats().Entries; runtimes+setups+tests+diagnostics+semantic != 0 {
		t.Errorf("rejected generation in memory: runtimes=%d setups=%d tests=%d diagnostics=%d semantic=%d", runtimes, setups, tests, diagnostics, semantic)
	}
	if files, _ := filepath.Glob(filepath.Join(root, startupcache.SubdirTest, "startup*")); len(files) != 0 {
		t.Errorf("rejected generation has a runtime on disk: %v", files)
	}
	if results, _ := filepath.Glob(filepath.Join(root, ".glade", "semantic", "result-*.json")); len(results) != 0 {
		t.Errorf("rejected generation has semantic results on disk: %v", results)
	}
}

// Finding: a disk write queued for the background writer before the seal was
// still written after the seal failed. Hold the writer, fail the request,
// then let the writer drain.
func TestQueuedDiskWriteNeverPublishesRejectedGeneration(t *testing.T) {
	skipWithoutStamps(t)
	// The assertion covers process-wide caches. Finish publications from earlier
	// tests before clearing their accepted generations.
	WaitForRuntimeCacheWork()
	InvalidateRuntimeCaches()
	for _, stage := range []string{"runtime_before_disk_cache_publication", "test_before_cache_publication"} {
		t.Run(stage, func(t *testing.T) {
			t.Cleanup(EnableDiskCacheForTesting())
			t.Cleanup(InvalidateRuntimeCaches)
			t.Cleanup(resetFileDigestTrust)
			resetFileDigestTrust()
			f := writeRequestReadFixture(t, 2)
			f.options.NoDiskCache = false
			f.options.BackgroundDiskPublication = true
			target := f.sources[0]
			edited := strings.Replace(f.contents[target], "return 0;", "return 7;", 1)
			holdRequestStamp(t, target)
			didEdit := sameStampEditAtStage(t, stage, target, edited)

			backgroundPublications.Lock()
			t.Cleanup(func() {
				backgroundPublications.Unlock()
				WaitForRuntimeCacheWork()
				assertNoGenerationPublished(t, f.root)
			})
			run := RunCasesContext(context.Background(), f.index, f.options, f.cases)
			if !didEdit() {
				t.Fatalf("run never reached %s", stage)
			}
			if run.Summary().CompileErrors == 0 ||
				!strings.Contains(testreportRunDetails(run), "source snapshot mismatch for "+filepath.ToSlash(target)) {
				t.Fatalf("run accepted a same-stamp edit at %s: %s", stage, testreportRunDetails(run))
			}
		})
	}
}

// An accepted request still publishes through the background writer.
func TestAcceptedRequestPublishesThroughBackgroundWriter(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(resetFileDigestTrust)
	resetFileDigestTrust()
	f := writeRequestReadFixture(t, 2)
	f.options.NoDiskCache = false
	f.options.BackgroundDiskPublication = true
	run := RunCasesContext(context.Background(), f.index, f.options, f.cases)
	if run.Summary().Passed != 1 {
		t.Fatalf("run: %s", testreportRunDetails(run))
	}
	WaitForRuntimeCacheWork()
	if files, _ := filepath.Glob(filepath.Join(f.root, startupcache.SubdirTest, "startup*")); len(files) == 0 {
		t.Fatal("accepted generation has no runtime on disk")
	}
	runtimeCacheMu.RLock()
	runtimes := len(runtimeCache)
	runtimeCacheMu.RUnlock()
	if runtimes == 0 || semanticResults.Stats().Entries == 0 {
		t.Fatalf("accepted generation in memory: runtimes=%d semantic=%d", runtimes, semanticResults.Stats().Entries)
	}
}

// Finding: the journal-isolation probe read the selected test class from disk
// after the seal, a second physical read that could see a later save. The
// probe now plans from the bytes the run compiled.
func TestJournalIsolationProbeReadsCapturedSource(t *testing.T) {
	ResetPerfCounters()
	storage.ResetCloneStats()
	t.Cleanup(ResetPerfCounters)
	t.Cleanup(storage.ResetCloneStats)
	t.Cleanup(InvalidateRuntimeCaches)

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	testClass := filepath.Join(root, "force-app/main/default/classes/ProbeGenerationTest.cls")
	const source = `
@isTest
private class ProbeGenerationTest {
  @TestSetup static void setup() {
    insert new Account(Name = 'Fixture');
  }
  @isTest static void firstMethod() {
    insert new Account(Name = 'First');
  }
  @isTest static void secondMethod() {
    System.assertEquals(1, [SELECT count() FROM Account]);
  }
}
`
	writeFile(t, testClass, source)
	var saved atomic.Bool
	options := Options{Progress: func(progress TestProgress) {
		// compile_done follows the seal. A probe that reads the class from
		// disk now sees a class that cannot use the journal.
		if progress.Event == "compile_done" && saved.CompareAndSwap(false, true) {
			writeFile(t, testClass, source+"// Test.setMock(HttpCalloutMock.class, null);\n")
		}
	}}
	run := Run(loadTestIndex(t, root), options)
	if !saved.Load() {
		t.Fatal("run never reported compile_done")
	}
	if got := run.Summary(); got.Total != 2 || got.Passed != 2 {
		t.Fatalf("summary = %#v: %s", got, testreportRunDetails(run))
	}
	if stats := SnapshotPerfCounters(); stats.JournalRollbacks != 2 {
		t.Fatalf("journal rollbacks = %d, want 2: the probe planned from bytes the run did not compile", stats.JournalRollbacks)
	}
}

func TestIsolationProbeReaderNeverReadsDisk(t *testing.T) {
	file := filepath.Join(t.TempDir(), "MergeProbeTest.cls")
	writeFile(t, file, "@isTest private class MergeProbeTest {}")
	captured := map[string]string{file: "@isTest private class MergeProbeTest { @isTest static void a() { merge new Account() new Account(); } @isTest static void b() {} }"}
	opts := Options{capturedSource: func(path string) (string, bool) {
		raw, ok := captured[path]
		return raw, ok
	}}
	planned := []testCasePlan{
		{TestCase: TestCase{ClassName: "MergeProbeTest", MethodName: "a", File: file}},
		{TestCase: TestCase{ClassName: "MergeProbeTest", MethodName: "b", File: file}},
	}
	if classSupportsJournalIsolation([]int{0, 1}, planned, opts.isolationProbeReader()) {
		t.Fatal("probe ignored the captured source and read the file on disk")
	}
	if _, err := opts.isolationProbeReader()(file + ".missing"); !errors.Is(err, errSourceNotCaptured) {
		t.Fatalf("probe of a file outside the generation = %v", err)
	}
}

// The startup cache lookup and publication of a sealing request are answered
// by the seal: the cache reads no Apex source or companion itself.
func TestDiskRuntimeLookupReadsNoSourceOutsideTheSeal(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(resetFileDigestTrust)
	resetFileDigestTrust()
	f := writeRequestReadFixture(t, 3)
	f.options.NoDiskCache = false
	watched := make(map[string]bool)
	for _, path := range append(append([]string(nil), f.sources...), f.sidecars...) {
		watched[path] = true
	}
	for _, shape := range []string{"cold", "disk hit"} {
		InvalidateRuntimeCaches()
		f.rewriteIdentical(t)
		t.Cleanup(SetFileValidationTimeForTesting(time.Now()))
		var mu sync.Mutex
		cacheReads := make(map[string]int)
		stopCache := startupcache.SetInputReadHookForTesting(func(path string) {
			if watched[path] {
				mu.Lock()
				cacheReads[path]++
				mu.Unlock()
			}
		})
		reads, stop := f.countReads(t)
		run := RunCasesContext(context.Background(), f.index, f.options, f.cases)
		stop()
		stopCache()
		if run.Summary().Passed != 1 {
			t.Fatalf("%s run: %s", shape, testreportRunDetails(run))
		}
		f.assertReadOnce(t, reads)
		if len(cacheReads) != 0 {
			t.Fatalf("%s run: the startup cache read sources itself: %v", shape, cacheReads)
		}
	}
}

// A quiet file is decided by its boundaries: the first reads it, later ones
// compare its stamp, and the seal neither reads nor stats it again.
func TestSealLeavesProvenFilesToTheirBoundaries(t *testing.T) {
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
	if _, err := request.current(path, captured); err != nil {
		t.Fatal(err)
	}
	stats := 0
	stat := func(p string) (filestamp.Stamp, bool) {
		stats++
		return filestamp.Stat(p)
	}
	previous := requestDigestStatHook.Swap(&stat)
	t.Cleanup(func() { requestDigestStatHook.Store(previous) })
	if err := request.seal(); err != nil || *reads != 1 || stats != 0 {
		t.Fatalf("seal = %v, %d reads, %d stats", err, *reads, stats)
	}
	// A write to a quiet file always moves its stamp: the next boundary reads.
	ctimeTick(t, path)
	if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := request.current(path, captured); err != nil || got == captured || *reads != 2 {
		t.Fatalf("boundary after a write to a proven file = %x, %v, %d reads", got, err, *reads)
	}
}

// A compile-gate rerun continues the request its outermost run decided: the
// project subset is run under the same seal and no source is read again.
func TestCompileGateRerunReadsEachSourceOnce(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(resetFileDigestTrust)
	resetFileDigestTrust()
	f := writeRequestReadFixture(t, 3)
	invalid := f.sources[1]
	broken := strings.Replace(f.contents[invalid], "return 1;", "return q;", 1)
	if broken == f.contents[invalid] {
		t.Fatalf("fixture source changed: %q", f.contents[invalid])
	}
	if err := os.WriteFile(invalid, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	f.contents[invalid] = broken
	f.rebuild(t)
	for range 2 {
		f.rewriteIdentical(t)
		t.Cleanup(SetFileValidationTimeForTesting(time.Now()))
		reads, stop := f.countReads(t)
		run := RunCasesContext(context.Background(), f.index, f.options, f.cases)
		stop()
		if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
			t.Fatalf("the test that does not use the invalid class did not run: %s", testreportRunDetails(run))
		}
		if len(run.ExcludedClasses) == 0 {
			t.Fatalf("run excluded no class: %s", testreportRunDetails(run))
		}
		f.assertReadOnce(t, reads)
	}
}

// A racy file whose size is not the captured size cannot hold the captured
// bytes. The boundary reads it at once instead of leaving it to the seal.
func TestBoundaryReadsRacyFileOfAnotherSizeAtOnce(t *testing.T) {
	path, captured, _, reads := recentSealFixture(t, "first")
	var request requestFileDigests
	request.beginSealing()
	request.expectSizes(map[string]string{path: "first"})
	if got, err := request.current(path, captured); err != nil || got != captured || *reads != 0 {
		t.Fatalf("same-size boundary = %x, %v, %d reads", got, err, *reads)
	}

	path, captured, _, reads = recentSealFixture(t, "a longer source")
	request = requestFileDigests{}
	request.beginSealing()
	request.expectSizes(map[string]string{path: "first"})
	got, err := request.current(path, captured)
	if err != nil || got != sha256.Sum256([]byte("a longer source")) || *reads != 1 {
		t.Fatalf("boundary for a file of another size = %x, %v, %d reads", got, err, *reads)
	}
}

// A save that changes a source's size fails the run at its first boundary,
// before the semantic gate or any cache lookup, on one read of the file.
func TestRunRejectsSizeChangingSaveBeforeTheSemanticGate(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(resetFileDigestTrust)
	resetFileDigestTrust()
	f := writeRequestReadFixture(t, 2)
	if prime := RunCasesContext(context.Background(), f.index, f.options, f.cases); prime.Summary().Passed != 1 {
		t.Fatalf("prime run: %s", testreportRunDetails(prime))
	}
	target := f.sources[0]
	if err := os.WriteFile(target, []byte(f.contents[target]+"\n// saved\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var stages []string
	t.Cleanup(setSnapshotValidationHookForTesting(func(stage string) {
		mu.Lock()
		stages = append(stages, stage)
		mu.Unlock()
	}))
	reads, stop := f.countReads(t)
	ResetPerfCounters()
	options := f.options
	options.PerfCounters = true
	run := RunCasesContext(context.Background(), f.index, options, f.cases)
	stop()
	if run.Summary().CompileErrors == 0 ||
		!strings.Contains(testreportRunDetails(run), "source snapshot mismatch for "+filepath.ToSlash(target)) {
		t.Fatalf("run accepted a changed source: %s", testreportRunDetails(run))
	}
	mu.Lock()
	defer mu.Unlock()
	if len(stages) != 0 {
		t.Fatalf("run went on to %v with a source of another size on disk", stages)
	}
	if phases := SnapshotPerfCounters().Phases; phases.MemoryCacheHits != 0 || phases.DiskCacheHits != 0 || phases.SemanticMemoryCacheHits != 0 {
		t.Fatalf("run looked up caches for a generation that was already gone: %#v", phases)
	}
	if reads[target] != 1 {
		t.Fatalf("run read the changed source %d times, want 1", reads[target])
	}
}

// A recently saved file the filesystem clock has ticked past is read once, at
// its first boundary, and that read proves it: the seal reads nothing.
func TestBoundaryProvesFileTheClockHasTickedPast(t *testing.T) {
	path, captured, _, reads := recentSealFixture(t, "first")
	tickedFileClock(t)
	var request requestFileDigests
	request.beginSealing()
	for range 3 {
		if got, err := request.current(path, captured); err != nil || got != captured {
			t.Fatalf("boundary = %x, %v", got, err)
		}
	}
	if err := request.seal(); err != nil || *reads != 1 {
		t.Fatalf("seal = %v after %d reads, want the first boundary's single read", err, *reads)
	}

	// A same-size save since capture fails at the first boundary.
	path, captured, _, reads = recentSealFixture(t, "first")
	tickedFileClock(t)
	if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	request = requestFileDigests{}
	request.beginSealing()
	if got, err := request.current(path, captured); err != nil || got == captured || *reads != 1 || !request.rejected() {
		t.Fatalf("boundary for a changed file = %x, %v, %d reads", got, err, *reads)
	}
}

func TestFileClockProbeReusedUntilNextSave(t *testing.T) {
	path, captured, stamp, reads := recentSealFixture(t, "first")
	tick := stamp.Ctime + 1
	var probes int
	setFileClockProbe(t, func(dev uint64) (int64, bool) {
		if dev != stamp.Dev {
			t.Fatalf("probe device = %d, want %d", dev, stamp.Dev)
		}
		probes++
		return tick, true
	})
	for range 2 {
		var request requestFileDigests
		request.beginSealing()
		if got, err := request.current(path, captured); err != nil || got != captured || *reads != 1 {
			t.Fatalf("boundary = %x, %v after %d reads, want one read for the unchanged stamp", got, err, *reads)
		}
		if err := request.seal(); err != nil || *reads != 1 || probes != 1 {
			t.Fatalf("seal = %v after %d reads and %d probes, want one read and one probe", err, *reads, probes)
		}
	}

	if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Model a same-size save in the cached probe's tick. Equality must
	// trigger a refresh, just as a stamp newer than the cached tick does.
	stamp.Ctime = tick
	holdStamp(path, stamp)
	tick++
	var request requestFileDigests
	request.beginSealing()
	if got, err := request.current(path, captured); err != nil || got != sha256.Sum256([]byte("other")) ||
		!request.rejected() || *reads != 2 || probes != 2 {
		t.Fatalf("saved file boundary = %x, %v after %d reads and %d probes", got, err, *reads, probes)
	}
}

// A watcher can report a save even when the next stat returns the same stamp.
// The next request must establish its own evidence after runtime invalidation.
func TestRuntimeInvalidationRetiresRecentFileProof(t *testing.T) {
	path, captured, stamp, reads := recentSealFixture(t, "first")
	tickedFileClock(t)
	var prime requestFileDigests
	prime.beginSealing()
	if got, err := prime.current(path, captured); err != nil || got != captured {
		t.Fatalf("prime digest = %x, %v", got, err)
	}
	if err := prime.seal(); err != nil || *reads != 1 {
		t.Fatalf("prime seal = %v after %d reads", err, *reads)
	}

	sameStampEdit(t, path, "other")
	holdStamp(path, stamp)
	InvalidateRuntimeCaches()
	var next requestFileDigests
	next.beginSealing()
	if got, err := next.current(path, captured); err != nil || got != sha256.Sum256([]byte("other")) {
		t.Fatalf("digest after invalidation = %x, %v", got, err)
	}
	var mismatch *SourceSnapshotMismatchError
	if err := next.seal(); !errors.As(err, &mismatch) || *reads != 2 {
		t.Fatalf("seal after invalidation = %v after %d reads, want a mismatch on a fresh read", err, *reads)
	}
}

func TestClockProofCannotTrustStampFromReplacementRead(t *testing.T) {
	path, captured, stamp, _ := recentSealFixture(t, "first")
	tickedFileClock(t)
	saved := saveAfterOpen(t, path, func() { atomicSave(t, path, "first") })
	var request requestFileDigests
	request.beginSealing()
	if got, err := request.current(path, captured); err != nil || got != captured || !saved() {
		t.Fatalf("boundary after same-content replacement = %x, %v, saved=%t", got, err, saved())
	}
	if replacement, ok := filestamp.Stat(path); !ok || replacement.Ino == stamp.Ino {
		t.Fatalf("replacement did not change the observed identity: %v", replacement)
	}
	if _, ok := trustedCurrentFileDigest(path); ok {
		t.Fatal("the clock proof covered a different stamp from the verified read")
	}
}

func TestFileClockProbeRefreshPerDevice(t *testing.T) {
	// Device 1 has a cached bound; device 2 initially has no working probe.
	ticks := map[uint64]int64{1: 10}
	probes := map[uint64]int{}
	setFileClockProbe(t, func(dev uint64) (int64, bool) {
		probes[dev]++
		tick, ok := ticks[dev]
		return tick, ok
	})
	quiet := func(request *requestFileDigests, dev uint64, ctime int64) bool {
		return request.quietByTickLocked(filestamp.Stamp{Dev: dev, Ctime: ctime}) != nil
	}
	var prime requestFileDigests
	if !quiet(&prime, 1, 9) {
		t.Fatal("initial probe did not prove a quiet stamp")
	}
	var request requestFileDigests
	if !quiet(&request, 1, 9) || probes[1] != 1 {
		t.Fatal("an older stamp did not reuse the cached probe")
	}
	if quiet(&request, 2, 9) || probes[2] != 1 {
		t.Fatal("a bound from a different device proved a stamp")
	}
	ticks[1] = 12
	ticks[2] = 20
	if quiet(&request, 2, 9) || probes[2] != 1 {
		t.Fatal("a failed probe was retried in the same request")
	}
	if !quiet(&request, 1, 11) || quiet(&request, 1, 12) || quiet(&request, 1, 13) || probes[1] != 2 {
		t.Fatal("refresh did not prove only earlier stamps with one probe per request and device")
	}
	var next requestFileDigests
	if !quiet(&next, 1, 11) || probes[1] != 2 || !quiet(&next, 2, 9) || probes[2] != 2 {
		t.Fatal("next request did not reuse the refreshed bound and retry the failed probe")
	}
}

func TestFileClockProbeDiscardedAfterWallRollback(t *testing.T) {
	const dev = 1
	stamp := filestamp.Stamp{Dev: dev, Ctime: 9}
	now := fileClockTime{wall: 20}
	var probes int
	clock := &fileClock{
		now: func() fileClockTime { return now },
		probe: func(uint64) (int64, bool) {
			probes++
			return now.wall, true
		},
	}
	previous := fileClockProbeHook.Swap(clock)
	t.Cleanup(func() { fileClockProbeHook.Store(previous) })
	var first, cached, afterRollback requestFileDigests
	if first.quietByTickLocked(stamp) == nil || cached.quietByTickLocked(stamp) == nil || probes != 1 {
		t.Fatalf("unchanged clock should share one probe across requests, got %d", probes)
	}

	// A same-size save after the rollback can match the new probe's tick.
	// Neither an existing request nor a new one can prove that stamp quiet.
	now = fileClockTime{wall: 9, monotonic: time.Millisecond}
	if cached.quietByTickLocked(stamp) != nil || probes != 2 {
		t.Fatalf("existing request used the pre-rollback bound, probes = %d", probes)
	}
	if afterRollback.quietByTickLocked(stamp) != nil || probes != 3 {
		t.Fatalf("new request used the pre-rollback bound, probes = %d", probes)
	}
	stamp.Ctime--
	var older requestFileDigests
	if older.quietByTickLocked(stamp) == nil || probes != 3 {
		t.Fatalf("stamp earlier than the new tick did not reuse the lower bound, probes = %d", probes)
	}
}

func TestFileClockProbeExpiresByMonotonicAge(t *testing.T) {
	const dev = 1
	now := fileClockTime{wall: 20}
	var probes int
	clock := fileClock{
		now: func() fileClockTime { return now },
		probe: func(uint64) (int64, bool) {
			probes++
			return now.wall, probes == 1
		},
	}
	if tick := clock.observe(dev, 9); !tick.ok || probes != 1 {
		t.Fatalf("initial probe = %+v, probes = %d", tick, probes)
	}
	// A forward wall jump does not consume the TTL.
	now = fileClockTime{wall: 20 + int64(time.Hour), monotonic: time.Second}
	if tick := clock.observe(dev, 9); !tick.ok || probes != 1 {
		t.Fatalf("probe at the TTL boundary = %+v, probes = %d", tick, probes)
	}
	// Keep the wall clock fixed and let only the monotonic clock advance.
	now.monotonic++
	if tick := clock.observe(dev, 9); tick.ok || probes != 2 {
		t.Fatalf("failed refresh reused the expired reading: %+v, probes = %d", tick, probes)
	}
}

func TestClockProvenDigestsRejectSameStampRewriteAfterProbeDrop(t *testing.T) {
	for _, invalidation := range []string{"rollback", "expiry"} {
		t.Run(invalidation, func(t *testing.T) {
			path, captured, stamp, reads := recentSealFixture(t, "first")
			holdStamp(path, stamp)
			now := fileClockTime{wall: stamp.Ctime + 1}
			tick := stamp.Ctime + 1
			clock := &fileClock{
				now:   func() fileClockTime { return now },
				probe: func(uint64) (int64, bool) { return tick, true },
			}
			previous := fileClockProbeHook.Swap(clock)
			t.Cleanup(func() { fileClockProbeHook.Store(previous) })

			boundary := func(request *requestFileDigests) {
				t.Helper()
				if got, err := request.current(path, captured); err != nil || got != captured {
					t.Fatalf("boundary = %x, %v, want captured digest", got, err)
				}
			}
			var first, shared, next requestFileDigests
			first.beginSealing()
			boundary(&first)
			shared.beginSealing()
			boundary(&shared)
			if *reads != 1 {
				t.Fatalf("initial requests read %d times, want 1", *reads)
			}

			tick = stamp.Ctime
			if invalidation == "rollback" {
				now.wall--
			} else {
				now.monotonic = fileClockProbeTTL + 1
			}
			if bound := clock.observe(stamp.Dev, stamp.Ctime); !bound.ok || bound.ctime != stamp.Ctime {
				t.Fatalf("clock retained the old bound: %+v", bound)
			}
			if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
				t.Fatal(err)
			}
			// Recover wall time after detection so the epoch must carry the
			// rollback forward to entries that still hold the old observation.
			now.wall = stamp.Ctime + 1
			boundary(&shared)
			next.beginSealing()
			boundary(&next)
			if *reads != 1 {
				t.Fatalf("boundaries read %d times, want the original read only", *reads)
			}
			for _, request := range []*requestFileDigests{&first, &shared, &next} {
				err := request.seal()
				var mismatch *SourceSnapshotMismatchError
				if !errors.As(err, &mismatch) || mismatch.File != path {
					t.Errorf("seal = %v, want source snapshot mismatch for the rewrite", err)
				}
			}
			if got, err := currentFileDigest(path); err != nil || got != sha256.Sum256([]byte("other")) || *reads != 5 {
				t.Fatalf("direct lookup = %x, %v after %d reads, want the rewritten digest after 5 reads", got, err, *reads)
			}
		})
	}
}

func TestFileClockProbeCannotPublishAcrossRollback(t *testing.T) {
	const dev = 1
	now := fileClockTime{wall: 20}
	clock := fileClock{now: func() fileClockTime { return now }}
	clock.probe = func(uint64) (int64, bool) { return now.wall, true }
	if tick := clock.observe(dev, 9); tick.ctime != 20 {
		t.Fatalf("initial probe = %+v, want bound 20", tick)
	}
	clock.probe = func(uint64) (int64, bool) {
		clock.probe = func(uint64) (int64, bool) { return now.wall, true }
		// Interleave a second request before the first probe publishes its
		// old reading. Let wall time recover before the old probe returns.
		now = fileClockTime{wall: 9, monotonic: time.Millisecond}
		if tick := clock.observe(dev, 9); !tick.ok || tick.ctime != 9 {
			t.Fatalf("post-rollback probe = %+v, want bound 9", tick)
		}
		now = fileClockTime{wall: 21, monotonic: 2 * time.Millisecond}
		return 21, true
	}
	if tick := clock.observe(dev, 20); !tick.ok || tick.ctime != 9 {
		t.Fatalf("late probe returned %+v, want post-rollback bound 9", tick)
	}
	if tick := clock.observe(dev, 8); !tick.ok || tick.ctime != 9 {
		t.Fatalf("next observation = %+v, want post-rollback bound 9", tick)
	}
}

func TestFileClockProbeConcurrentRefreshKeepsNewestBound(t *testing.T) {
	var probes atomic.Int32
	olderStarted := make(chan struct{})
	returnOlder := make(chan struct{})
	setFileClockProbe(t, func(uint64) (int64, bool) {
		if probes.Add(1) == 1 {
			close(olderStarted)
			<-returnOlder
			return 10, true
		}
		return 20, true
	})
	const dev = 1
	olderResult := make(chan bool, 1)
	go func() {
		var request requestFileDigests
		olderResult <- request.quietByTickLocked(filestamp.Stamp{Dev: dev, Ctime: 9}) != nil
	}()
	<-olderStarted
	newerResult := make(chan bool, 1)
	go func() {
		var request requestFileDigests
		newerResult <- request.quietByTickLocked(filestamp.Stamp{Dev: dev, Ctime: 15}) != nil
	}()
	var newerQuiet bool
	select {
	case newerQuiet = <-newerResult:
	case <-time.After(5 * time.Second):
		close(returnOlder)
		<-olderResult
		<-newerResult
		t.Fatal("new probe could not finish while an older probe was in flight")
	}
	close(returnOlder)
	if !<-olderResult || !newerQuiet {
		t.Fatal("concurrent probes did not prove their earlier stamps")
	}
	var next requestFileDigests
	if next.quietByTickLocked(filestamp.Stamp{Dev: dev, Ctime: 15}) == nil || probes.Load() != 2 {
		t.Fatalf("the late older reading replaced the newer bound, probes = %d", probes.Load())
	}

	// Start readers of the shared bound and writers for new devices together.
	// Their cache operations have no ordering between them.
	start := make(chan struct{})
	var requests sync.WaitGroup
	for id := uint64(2); id <= 9; id++ {
		requests.Go(func() {
			<-start
			var request requestFileDigests
			for _, device := range []uint64{dev, id} {
				if request.quietByTickLocked(filestamp.Stamp{Dev: device, Ctime: 15}) == nil {
					t.Errorf("device %d: ctime 15 was not covered by the bound 20", device)
				}
			}
		})
	}
	close(start)
	requests.Wait()
	if probes.Load() != 10 {
		t.Fatalf("%d probes, want two for the shared device and one for each new device", probes.Load())
	}
}

// The probe reads the clock of the device it is asked about: a file written
// before it has an earlier or equal ctime, one written after it a later or
// equal one.
func TestFileClockProbeBracketsWrites(t *testing.T) {
	skipWithoutStamps(t)
	dir := t.TempDir()
	before := filepath.Join(dir, "before")
	if err := os.WriteFile(before, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	first, ok := filestamp.Stat(before)
	if !ok {
		t.Fatal("missing stamp")
	}
	tick, probed := probeFileClock(first.Dev)
	if !probed {
		t.Fatal("no probe location on the test directory's device")
	}
	after := filepath.Join(dir, "after")
	if err := os.WriteFile(after, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	second, _ := filestamp.Stat(after)
	if first.Ctime > tick || second.Ctime < tick {
		t.Fatalf("ctime before %d, probe %d, ctime after %d", first.Ctime, tick, second.Ctime)
	}
	if _, probed := probeFileClock(first.Dev + 1<<40); probed {
		t.Fatal("probe answered for a device it has no file on")
	}
}

// A same-size save fails the run at its first boundary once the filesystem
// clock has ticked past it, as a size-changing save always does.
func TestRunRejectsSameSizeSaveBeforeTheSemanticGate(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(resetFileDigestTrust)
	resetFileDigestTrust()
	f := writeRequestReadFixture(t, 2)
	if prime := RunCasesContext(context.Background(), f.index, f.options, f.cases); prime.Summary().Passed != 1 {
		t.Fatalf("prime run: %s", testreportRunDetails(prime))
	}
	target := f.sources[0]
	if err := os.WriteFile(target, []byte(strings.Replace(f.contents[target], "return 0;", "return 7;", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	tickedFileClock(t)
	var mu sync.Mutex
	var stages []string
	t.Cleanup(setSnapshotValidationHookForTesting(func(stage string) {
		mu.Lock()
		stages = append(stages, stage)
		mu.Unlock()
	}))
	reads, stop := f.countReads(t)
	run := RunCasesContext(context.Background(), f.index, f.options, f.cases)
	stop()
	mu.Lock()
	defer mu.Unlock()
	if run.Summary().CompileErrors == 0 || len(stages) != 0 || reads[target] != 1 ||
		!strings.Contains(testreportRunDetails(run), "source snapshot mismatch for "+filepath.ToSlash(target)) {
		t.Fatalf("stages %v, %d reads: %s", stages, reads[target], testreportRunDetails(run))
	}
}

func TestSealRechecksProofWhenProbeStampExceedsCompletion(t *testing.T) {
	path, captured, stamp, reads := recentSealFixture(t, "first")
	now := fileClockTime{wall: stamp.Ctime + 100}
	clock := &fileClock{now: func() fileClockTime { return now }}
	clock.probe = func(uint64) (int64, bool) { return now.wall, true }
	previous := fileClockProbeHook.Swap(clock)
	t.Cleanup(func() { fileClockProbeHook.Store(previous) })

	var request requestFileDigests
	request.beginSealing()
	if got, err := request.current(path, captured); err != nil || got != captured || *reads != 1 {
		t.Fatalf("first boundary = %x, %v after %d reads", got, err, *reads)
	}
	clock.probe = func(uint64) (int64, bool) {
		now.wall++
		return stamp.Ctime + 105, true
	}
	if tick := clock.observe(stamp.Dev, now.wall); tick.ok {
		t.Error("probe stamp newer than completion granted a proof")
	}
	if _, ok := trustedCurrentFileDigest(path); ok {
		t.Error("earlier proof survived a detected rollback")
	}
	if err := request.seal(); err != nil || *reads != 2 {
		t.Fatalf("seal = %v after %d reads, want a fresh read", err, *reads)
	}
}

func TestSealUsesHashTimeForAgeAdmission(t *testing.T) {
	path, captured, stamp, reads := recentSealFixture(t, "first")
	tick := time.Unix(0, max(stamp.Ctime, stamp.Mtime))
	now := tick.Add(fileDigestTrustAge)
	setFileDigestClockForTesting(func() time.Time { return now })
	opened := saveAfterOpen(t, path, func() { now = tick })

	var request requestFileDigests
	request.beginSealing()
	if got, err := request.current(path, captured); err != nil || got != captured || !opened() || *reads != 1 {
		t.Fatalf("boundary = %x, %v after %d reads", got, err, *reads)
	}
	if _, ok := trustedCurrentFileDigest(path); ok {
		t.Error("recent hash admitted to shared trust")
	}
	if err := request.seal(); err != nil || *reads != 2 {
		t.Fatalf("seal = %v after %d reads, want the unproven digest reread", err, *reads)
	}
}

func TestFileClockProbePreservesExistingFile(t *testing.T) {
	skipWithoutStamps(t)
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	path := filepath.Join(dir, "glade-clock-probe")
	const content = "existing file"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	stamp, ok := filestamp.Stat(path)
	if !ok {
		t.Fatal("missing stamp")
	}
	saved, known := fileClockProbeDevices.LoadAndDelete(stamp.Dev)
	t.Cleanup(func() {
		if v, ok := fileClockProbeDevices.LoadAndDelete(stamp.Dev); ok {
			if f, ok := v.(*os.File); ok && f != nil {
				f.Close()
			}
		}
		if known {
			fileClockProbeDevices.Store(stamp.Dev, saved)
		}
	})
	for range 2 {
		if _, ok := probeFileClock(stamp.Dev); !ok {
			t.Fatal("missing clock probe")
		}
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != content {
		t.Fatalf("pre-existing file = %q, %v", got, err)
	}
}
