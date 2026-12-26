package apextest

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestMain(m *testing.M) {
	// Tests use unique t.TempDir() roots, so disk cache only adds gob I/O with
	// no hit rate. In-memory runtimeCache still applies.
	disableDiskCache.Store(true)
	// Strict heap measurements must equal a full walk. Every one is checked
	// for the first 512 per VM, then every 64th, so long tests stay linear;
	// GLADE_VM_HEAP_VERIFY_ALL=1 checks every one.
	vm.SetHeapFullWalkVerification(os.Getenv("GLADE_VM_HEAP_NO_VERIFY") == "",
		os.Getenv("GLADE_VM_HEAP_VERIFY_ALL") == "")
	vm.SetTypeContextVerification(true)
	vm.SetBoundFaultsNoted(true)
	vm.SetKeptDescribeVerification(true)
	vm.SetRecordPathVerification(true)
	vm.SetMemberRouteVerification(true)
	vm.SetSharedCollectionVerification(true)
	if err := applyShardSelection(); err != nil {
		fmt.Fprintf(os.Stderr, "apextest: %v\n", err)
		os.Exit(2)
	}
	code := m.Run()
	for _, fault := range vm.TakeSharedCollectionFaults() {
		_, _ = os.Stderr.WriteString("apextest: " + fault + "\n")
		code = 1
	}
	if stale := storage.StaleSharedDefinition(); stale != "" {
		fmt.Fprintf(os.Stderr, "apextest: a test changed the shared definition %s\n", stale)
		code = 1
	}
	for _, fault := range storage.TakeRecordsTokenFaults() {
		fmt.Fprintf(os.Stderr, "apextest: %s\n", fault)
		code = 1
	}
	removeSharedDiskRuntimeIsolation()
	os.Exit(code)
}

var runtimeCacheOwner struct {
	sync.Mutex
	test    string
	cleanup bool
}

// releaseRuntimeCachesAfterTest keeps the in-memory runtime caches from
// carrying one test's entries into the next. Each test builds its own project,
// so an entry is never read by a later test and only holds memory. A top-level
// test drops the caches when it ends. Subtests never drop their parent's
// entries; the first subtest call of a new top-level test drops what an
// earlier test left behind.
func releaseRuntimeCachesAfterTest(t *testing.T) {
	top, _, subtest := strings.Cut(t.Name(), "/")
	runtimeCacheOwner.Lock()
	changed := runtimeCacheOwner.test != top
	if changed {
		runtimeCacheOwner.test, runtimeCacheOwner.cleanup = top, false
	}
	register := !subtest && !runtimeCacheOwner.cleanup
	if register {
		runtimeCacheOwner.cleanup = true
	}
	runtimeCacheOwner.Unlock()
	if changed && subtest {
		InvalidateRuntimeCaches()
	}
	if register {
		t.Cleanup(func() {
			runtimeCacheOwner.Lock()
			if runtimeCacheOwner.test == top {
				runtimeCacheOwner.test, runtimeCacheOwner.cleanup = "", false
			}
			runtimeCacheOwner.Unlock()
			InvalidateRuntimeCaches()
		})
	}
}
