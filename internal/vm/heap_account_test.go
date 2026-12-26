package vm

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestHeapAccountReleasesLastReachableEdge(t *testing.T) {
	m := New(nil)
	m.heapWindow = true
	payload := String(strings.Repeat("x", 2048))
	row, children := Object("Record"), Map()
	row.Fields["child"] = children
	children.Coll.GetMap()["string:cycle"] = row
	children.Coll.GetMap()["string:payload"] = payload
	m.Globals["row"] = row
	m.Globals["another"] = row
	m.Globals["prefix"] = String(payload.Text[:5])
	initial, _ := m.accountedHeap()
	check := func(step string) {
		t.Helper()
		a, fresh := m.accountedHeap()
		if a == nil || a != initial || fresh {
			t.Fatalf("%s lost the accounting window", step)
		}
		wantSample, _ := m.sampleHeapSizeFromRoots(nil, false)
		if a.sampled != wantSample || a.checked != m.currentHeapSizeFullWalk() {
			t.Fatalf("%s: sample %d want %d, check %d want %d", step, a.sampled, wantSample, a.checked, m.currentHeapSizeFullWalk())
		}
	}
	check("two roots of a cycle")
	delete(m.Globals, "row")
	check("one root")
	m.setGraphFieldValue(&row, "other", payload)
	check("shared string")
	m.setHeapMapEntry(children, "string:payload", String(strings.Clone(payload.Text)))
	check("distinct string of equal contents")
	delete(m.Globals, "another")
	check("unreachable cycle")
	if initial.checked != 5 || len(initial.nodes) != 1 {
		t.Fatalf("only the prefix should remain: %d bytes, %d allocations", initial.checked, len(initial.nodes))
	}
}

func TestHeapAccountMutationSamplesMatchWalk(t *testing.T) {
	for name, source := range map[string]string{
		"collection and field writes": `
String text = 'x'.repeat(1200);
List<String> l = new List<String>{text};
List<String> alias = l;
Map<String,List<String>> m = new Map<String,List<String>>();
Set<String> s = new Set<String>();
Account a = new Account(Name='r');
Integer h0 = Limits.getHeapSize();
m.put('a', alias); s.add(text); a.Description = text;
Integer h1 = Limits.getHeapSize();
m.put('b', l); s.add(text); alias.add(0, text);
Integer h2 = Limits.getHeapSize();
l[1] = 'b'; a.put('Description', 'b'); s.remove(text);
Integer h3 = Limits.getHeapSize();
l.remove(0); l.addAll(new List<String>{text, text}); m.remove('a');
Integer h4 = Limits.getHeapSize();
s.addAll(l); s.retainAll(new Set<String>{text}); a.clear();
Integer h5 = Limits.getHeapSize();
l.clear(); s.clear(); m.clear();
Integer h6 = Limits.getHeapSize();`,
		"writer spans": `
XmlStreamWriter writer = new XmlStreamWriter();
writer.writeStartElement(null,'r',null);
Integer h0 = Limits.getHeapSize();
writer.writeCharacters('x'.repeat(1400));
String prefix = writer.getXmlString();
Integer h1 = Limits.getHeapSize();
writer.writeEndElement();
Integer h2 = Limits.getHeapSize();
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartArray(); gen.writeString(prefix);
Integer h3 = Limits.getHeapSize();
gen.writeString(prefix); gen.writeEndArray();
Integer h4 = Limits.getHeapSize();`,
	} {
		t.Run(name, func(t *testing.T) {
			walk := runStrictHeapCase(t, source, 0, nil, true)
			got := runStrictHeapCase(t, source, 0, nil, false)
			if walk.err != "" || got.err != "" || got.heap != walk.heap {
				t.Fatalf("accounted %d (%s), walk %d (%s)", got.heap, got.err, walk.heap, walk.err)
			}
			for local, want := range walk.scalars {
				if strings.HasPrefix(local, "h") && got.scalars[local] != want {
					t.Errorf("sample %s = %s, walk %s", local, got.scalars[local], want)
				}
			}
		})
	}
}

// Explicit caps must throw on the allocating statement, including when two
// list slots retain the same string. Native defaults have separately captured
// reported and enforcement thresholds.
func TestStrictHeapExplicitFirstCrossing(t *testing.T) {
	program, err := CompileAnonymous(`
List<String> held = new List<String>();
held.add(payload);
held.add(payload);
Boolean after = true;`)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		cap   int
		async bool
	}{{6_000_000, false}, {12_000_000, true}} {
		t.Run(fmt.Sprint(tc.cap), func(t *testing.T) {
			m := New(nil)
			m.SetLimitMode(LimitModeStrict)
			caps := defaultLimitCaps()
			caps.HeapSize = tc.cap
			m.SetLimitCaps(caps)
			m.Globals["payload"] = String(strings.Repeat("p", tc.cap-heapHandleSize-heapSlotSize))
			run := func() (Value, error) {
				_, err := m.Execute(program)
				return Null, err
			}
			var runErr error
			if tc.async {
				_, runErr = m.withAsyncLimitWindow(run)
			} else {
				_, runErr = run()
			}
			var fault *RuntimeError
			if !errors.As(runErr, &fault) || fault.Message != fmt.Sprintf("Too many heapSize: %d out of %d", tc.cap+heapSlotSize, tc.cap) ||
				len(m.Globals["held"].Coll.GetList()) != 2 || m.Globals["after"].Kind != "" {
				t.Fatalf("first crossing: %v, retained slots %d", runErr, len(m.Globals["held"].Coll.GetList()))
			}
		})
	}
}

