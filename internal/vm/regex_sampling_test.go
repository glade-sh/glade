package vm

import (
	"strings"
	"testing"
)

// NATIVE regex_anonymous/org.tsv:2-5. Replacing an Integer with the
// reading leaves the next sample unchanged.
func TestAnonymousRegexRepeatedSamples(t *testing.T) {
	for _, decl := range []string{
		"Pattern p=Pattern.compile('a');",
		"Matcher m=Pattern.compile('a').matcher('abc');",
		"List<Object> held=new List<Object>{Pattern.compile('a')};",
	} {
		for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
			program, err := CompileAnonymousWithOptions(decl+`
				Integer a=0,b=0;
				a=Limits.getHeapSize();
				b=Limits.getHeapSize();
				System.assertEquals(a,b);
			`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			m := New(nil)
			m.SetLimitMode(LimitModeStrict)
			if _, err := m.Execute(program); err != nil {
				t.Errorf("%s %s %v", api, decl, err)
			}
		}
	}
}

// A completed static call leaves no delegate to walk on subsequent samples.
func TestRegexCallKeepsIncrementalSamples(t *testing.T) {
	m := New(nil)
	m.SetLimitMode(LimitModeStrict)
	m.heapWindow = true
	m.testExecutionEntry = &testExecutionEntry{heapClass: "Sample", className: "Sample"}
	m.currentMethod = Method{ClassName: "Sample", APIVersion: "68.0"}
	m.loadHeapLibraryCall("Pattern.matches")
	values := List()
	m.Globals["values"] = values
	for i := range 64 {
		if _, handled, err := m.callListValueMember("values", m.Globals["values"], "add", []Value{Int(int64(i))}, &Result{}); err != nil || !handled {
			t.Fatalf("adding to list: handled=%t, err=%v", handled, err)
		}
		m.limitValue("getHeapSize")
	}
	if got := len(m.Globals["values"].Coll.GetList()); got != 64 {
		t.Fatalf("list length %d", got)
	}
	if m.heapAccount == nil || m.hb.probeWalks || m.heapAccountReads < 16 {
		t.Fatalf("growing list used %d incremental reads, walk=%t", m.heapAccountReads, m.hb.probeWalks)
	}
}

// A matcher can keep the same string as a local. Removing either alias
// should release only the bytes no longer reachable through Apex.
func TestRegexHeapDelegateAliases(t *testing.T) {
	m := New(nil)
	m.heapWindow = true
	m.anonymousEntry = true
	m.anonymousHeap.source = "Integer sample=Limits.getHeapSize();"
	m.currentMethod = Method{APIVersion: "68.0"}
	m.loadHeapLibraryCall("Pattern.compile")
	m.loadHeapLibrary("matcher")
	text := String("shared regex text")
	p, err := patternCompile([]Value{text})
	if err != nil {
		t.Fatal(err)
	}
	match, _, _, ok, err := callPatternMember(p, "matcher", []Value{text})
	if err != nil || !ok {
		t.Fatalf("matcher: %v", err)
	}
	matcherSaveMatch(match, []int{0, len(text.Text)})
	m.Globals["p"] = p
	m.Globals["held"] = List(p, match, match)
	m.Globals["s"] = text
	m.limits.heapSampleCount = 1
	for _, drop := range []string{"", "p", "s", "held"} {
		delete(m.Globals, drop)
		want, _ := m.sampleHeapSizeFromRoots(nil, false)
		if got := m.readHeapSize(nil); got != want {
			t.Errorf("after dropping %q: got %d, walked %d", drop, got, want)
		}
		if m.heapAccount == nil || m.hb.probeWalks {
			t.Errorf("after dropping %q: incremental samples disabled", drop)
		}
	}
}

func retainedPatternHeap(t testing.TB, count int) (*VM, int) {
	t.Helper()
	m := New(nil)
	m.heapWindow = true
	m.currentMethod = Method{ClassName: "Reader", IsStatic: true, APIVersion: "68.0"}
	m.testExecutionEntry = &testExecutionEntry{heapClass: "Reader", className: "Reader"}
	m.loadHeapLibraryCall("Pattern.compile")
	held := make([]Value, count)
	for i := range held {
		p, err := patternCompile([]Value{String(strings.Clone("a"))})
		if err != nil {
			t.Fatal(err)
		}
		held[i] = p
	}
	m.Globals["held"] = List(held...)
	m.limits.heapSampleCount = 1
	want, _ := m.sampleHeapSizeFromRoots(nil, false)
	if got := m.readHeapSize(nil); got != want || m.heapAccount == nil {
		t.Fatalf("initial account %d, walk %d, incremental %t", got, want, m.heapAccount != nil)
	}
	return m, want
}

func TestRetainedPatternSampleAllocations(t *testing.T) {
	allocations := func(count int) float64 {
		m, want := retainedPatternHeap(t, count)
		return testing.AllocsPerRun(20, func() {
			if got := m.readHeapSize(nil); got != want {
				t.Fatalf("sample %d, walk %d", got, want)
			}
		})
	}
	small, large := allocations(1), allocations(2000)
	t.Logf("allocations per reading with 1 and 2000 patterns: %.0f and %.0f", small, large)
	if large > small+2 {
		t.Fatalf("unchanged pattern list grew from %.0f to %.0f allocations per reading", small, large)
	}
}

func BenchmarkRetainedPatternSample(b *testing.B) {
	m, want := retainedPatternHeap(b, 2000)
	b.ReportAllocs()
	for b.Loop() {
		if got := m.readHeapSize(nil); got != want {
			b.Fatalf("sample %d, walk %d", got, want)
		}
	}
}

// Replacing one shared input with another can change the delegate cost
// without changing the number of roots or the size of the account.
func TestRegexSampleRebindsSharedInputs(t *testing.T) {
	m, _ := retainedPatternHeap(t, 2)
	input := m.Globals["held"].Coll.GetList()[0].Fields["source"]
	other := String(strings.Clone(input.Text))
	m.Globals["alias"] = input
	m.Globals["other"] = other
	m.Globals["values"] = List(other)
	check := func(step string) {
		t.Helper()
		want, _ := m.sampleHeapSizeFromRoots(nil, false)
		for range 2 {
			if got := m.readHeapSize(nil); got != want {
				t.Fatalf("%s: sample %d, walk %d", step, got, want)
			}
		}
	}
	check("local alias")
	m.Globals["alias"] = other
	check("local rebound")
	for _, value := range []Value{input, other} {
		if _, ok, err := m.callListValueMember("values", m.Globals["values"], "set", []Value{Int(0), value}, &Result{}); !ok || err != nil {
			t.Fatalf("list set: %v", err)
		}
		check("list entry replaced")
	}
}
