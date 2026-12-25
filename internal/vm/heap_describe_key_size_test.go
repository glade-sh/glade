package vm

import (
	"fmt"
	"testing"
)

// A program that holds the global describe pays for its key texts at every heap
// reading. They are worked out once while nobody writes to the map, with and
// without a namespace, and a written copy is priced as it is.
func TestGlobalDescribeKeySizeIsKeptUntilAWrite(t *testing.T) {
	for _, namespaced := range []bool{false, true} {
		t.Run(fmt.Sprintf("namespaced=%t", namespaced), func(t *testing.T) {
			base, template := describeSharePrimedBaseFor(t, namespaced)
			machine := describeShareClone(base, template)
			if namespaced != (machine.Org.Namespace != "") {
				t.Fatalf("org namespace %q", machine.Org.Namespace)
			}
			held, err := machine.coerceAssignable("Map<String,Schema.SObjectType>", machine.globalDescribeMapValue())
			if err != nil {
				t.Fatal(err)
			}
			if len(held.Map) < 100 || !isGlobalDescribeMap(held) || !held.mapBackingShared {
				t.Fatalf("not a held global describe: %d entries, shared %t", len(held.Map), held.mapBackingShared)
			}
			full := func(value Value) int {
				size := 0
				for _, key := range machine.describeMapKeys(value) {
					size += heapDescribeMapSlotSize + len(key.Text)
				}
				return size
			}
			want := full(held)
			if got := machine.describeMapKeySize(held); got != want {
				t.Fatalf("first reading %d bytes, want %d", got, want)
			}
			if allocs := testing.AllocsPerRun(20, func() {
				if got := machine.describeMapKeySize(held); got != want {
					t.Errorf("repeated reading %d bytes, want %d", got, want)
				}
			}); allocs != 0 {
				t.Errorf("a repeated reading allocates %.0f times", allocs)
			}

			written := held
			machine.prepareSharedMapMutation(&written)
			key := mapKey(String("account"))
			if _, ok := written.Map[key]; !ok {
				t.Fatal("no Account in the global describe")
			}
			delete(written.Map, key)
			if got, want := machine.describeMapKeySize(written), full(written); got != want {
				t.Errorf("written copy %d bytes, want %d", got, want)
			}
			if got := machine.describeMapKeySize(held); got != want {
				t.Errorf("held map after a write to its copy %d bytes, want %d", got, want)
			}

			renamed := held
			renamed.MapKeys = map[string]Value{}
			for raw := range held.Map {
				renamed.MapKeys[raw] = String("one")
			}
			if got, want := machine.describeMapKeySize(renamed), heapDescribeMapSlotSize+len("one"); got != want {
				t.Errorf("the same entries under one key text %d bytes, want %d", got, want)
			}
		})
	}
}