func TestHeapAccountSplitAndOverlappingViews(t *testing.T) {
	left, right := Map(), Map()
	left.Coll.GetMap()["integer:1"] = Int(2)
	right.SetMap(left.Coll.GetMap())
	items := []Value{Int(1), Int(2), Int(3)}
	first := List(items[:2]...)
	second := List(items[1:]...)
	split := List(String("a different allocation"))
	split.Ref = first.Ref
	for name, values := range map[string]Value{
		"two identities one map": List(left, right),
		"overlapping list slots": List(first, second),
		"one identity two lists": List(first, split),
	} {
		t.Run(name, func(t *testing.T) {
			m := New(nil)
			m.heapWindow = true
			m.Globals["values"] = values
			if a, _ := m.accountedHeap(); a != nil {
				t.Fatal("admitted incompatible mutable views")
			}
			want, _ := m.sampleHeapSizeFromRoots(nil, false)
			if got := m.sampleHeapSize(); got != want {
				t.Fatalf("sample %d, walk %d", got, want)
			}
		})
	}
}

func TestHeapAccountWriteThroughUnboundView(t *testing.T) {
	items := []Value{Int(1), Int(2)}
	active := List(items...)
	view := List(items[:0]...)
	m := New(nil)
	m.heapWindow = true
	m.Globals["active"] = active
	if a, _ := m.accountedHeap(); a == nil {
		t.Fatal("could not account for the active list")
	}
	finish := m.observeHeapSliceWrite(view)
	view.SetList(append(view.Coll.GetList(), String("new text from another view")))
	want, _ := m.sampleHeapSizeFromRoots(nil, false)
	if got := m.sampleHeapSize(); got != want {
		t.Fatalf("sample before receiver writeback = %d, want %d", got, want)
	}
	finish(view.Coll.GetList())
	if m.heapAccount != nil {
		t.Fatal("the append through the empty view overwrote an accounted slot")
	}
	a, _ := m.accountedHeap()
	if a == nil || a.checked != m.currentHeapSizeFullWalk() {
		t.Fatal("updated slot is missing from the heap")
	}
}

func TestStrictHeapSamplesWhileLogging(t *testing.T) {
	program, err := CompileAnonymous(growingSharedCollectionsSource(128, "System.debug(Limits.getHeapSize());"))
	if err != nil {
		t.Fatal(err)
	}
	m := New(nil)
	m.SetLimitMode(LimitModeStrict)
	result, err := m.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(result.Debug); got != 128 {
		t.Fatalf("got %d logged heap samples, want 128", got)
	}
	if walked := m.HeapChecksWalkedForTest(); walked > 8 {
		t.Fatalf("logging scalar samples took %d full statement walks", walked)
	}
}

func TestHeapAccountKeepsRecordStringCallsInWindow(t *testing.T) {
	const source = `
List<Account> rows = new List<Account>();
for (Integer i = 0; i < 64; i++) {
    rows.add(new Account(Name = '  row ' + i + '  '));
}
for (Account row : rows) {
    row.Name = row.Name.trim();
    System.assert(row.Name.startsWith('row '));
}
Integer heap = Limits.getHeapSize();`
	walk := runStrictHeapCase(t, source, 0, nil, true)
	var machine *VM
	got := runStrictHeapCase(t, source, 0, func(_ *testing.T, vm *VM) { machine = vm }, false)
	if got.err != "" || walk.err != "" || got.heap != walk.heap || got.scalars["heap"] != walk.scalars["heap"] {
		t.Fatalf("accounted heap %d, sample %s (%s); full walk %d, sample %s (%s)",
			got.heap, got.scalars["heap"], got.err, walk.heap, walk.scalars["heap"], walk.err)
	}
	if walked := machine.HeapChecksWalkedForTest(); walked >= 64 {
		t.Fatalf("64 row writes took %d full heap walks", walked)
	}
}

// A graph discarded before it prices enough reads costs more than the walks
// it replaced. Statements that leave the frame every iteration must stop
// rebuilding it, and a loop that keeps it must still take the deltas.
func TestHeapAccountRebuildBackoff(t *testing.T) {
	keepExactHeapChecks(t)
	const discarded = `
Account a = new Account(Name = 'x');
List<Account> rows = new List<Account>{a};
List<String> names = new List<String>();
for (Integer i = 0; i < 200; i++) {
    names.add(rows[0].Name);
    names.add(a.Name.toUpperCase());
}
Integer h = Limits.getHeapSize();`
	walk := runStrictHeapCase(t, discarded, 0, nil, true)
	previous := heapStatementPlansOff
	heapStatementPlansOff = false
	defer func() { heapStatementPlansOff = previous }()
	run := func(source string) *VM {
		t.Helper()
		program, err := CompileAnonymous(source)
		if err != nil {
			t.Fatal(err)
		}
		m := New(nil)
		m.SetLimitMode(LimitModeStrict)
		if _, err := m.Execute(program); err != nil {
			t.Fatal(err)
		}
		return m
	}
	m := run(discarded)
	h := m.Globals["h"]
	if sample := fmt.Sprintf("%s:%d:%s:%v:%v", h.Kind, h.Int, h.Text, h.Decimal, h.Bool); m.limits.HeapSize != walk.heap || sample != walk.scalars["h"] {
		t.Fatalf("heap %d, sample %s; walk %d, %s", m.limits.HeapSize, sample, walk.heap, walk.scalars["h"])
	}
	if m.heapAccountIdle < heapAccountIdleLimit+3 {
		t.Fatalf("%d consecutive discarded graphs; rebuilds were not held back", m.heapAccountIdle)
	}
	if m = run(growingSharedCollectionsSource(64, "heap = Limits.getHeapSize();")); m.heapAccountIdle != 0 || m.heapAccountHold != 0 {
		t.Fatalf("retained graph was held back: idle %d, hold %d", m.heapAccountIdle, m.heapAccountHold)
	}
}
