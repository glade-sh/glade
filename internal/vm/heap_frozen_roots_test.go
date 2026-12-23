package vm

import (
	"fmt"
	"maps"
	"strings"
	"testing"
)

func TestHeapFrozenStaticRootsMatchFullWalkAtEveryStatement(t *testing.T) {
	previous := heapVerifyAgainstFullWalk
	heapVerifyAgainstFullWalk = true
	t.Cleanup(func() { heapVerifyAgainstFullWalk = previous })

	base := New(nil)
	if err := base.RegisterClass(Class{Name: "HeapFrozenHolder", StaticFields: map[string]Field{
		"Text":  {Name: "Text", Static: true, Type: "String", Value: String(strings.Repeat("s", 2048))},
		"Items": {Name: "Items", Static: true, Type: "List<String>", Value: List(String("seed"))},
	}}); err != nil {
		t.Fatal(err)
	}
	base.FreezeClassLookup()

	// Verify both the root generation and a generation published after
	// registering a class on a frozen clone.
	layer := base.CloneRuntimeFrozenShared(nil)
	if err := layer.RegisterClass(Class{Name: "HeapFrozenMore", StaticFields: map[string]Field{
		"Number": {Name: "Number", Static: true, Type: "Integer", Value: Int(1)},
	}}); err != nil {
		t.Fatal(err)
	}
	layer.FreezeClassLookup()
	if layer.frozenClassLookup.base == nil {
		t.Fatal("registration did not create a layered frozen generation")
	}

	program, err := CompileAnonymous(`
Integer before = Limits.getHeapSize();
String payload = 'x'.repeat(4096);
HeapFrozenHolder.Text = payload;
Integer afterText = Limits.getHeapSize();
HeapFrozenHolder.Items = new List<String>{payload, payload.substring(0, 1024)};
Integer afterList = Limits.getHeapSize();
HeapFrozenHolder.Items.add('y'.repeat(2048));
Map<String, List<String>> retained = new Map<String, List<String>>{'items' => HeapFrozenHolder.Items};
Integer afterAppend = Limits.getHeapSize();
HeapFrozenHolder.Text = null;
HeapFrozenHolder.Items = new List<String>();
Integer afterClear = Limits.getHeapSize();
`)
	if err != nil {
		t.Fatal(err)
	}
	for _, generation := range []struct {
		name string
		base *VM
	}{{"root", base}, {"layer", layer}} {
		t.Run(generation.name, func(t *testing.T) {
			first := generation.base.CloneRuntimeFrozenShared(nil)
			sibling := generation.base.CloneRuntimeFrozenShared(nil)
			before := assertHeapMatchesFullWalk(t, sibling, "sibling before writes")
			if !sameSlice(first.heapStaticRootMaps(), sibling.heapStaticRootMaps()) {
				t.Fatal("frozen siblings did not share the root list")
			}

			first.SetLimitMode(LimitModeStrict)
			if _, err := first.Execute(program); err != nil {
				t.Fatal(err)
			}
			if checks := first.heapVerified; checks < 12 || checks > heapVerifyFullBudget {
				t.Fatalf("verified %d heap checks, want every statement within the full-walk budget", checks)
			}
			if sameSlice(first.heapStaticRootMaps(), sibling.heapStaticRootMaps()) {
				t.Fatal("static write kept the shared root list")
			}
			assertHeapMatchesFullWalk(t, first, "after writes")
			if after := assertHeapMatchesFullWalk(t, sibling, "sibling after writes"); after != before {
				t.Fatalf("writes changed sibling heap from %d to %d", before, after)
			}

			detached := first.CloneRuntimeFrozenShared(nil)
			eager := generation.base.CloneRuntime(nil)
			for _, isolated := range []*VM{detached, eager.CloneRuntimeFrozenShared(nil)} {
				if sameSlice(isolated.heapStaticRootMaps(), sibling.heapStaticRootMaps()) {
					t.Fatal("clone of a different class map reused the frozen roots")
				}
				assertHeapMatchesFullWalk(t, isolated, "clone of a different class map")
			}
		})
	}
}

// The first static write of a class gives the VM its own StaticFields map. A
// test does that for each class it initializes, so the root list follows the
// writes instead of being collected from every class again.
func TestHeapFrozenStaticRootsFollowFirstStaticWrites(t *testing.T) {
	base := New(nil)
	for _, name := range []string{"RootsOne", "RootsTwo", "RootsThree"} {
		if err := base.RegisterClass(Class{Name: name, StaticFields: map[string]Field{
			"Text": {Name: "Text", Static: true, Type: "String", Value: String("before")},
		}}); err != nil {
			t.Fatal(err)
		}
	}
	base.FreezeClassLookup()
	machine, sibling := base.CloneRuntimeFrozenShared(nil), base.CloneRuntimeFrozenShared(nil)
	shared := sibling.heapStaticRootMaps()
	if len(shared) != 3 || !sameSlice(machine.heapStaticRootMaps(), shared) {
		t.Fatalf("%d shared roots, want 3", len(shared))
	}
	var own []map[string]Field
	for _, name := range []string{"RootsOne", "RootsTwo", "RootsThree"} {
		program, err := CompileAnonymous(name + ".Text = 'written by one virtual machine';")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
		roots := machine.heapStaticRootMaps()
		if sameSlice(roots, shared) {
			t.Fatal("a static write kept the shared root list")
		}
		if own == nil {
			own = roots
		} else if !sameSlice(roots, own) {
			t.Fatalf("the first static write of %s collected the roots again", name)
		}
		assertHeapMatchesFullWalk(t, machine, "after a write to "+name)
	}
	if !sameSlice(sibling.heapStaticRootMaps(), shared) || shared[0]["Text"].Value.Text != "before" {
		t.Fatal("the writes reached the sibling's roots")
	}
	assertHeapMatchesFullWalk(t, sibling, "sibling")
}

