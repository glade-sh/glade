package vm

import (
	"strconv"
	"strings"
	"testing"
)

func heapSampleWorkload(kind string) *VM {
	machine := New(nil)
	fields := make(map[string]Field)
	for i := range 4096 {
		name := "field" + strconv.Itoa(i)
		switch kind {
		case "integer statics":
			fields[name] = Field{Static: true, Value: Int(int64(i))}
		case "string statics":
			fields[name] = Field{Static: true, Value: String("text" + strconv.Itoa(i))}
		case "string locals":
			machine.Globals[name] = String("text" + strconv.Itoa(i))
		}
	}
	machine.Classes["HeapRegistry"] = Class{Name: "HeapRegistry", StaticFields: fields}
	return machine
}

func TestHeapSamplesReuseScalarStaticsAndStringVisits(t *testing.T) {
	for _, kind := range []string{"integer statics", "string statics", "string locals"} {
		t.Run(kind, func(t *testing.T) {
			machine := heapSampleWorkload(kind)
			want := 4096 * heapIntegerSize
			if kind != "integer statics" {
				want = 0
				for i := range 4096 {
					want += len("text" + strconv.Itoa(i))
				}
			}
			var got int
			allocs := testing.AllocsPerRun(10, func() {
				got = machine.sampleHeapSize()
			})
			if got != want || allocs != 0 {
				t.Fatalf("heap sample = %d bytes, want %d, allocations = %g, want zero", got, want, allocs)
			}
		})
	}
}

func TestHeapSampleStringAliasesAcrossCachedStatics(t *testing.T) {
	machine := New(nil)
	shared := String(strings.Clone("payload"))
	distinct := String(strings.Clone(shared.Text))
	fields := map[string]Field{
		"first":  {Static: true, Value: shared},
		"second": {Static: true, Value: shared},
		"list":   {Static: true, Value: List(shared)},
	}
	class := Class{Name: "HeapRegistry", StaticFields: fields}
	machine.Classes[class.Name] = class
	machine.Globals["alias"] = shared
	check := func(want int) {
		t.Helper()
		if got := machine.sampleHeapSize(); got != want {
			t.Fatalf("heap sample = %d, want %d", got, want)
		}
	}

	one := len(shared.Text) + heapHandleSize + heapSlotSize
	check(one)
	check(one)
	fields["first"] = Field{Static: true, Value: distinct}
	machine.storeClassValue(class)
	check(one + len(distinct.Text))
}

func BenchmarkHeapSampleScalarRoots(b *testing.B) {
	for _, kind := range []string{"integer statics", "string statics", "string locals"} {
		b.Run(kind, func(b *testing.B) {
			machine := heapSampleWorkload(kind)
			machine.sampleHeapSize()
			b.ReportAllocs()
			for b.Loop() {
				machine.sampleHeapSize()
			}
		})
	}
}
