package vm

import (
	"reflect"
	"testing"
)

// BenchmarkNamedGlobalDescribeGet measures 1000 getGlobalDescribe().get(...)
// calls made by named code, where the reference objects extend the base map.
func BenchmarkNamedGlobalDescribeGet(b *testing.B) {
	machine := describeShareUnprimedFor(false)
	if err := machine.RegisterClass(Class{Name: "NamedDescribeCaller"}); err != nil {
		b.Fatal(err)
	}
	machine.currentClass = "NamedDescribeCaller"
	probe := machine.globalDescribeMapValue()
	if _, ok := probe.Coll.GetMap()[mapKey(String("fieldservicemobileextension"))]; !ok {
		b.Skip("named reference objects are not exposed")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for range 1000 {
			view := machine.globalDescribeMapValue()
			if _, ok := view.Coll.GetMap()[mapKey(String("account"))]; !ok {
				b.Fatal("missing account")
			}
		}
	}
}

func TestNamedGlobalDescribeExtensionTracksBaseWrites(t *testing.T) {
	machine := describeShareUnprimedFor(false)
	if err := machine.RegisterClass(Class{Name: "NamedDescribeCaller"}); err != nil {
		t.Fatal(err)
	}
	machine.currentClass = "NamedDescribeCaller"
	fsme := mapKey(String("fieldservicemobileextension"))
	first := machine.globalDescribeMapValue()
	if _, ok := first.Coll.GetMap()[fsme]; !ok {
		t.Fatal("named view lost the reference object")
	}
	// A raw write to the base map is visible in the next named view.
	size := len(machine.globalDescribeMapValue().Coll.GetMap())
	if _, _, err := machine.callValueMember("", machine.schemaGlobalDescribe(), "put", []Value{String("private"), sObjectTypeToken("Account")}, &Result{}); err != nil {
		t.Fatal(err)
	}
	after := machine.globalDescribeMapValue()
	if len(after.Coll.GetMap()) != size+1 || len(after.Coll.GetMapKeys()) != size+1 {
		t.Fatal("named view is stale after a base write")
	}
	machine.currentClass = ""
	if _, ok := machine.globalDescribeMapValue().Coll.GetMap()[fsme]; ok {
		t.Fatal("anonymous view exposes the reference object")
	}
}

// A same-size overwrite keeps the base map length, so only the backing map
// identity can invalidate the memo. The next named view must show the new value.
func TestNamedGlobalDescribeExtensionTracksSameSizeOverwrite(t *testing.T) {
	machine := describeShareUnprimedFor(false)
	if err := machine.RegisterClass(Class{Name: "NamedDescribeCaller"}); err != nil {
		t.Fatal(err)
	}
	machine.currentClass = "NamedDescribeCaller"
	account := mapKey(String("account"))
	first := machine.globalDescribeMapValue()
	before, ok := first.Coll.GetMap()[account]
	if !ok {
		t.Fatal("named view lost account")
	}
	size := len(first.Coll.GetMap())
	replacement := sObjectTypeToken("Contact")
	if valuesEqualForMemoTest(before, replacement) {
		t.Fatal("replacement must differ from the original entry")
	}
	if _, _, err := machine.callValueMember("", machine.schemaGlobalDescribe(), "put", []Value{String("account"), replacement}, &Result{}); err != nil {
		t.Fatal(err)
	}
	after := machine.globalDescribeMapValue()
	if len(after.Coll.GetMap()) != size {
		t.Fatalf("overwrite changed the size: %d -> %d", size, len(after.Coll.GetMap()))
	}
	got := after.Coll.GetMap()[account]
	if !valuesEqualForMemoTest(got, replacement) {
		t.Fatalf("named view is stale after a same-size overwrite: got %#v", got)
	}
	if _, ok := after.Coll.GetMap()[mapKey(String("fieldservicemobileextension"))]; !ok {
		t.Fatal("named view lost the reference object")
	}
}

func valuesEqualForMemoTest(a, b Value) bool { return reflect.DeepEqual(a, b) }
