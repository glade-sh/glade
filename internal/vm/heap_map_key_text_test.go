package vm

import (
	"fmt"
	"strings"
	"testing"
)

// A text can be a map key and the value of a variable. A reading counts it
// once, also when the key comes after an earlier reading built the account.
func TestNewMapKeySharesItsTextWithAVariable(t *testing.T) {
	for _, shared := range []bool{true, false} {
		m := savedHeapReaderVM()
		m.heapWindow = true
		m.limits.heapSampleCount = 1
		name := String(strings.Clone("same-original-ladder"))
		m.Globals["name"], m.Globals["levels"] = name, Map()
		check := func(step string) {
			t.Helper()
			want, _ := m.sampleHeapSizeFromRoots(nil, false)
			if got := m.readHeapSize(nil); got != want {
				t.Errorf("shared=%t %s: reading %d, walk %d", shared, step, got, want)
			}
		}
		put := func(key Value, item bool) {
			t.Helper()
			if _, ok, err := m.callMapValueMember("levels", m.Globals["levels"], "put", []Value{key, Bool(item)}, &Result{}); !ok || err != nil {
				t.Fatalf("put: %t %v", ok, err)
			}
		}
		check("empty map")
		if m.heapAccount == nil {
			t.Fatal("no account to test")
		}
		if shared {
			put(name, true)
			check("key and variable share a text")
			continue
		}
		for i := range 40 {
			key := String(fmt.Sprintf("ladder %d", i))
			put(key, true)
			put(key, false)
			check("own text")
		}
		if m.heapAccountReads < 30 || m.hb.probeWalks {
			t.Errorf("%d incremental reads, walk=%t", m.heapAccountReads, m.hb.probeWalks)
		}
	}
}
