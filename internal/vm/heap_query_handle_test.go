package vm

import (
	"strings"
	"testing"
)

// Retaining the reader for later pages must not grow the Apex handle.
func TestHeapQueryHandleReaderState(t *testing.T) {
	for _, typ := range []string{"Database.Cursor", "Database.QueryLocator"} {
		t.Run(typ, func(t *testing.T) {
			m := New(nil)
			m.heapWindow = true
			handle := Object(typ)
			handle.Fields["Query"] = String("SELECT Id FROM Contact")
			handle.Fields["__queryObject"] = String("Contact")
			handle.Fields["Records"] = List()
			want := approxValueSize(handle)

			handle.Fields["__queryReader"] = String(strings.Repeat("r", 18))
			handle.Fields["__queryExempt"] = Bool(false)
			handle.Fields["__querySharing"] = Bool(true)
			handle.Fields["__queryUserMode"] = Bool(false)
			if typ == "Database.QueryLocator" {
				handle.Fields["__queryChildAPI"] = String("62.0")
			}
			m.Globals["handle"] = handle
			m.Globals["alias"] = handle
			if got := m.currentHeapSizeFullWalk(); got != want {
				t.Errorf("heap check = %d, want %d", got, want)
			}
			if got, _ := m.sampleHeapSizeFromRoots(nil, false); got != want {
				t.Errorf("heap sample = %d, want %d", got, want)
			}
			a, _ := m.accountedHeap()
			if a == nil {
				t.Fatal("missing heap account")
			}
			if a.checked != want || a.sampled != want {
				t.Errorf("incremental check = %d, sample = %d, want %d", a.checked, a.sampled, want)
			}
		})
	}
}