func TestHeapFrozenStaticRootsDivergentAliases(t *testing.T) {
	for _, tc := range []struct{ name, text string }{
		{"different values", "longer"},
		{"equal values", "short"},
	} {
		t.Run(tc.name, func(t *testing.T) { checkDivergentHeapRoots(t, tc.text) })
	}
}

func TestHeapFrozenStaticRootsDivergentAliasesMatchStrictHeap(t *testing.T) {
	keepExactHeapChecks(t)
	machine := New(nil)
	if err := machine.RegisterClass(Class{Name: "Holder", Namespace: "pkg", StaticFields: map[string]Field{
		"Items": {Static: true, Value: List(String("left"))},
	}}); err != nil {
		t.Fatal(err)
	}

	// Either alias can win the uncached walk. Use distinct field maps with
	// equally priced values so the expected heap size is independent of map order.
	short := machine.Classes["Holder"]
	short.StaticFields = maps.Clone(short.StaticFields)
	field := short.StaticFields["Items"]
	field.Value = List(String("west"))
	short.StaticFields["Items"] = field
	machine.Classes["Holder"] = short

	machine.FreezeClassLookup()
	machine.SetLimitMode(LimitModeStrict)
	if err := machine.updateHeapLimit(); err != nil {
		t.Fatal(err)
	}
	if got, want := machine.limits.HeapSize, machine.currentHeapSizeFullWalk(); got != want {
		t.Fatalf("strict heap with divergent static aliases = %d, full walk = %d", got, want)
	}
}

func checkDivergentHeapRoots(t *testing.T, text string) {
	t.Helper()
	base := New(nil)
	holder := Class{Name: "Holder", Namespace: "pkg", StaticFields: map[string]Field{
		"Text": {Static: true, Value: String("short")},
	}}
	if err := base.RegisterClass(holder); err != nil {
		t.Fatal(err)
	}
	// A consumer can replace the exported class map entry for just one alias.
	qualified := base.Classes["pkg.Holder"]
	short := base.Classes["Holder"]
	short.StaticFields = maps.Clone(qualified.StaticFields)
	field := short.StaticFields["Text"]
	field.Value = String(text)
	short.StaticFields["Text"] = field
	base.Classes["Holder"] = short
	const passiveClassCount = 64
	passiveClasses := NewLazyClassSet(passiveClassCount)
	for i := range passiveClassCount {
		name := fmt.Sprintf("Catalog.Type%d", i)
		shell, ok := passiveClasses.Add(Class{Name: name}, func() Class {
			t.Fatal("name search built a passive class")
			return Class{}
		})
		if !ok {
			t.Fatalf("could not add %s", name)
		}
		if err := base.RegisterClass(shell); err != nil {
			t.Fatal(err)
		}
	}
	base.FreezeClassLookup()

	// Either entry can be the first visited. Only the VM-local root list
	// may keep that winner. The frozen generation must decline to publish it.
	sample, ok := base.limitValue("getHeapSize")
	roots := base.heapStaticRootMaps()
	if len(roots) != 1 || !(sameMap(roots[0], short.StaticFields) || sameMap(roots[0], qualified.StaticFields)) {
		t.Fatalf("private roots = %v, want one of the two alias maps", roots)
	}
	if want := len(roots[0]["Text"].Value.Text); !ok || sample.Kind != ValueInt || sample.Int != int64(want) {
		t.Fatalf("getHeapSize() = %v, selected alias retains %d bytes", sample, want)
	}
	if base.frozenClassLookup.heapStaticRootsOK || base.frozenClassLookup.heapStaticRoots != nil {
		t.Fatal("published shared heap roots for divergent aliases")
	}

	// A frozen clone normalizes the aliases onto one primary. Its heap walk
	// must select that map even if the parent visited the other alias first.
	clone := base.CloneRuntimeFrozenShared(nil)
	primary := clone.Classes["pkg.Holder"].StaticFields
	cloneRoots := clone.heapStaticRootMaps()
	if !sameMap(primary, clone.Classes["Holder"].StaticFields) ||
		len(cloneRoots) != 1 || !sameMap(cloneRoots[0], primary) || sameSlice(cloneRoots, roots) {
		t.Fatal("clone did not build its own roots from the normalized static fields")
	}

	allocs := testing.AllocsPerRun(5, func() {
		clone.classNameSearchCache = nil
		clone.classNameSearchEntries()
	})
	entries := clone.classNameSearchEntries()
	if len(entries) != passiveClassCount+2 {
		t.Fatalf("indexed %d names, want %d including both Holder aliases", len(entries), passiveClassCount+2)
	}
	for _, entry := range entries {
		if want := strings.ToLower(entry.Name); entry.Lower != want {
			t.Fatalf("folded name for %q = %q, want %q", entry.Name, entry.Lower, want)
		}
	}
	if allocs > 8 {
		t.Fatalf("frozen clone name search allocated %.0f times, want at most 8", allocs)
	}
}
