//go:build !race

package vm

import "testing"

func TestWarmMethodDispatchAllocations(t *testing.T) {
	// Lowercase names isolate key construction from case normalization.
	const className, member = "dispatchprobe", "score"
	args := []Value{Int(1)}
	for _, route := range []struct {
		name      string
		static    bool
		resolve   func(*VM, string, string, []Value) (Method, bool, bool)
		maxAllocs int
	}{
		{name: "instance", resolve: (*VM).resolveInstanceMethodForArgs},
		// Static resolution still allocates the candidate type list.
		{name: "static", static: true, resolve: (*VM).resolveStaticMethodForArgs, maxAllocs: 1},
	} {
		t.Run(route.name, func(t *testing.T) {
			machine := New(nil)
			if err := machine.RegisterClass(Class{Name: className}); err != nil {
				t.Fatal(err)
			}
			for _, paramType := range []string{"Integer", "String"} {
				method := Method{
					Name:       className + "." + member,
					ClassName:  className,
					IsStatic:   route.static,
					ReturnType: "void",
					Params:     []Param{{Name: "value", Type: paramType}},
				}
				if err := machine.RegisterMethod(method); err != nil {
					t.Fatal(err)
				}
			}
			machine.FreezeClassLookup()
			resolve := func() {
				target, ok, ambiguous := route.resolve(machine, className, member, args)
				if !ok || ambiguous || len(target.Params) != 1 || target.Params[0].Type != "Integer" {
					t.Fatalf("expected Integer overload, got %v (found %t, ambiguous %t)", target.Params, ok, ambiguous)
				}
			}
			resolve()
			if allocs := testing.AllocsPerRun(100, resolve); allocs > float64(route.maxAllocs) {
				t.Fatalf("warm %s resolution allocated %.0f objects per call, want at most %d", route.name, allocs, route.maxAllocs)
			}
		})
	}
}

func TestScalarMethodCallAllocations(t *testing.T) {
	program, err := CompileAnonymous("return value;")
	if err != nil {
		t.Fatal(err)
	}
	method := Method{
		Name:       "identity",
		IsStatic:   true,
		ReturnType: "Integer",
		Params:     []Param{{Name: "value", Type: "Integer"}},
		Program:    program,
	}
	machine := New(nil)
	args := []Value{Int(42)}
	var result Result
	// A warmed scalar call reuses its frame maps. Execution bookkeeping
	// allocates twice, with room for one allocation before the budget trips.
	const maxAllocs = 3
	if allocs := testing.AllocsPerRun(100, func() {
		value, err := machine.callMethodWithReceiver(method, Null, args, &result)
		if err != nil {
			t.Fatal(err)
		}
		if value.Kind != ValueInt || value.Int != 42 {
			t.Fatalf("identity(42) = %v, want Integer 42", value)
		}
	}); allocs > maxAllocs {
		t.Fatalf("scalar method allocated %.0f objects per call, want at most %d", allocs, maxAllocs)
	}
}
