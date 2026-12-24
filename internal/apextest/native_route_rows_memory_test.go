package apextest

import (
	"path/filepath"
	"runtime"
	"testing"
)

// A capture has hundreds of anonymous rows. The machine of each holds an org,
// so it must not outlive its row.
func TestRouteRowsReleaseTheirMachines(t *testing.T) {
	f := newRouteRowsFixture(t, filepath.Join("testdata", "conformance", "business_hours_writes"), "62.0")
	held := func() uint64 {
		var stats runtime.MemStats
		runtime.GC()
		runtime.GC()
		runtime.ReadMemStats(&stats)
		return stats.HeapAlloc >> 20
	}
	row := func() {
		if compiled, outcome := f.anonymous("anon_access.apex"); outcome == "" {
			t.Fatalf("the row has no answer (compiled: %v)", compiled)
		}
	}
	row() // builds the shared runner
	row()
	before := held()
	const rows = 20
	for range rows {
		row()
	}
	after := held()
	t.Logf("heap after %d more rows: %d MB, before %d MB", rows, after, before)
	if after > before+rows {
		t.Fatalf("%d rows keep %d MB", rows, after-before)
	}
	runtime.KeepAlive(f)
}
