package apextest

import (
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// Allow for allocator variation while checking that the eager
// measurement includes the full declarations.
// With the 192 bytes of a vm.Value it is 16.8 MiB; with 312 it was above 17.
const passiveHeapFullFloor = 16 << 20

const passiveHeapChildEnv = "GLADE_PASSIVE_HEAP_CHILD"

// The runner's passive registration must retain at most one-third of the
// heap used to register the full declarations. A fresh subprocess isolates
// the readings from process-wide caches populated by other tests. The
// cold path has a separate bound because it owns additional declarations.
// The project-class capacity test checks spare registration slots directly.
func TestPassiveStandardRegistrationRetainsLessHeap(t *testing.T) {
	if os.Getenv(passiveHeapChildEnv) == "" {
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(exe, "-test.run=^TestPassiveStandardRegistrationRetainsLessHeap$", "-test.v")
		cmd.Env = append(os.Environ(), passiveHeapChildEnv+"=1")
		out, err := cmd.CombinedOutput()
		t.Logf("%s", out)
		if err != nil {
			t.Fatalf("fresh-process measurement failed: %v", err)
		}
		return
	}
	measurePassiveStandardHeap(t)
}

func measurePassiveStandardHeap(t *testing.T) {
	storage.EnableStandardCatalogRelease()
	// Build shared templates and indexes before either reading so both arms
	// measure the registration itself.
	passiveStandardRuntimeClasses(nil, nil)
	vm.PrewarmPlatformIndexes()
	retained := func(build func() []vm.Class) uint64 {
		// Measure the declarations and their registration into an empty VM.
		machine := vm.New(nil)
		var before, after runtime.MemStats
		runtime.GC()
		debug.FreeOSMemory()
		runtime.ReadMemStats(&before)
		classes := build()
		if err := registerBaseRuntime(machine, nil, classes, nil); err != nil {
			t.Fatal(err)
		}
		machine.FreezeClassLookup()
		runtime.GC()
		debug.FreeOSMemory()
		runtime.ReadMemStats(&after)
		runtime.KeepAlive(machine)
		runtime.KeepAlive(classes)
		if after.HeapAlloc < before.HeapAlloc {
			return 0
		}
		return after.HeapAlloc - before.HeapAlloc
	}
	full := retained(func() []vm.Class { return freshPassiveStandardRuntimeClasses(nil, nil) })
	runner := retained(func() []vm.Class { return passiveStandardRuntimeClasses(nil, nil) })
	cold := retained(func() []vm.Class { return (*runtimeBuildWork)(nil).ownedPassiveStandardRuntimeClasses(nil, nil) })
	t.Logf("retained heap: eager %d B (%.2f MiB), cached %d B (%.2f MiB), cold %d B (%.2f MiB)",
		full, float64(full)/(1<<20), runner, float64(runner)/(1<<20), cold, float64(cold)/(1<<20))
	if full < passiveHeapFullFloor {
		t.Fatalf("full registration retains %d bytes; the measurement is not seeing the passive classes", full)
	}
	if runner > full/3 {
		t.Fatalf("runner registration retains %d bytes, more than a third of full registration (%d)", runner, full)
	}
	if cold > full*2/5 {
		t.Fatalf("cold registration retains %d bytes, more than 40%% of full registration (%d)", cold, full)
	}
}

func BenchmarkPassiveStandardRegistration(b *testing.B) {
	storage.EnableStandardCatalogRelease()
	passiveStandardRuntimeClasses(nil, nil)
	vm.PrewarmPlatformIndexes()
	b.ReportAllocs()
	for b.Loop() {
		machine := vm.New(nil)
		if err := registerBaseRuntime(machine, nil, passiveStandardRuntimeClasses(nil, nil), nil); err != nil {
			b.Fatal(err)
		}
		machine.FreezeClassLookup()
	}
}
