package vm

import (
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
)

func TestHeapSizeCountsAliasesOnceAcrossGlobalAndStaticRoots(t *testing.T) {
	object := Object("HeapValue")
	object.Fields["text"] = String("payload")
	mapping := Map()
	mapping.Coll.GetMap()["text"] = String("payload")
	for _, value := range []Value{List(String("payload")), Set(String("payload")), mapping, object} {
		for _, referenced := range []bool{true, false} {
			t.Run(string(value.Kind)+"/referenced="+Bool(referenced).String(), func(t *testing.T) {
				if !referenced {
					value.Ref = 0
				}
				machine := New(nil)
				machine.Globals = map[string]Value{"active": value, "alias": value}
				machine.Classes["HeapRegistry"] = Class{Name: "HeapRegistry", StaticFields: map[string]Field{"held": {Name: "held", Static: true, Value: value}}}
				want := approxValueSize(value)
				if got := machine.currentHeapSize(); got != want {
					t.Fatalf("heap = %d, want one mutable value: %d", got, want)
				}
			})
		}
	}
}

func TestHeapSizeHandlesMutableCyclesAcrossGlobalAndStaticRoots(t *testing.T) {
	for _, referenced := range []bool{true, false} {
		t.Run("referenced="+Bool(referenced).String(), func(t *testing.T) {
			value := Map()
			if !referenced {
				value.Ref = 0
			}
			value.Coll.GetMap()["self"] = value
			machine := New(nil)
			machine.Globals = map[string]Value{"active": value}
			machine.Classes["HeapRegistry"] = Class{Name: "HeapRegistry", StaticFields: map[string]Field{"held": {Name: "held", Static: true, Value: value}}}
			want := heapHandleSize + heapMapEntrySize + len("self")
			if got := machine.currentHeapSize(); got != want {
				t.Fatalf("cyclic heap = %d, want %d", got, want)
			}
		})
	}
}

// Native API 67 reports 20 bytes for the saved sample Integer, the appended
// element, and its slot, even while the caller holds an alias to the list.
func TestHeapSampleCountsStaticListGrowthWithSuspendedCallerAlias(t *testing.T) {
	const api = "67.0"
	const className = "HeapAliasTest"
	compile := func(source string) ir.Program {
		t.Helper()
		program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		return program
	}
	machine := New(nil)
	machine.EnableTestContext()
	if err := machine.RegisterClass(Class{
		Name: className, IsTest: true, APIVersion: api,
		StaticFields: map[string]Field{
			"items": {Name: "items", Type: "List<Integer>", Static: true, Value: List()},
		},
		Methods: map[string]Method{
			"checkGrowth": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: compile(`
List<Integer> alias = items;
sampleGrowth();
System.assertEquals(1, alias.size());
`)},
			"sampleGrowth": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: compile(`
Limits.getHeapSize();
Integer before = Limits.getHeapSize();
items.add(1);
Integer after = Limits.getHeapSize();
System.assertEquals(20, after - before);
`)},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.ExecuteTestInClass(compile("checkGrowth();"), className); err != nil {
		t.Fatal(err)
	}
}

func checkHeapStringSubstrings(t *testing.T, api, route string, want int) {
	t.Helper()
	compile := func(source string) ir.Program {
		t.Helper()
		program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		return program
	}
	var invoke ir.Program
	if route == "isTest" {
		invoke = compile("measure();")
	}
	measure := func(substring string) func() int {
		program := compile(`
PageReference page = new PageReference('/x');
Integer before = Limits.getHeapSize();
String whole = 'abcdefghij';
String part = whole.` + substring + `;
Integer after = Limits.getHeapSize();
System.debug(after - before);
System.assertEquals(11, whole.length() + part.length());
`)
		return func() int {
			t.Helper()
			// Each native execution starts with fresh locals.
			machine := New(nil)
			if route == "isTest" {
				machine.EnableTestContext()
				if err := machine.RegisterClass(Class{
					Name: "HeapStringTest", IsTest: true, APIVersion: api,
					Methods: map[string]Method{
						"measure": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: program},
					},
				}); err != nil {
					t.Fatal(err)
				}
				result, err := machine.ExecuteTestInClass(invoke, "HeapStringTest")
				return heapDebugSample(t, result, err)
			}
			result, err := machine.Execute(program)
			return heapDebugSample(t, result, err)
		}
	}
	prefix := measure("substring(0, 1)")
	interior := measure("substring(1, 2)")
	for range 64 {
		first, second := prefix(), interior()
		if first != want || second != want {
			t.Fatalf("prefix growth = %d B, interior growth = %d B, want %d B for each", first, second, want)
		}
	}
}

