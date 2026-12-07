package vm

import (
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

func TestHeapFrozenStaticRootsDivergentAliases(t *testing.T) {
	machine := New(nil)
	owner := Class{Name: "Holder", Namespace: "pkg", StaticFields: map[string]Field{
		"Text": {Static: true, Value: String("short")},
	}}
	if err := machine.RegisterClass(owner); err != nil {
		t.Fatal(err)
	}
	qualified := machine.Classes["pkg.Holder"]
	short := machine.Classes["Holder"]
	short.StaticFields = map[string]Field{"Text": {Static: true, Value: String("longer")}}
	machine.Classes["Holder"] = short
	machine.FreezeClassLookup()

	sample, ok := machine.limitValue("getHeapSize")
	if !ok {
		t.Fatal("missing getHeapSize")
	}
	frozen := machine.frozenClassLookup
	if frozen.heapStaticRootsOK || frozen.heapStaticRoots != nil {
		t.Fatal("published shared roots for distinct static field maps of one owner")
	}
	// Map iteration may encounter either alias first. The private fallback
	// must retain exactly one map and charge its payload once.
	roots := machine.heapStaticRootMaps()
	if len(roots) != 1 || !(sameMap(roots[0], short.StaticFields) || sameMap(roots[0], qualified.StaticFields)) {
		t.Fatalf("private heap roots = %v, want one of the two alias maps", roots)
	}
	if want := len(roots[0]["Text"].Value.Text); sample.Kind != ValueInt || sample.Int != int64(want) {
		t.Fatalf("getHeapSize() = %v, selected alias retains %d bytes", sample, want)
	}
}
