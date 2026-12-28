package vm

import "testing"

// Using a platform class once must not send every later reading through the
// whole heap. Only a class whose objects have a price of their own does, and
// both ways give the figure of the full walk.
func TestLoadedClassKeepsIncrementalSamples(t *testing.T) {
	for _, tc := range []struct {
		callee      string
		incremental bool
	}{
		{"UserInfo.getUserId", true},
		{"Pattern.matches", true},
		{"Type.forName", true},
		{"", false}, // a loaded JSONParser
	} {
		m := New(nil)
		m.SetTraceEnabled(false)
		m.SetLimitMode(LimitModeStrict)
		m.heapWindow, m.heapMaySample = true, true
		m.testExecutionEntry = &testExecutionEntry{heapClass: "Sample", className: "Sample"}
		m.currentMethod = Method{ClassName: "Sample", APIVersion: "68.0"}
		if tc.callee != "" {
			m.loadHeapLibraryCall(tc.callee)
		} else {
			m.sampleLoad("JSONParser")
		}
		m.Globals["values"] = List()
		for i := range 64 {
			if _, handled, err := m.callListValueMember("values", m.Globals["values"], "add", []Value{Int(int64(i))}, &Result{}); err != nil || !handled {
				t.Fatalf("adding to list: handled=%t, err=%v", handled, err)
			}
			want, _ := m.sampleHeapSizeFromRoots(nil, false)
			if got := m.readHeapSize(nil); got != want {
				t.Fatalf("%q step %d: reading %d, walk %d", tc.callee, i, got, want)
			}
			m.limitValue("getHeapSize")
		}
		if got := m.heapAccountReads >= 16 && !m.hb.probeWalks; got != tc.incremental {
			t.Errorf("%q: %d incremental reads, walk=%t", tc.callee, m.heapAccountReads, m.hb.probeWalks)
		}
	}
}

// NATIVE regex_heap/org.tsv:2-9: beside the Integer of the reading the first
// Pattern costs 46 bytes in a test and 40 in a job, whose execute was an
// instance call before.
func TestFirstPatternSharesTheInstanceCall(t *testing.T) {
	for _, called := range []bool{false, true} {
		m := savedHeapReaderVM()
		m.testExecutionEntry.heapInstanceCalled = called
		before, _ := m.sampleHeapSizeFromRoots(nil, false)
		m.loadHeapLibraryCall("Pattern.compile")
		p, err := patternCompile([]Value{String("a")})
		if err != nil {
			t.Fatal(err)
		}
		m.observeHeapResult(p)
		m.Globals["p"] = p
		want := 46
		if called {
			want = 40
		}
		if after, _ := m.sampleHeapSizeFromRoots(nil, false); after-before != want {
			t.Errorf("after an instance call %t: %d bytes, want %d", called, after-before, want)
		}
	}
}