func heapDebugSample(t *testing.T, result Result, err error) int {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Debug) != 1 {
		t.Fatalf("expected one heap sample, got %v", result.Debug)
	}
	sample, err := strconv.Atoi(result.Debug[0])
	if err != nil {
		t.Fatal(err)
	}
	return sample
}

func checkQueueableHeapMapLiteral(t *testing.T, api string, want int) {
	t.Helper()
	compile := func(source string) ir.Program {
		t.Helper()
		program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		return program
	}
	job := Class{
		Name: "HeapJob", APIVersion: api, Interfaces: []string{"Queueable"},
		Methods: map[string]Method{
			"execute": {
				APIVersion: api, Access: "public", ReturnType: "void",
				Params:  []Param{{Name: "ctx", Type: "QueueableContext"}},
				Program: compile(`Integer sample = Limits.getHeapSize(); System.debug(sample);`),
			},
		},
	}
	measure := func(stop string) int {
		t.Helper()
		machine := New(nil)
		machine.EnableTestContext()
		if err := machine.RegisterClass(job); err != nil {
			t.Fatal(err)
		}
		const name = "HeapEnqueuerTest"
		if err := machine.RegisterClass(Class{
			Name: name, IsTest: true, APIVersion: api,
			Methods: map[string]Method{
				"stop": {IsStatic: true, APIVersion: api, ReturnType: "Integer", Program: compile("Test.stopTest(); return 3;")},
				"run": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: compile(`
Test.startTest();
System.enqueueJob(new HeapJob());
` + stop)},
			},
		}); err != nil {
			t.Fatal(err)
		}
		result, err := machine.ExecuteTestInClass(compile("run();"), name)
		return heapDebugSample(t, result, err)
	}
	control := measure("stop();")
	one := measure("Map<Integer,Integer> data = new Map<Integer,Integer>{2 => stop()}; System.assertEquals(1, data.size());")
	two := measure("Map<Integer,Integer> data = new Map<Integer,Integer>{1 => 1, 2 => stop()}; System.assertEquals(2, data.size());")
	if one-control != want || two-control != want {
		t.Fatalf("Queueable heap with no literal = %d B, one entry = %d B, preceding entry = %d B", control, one, two)
	}
}

func TestHeapSampleRetainsFinishedForIntegerSlots(t *testing.T) {
	// The native comparison isolates the extra Integer charges from the
	// costs shared by both intervals, including the saved heap sample.
	const before = `
Integer counter = 0;
Integer before;
Integer after;
Limits.getHeapSize();
before = Limits.getHeapSize();
`
	const after = `
after = Limits.getHeapSize();
System.debug(after - before);
`
	const declaration = "for (Integer i = 0; i < 0; i++) {}"
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			sample := func(loop string) int {
				t.Helper()
				program, err := CompileAnonymousWithOptions(before+loop+after, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := New(nil).Execute(program)
				return heapDebugSample(t, result, err)
			}
			control := sample("for (counter = 0; counter < 0; counter++) {}")
			for _, tc := range []struct {
				name, loop string
				native     int
			}{
				{"initialized", declaration, 20},
				{"null", "for (Integer i = null; false; ) {}", 12},
				{"three declarations", strings.Repeat(declaration+"\n", 3), 36},
			} {
				t.Run(tc.name, func(t *testing.T) {
					if got, want := sample(tc.loop)-control, tc.native-12; got != want {
						t.Fatalf("loop added %d bytes relative to the control, native %d", got, want)
					}
				})
			}
		})
	}
}
