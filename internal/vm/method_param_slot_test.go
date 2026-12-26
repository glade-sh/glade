package vm

import (
	"fmt"
	"testing"
)

// A parameter name resolves to the last parameter declared with exactly that
// name, the same binding a name-keyed frame keeps.
func TestMethodParamSlotMatchesNameKeyedBinding(t *testing.T) {
	names := []string{"a", "b", "A", ""}
	var params []Param
	var walk func(depth int)
	walk = func(depth int) {
		byName := make(map[string]int, len(params))
		for index, param := range params {
			byName[param.Name] = index
		}
		for index, param := range params {
			if got, want := methodParamSlot(params, index), byName[param.Name]; got != want {
				t.Fatalf("params %v index %d: slot %d, want %d", params, index, got, want)
			}
		}
		if depth == 5 {
			return
		}
		for _, name := range names {
			params = append(params, Param{Name: name})
			walk(depth + 1)
			params = params[:len(params)-1]
		}
	}
	walk(0)
}

func TestMethodParamSlotDoesNotAllocate(t *testing.T) {
	params := []Param{{Name: "first"}, {Name: "second"}, {Name: "third"}}
	if allocs := testing.AllocsPerRun(100, func() {
		for index := range params {
			_ = methodParamSlot(params, index)
		}
	}); allocs != 0 {
		t.Fatalf("methodParamSlot allocated %v times", allocs)
	}
}

func TestMethodParameterOriginalsPreserveDuplicateBindings(t *testing.T) {
	t.Run("scalars", func(t *testing.T) {
		program, err := CompileAnonymous("return input;")
		if err != nil {
			t.Fatal(err)
		}
		method := Method{
			Name: "Example.run", ReturnType: "Integer", IsStatic: true, Program: program,
			Params: []Param{{Name: "input", Type: "Integer"}, {Name: "input", Type: "Integer"}},
		}
		machine := New(nil)
		args := []Value{Int(3), Int(7)}
		var result Result
		allocs := testing.AllocsPerRun(100, func() {
			value, err := machine.callMethodWithReceiver(method, Null, args, &result)
			if err != nil || value.Kind != ValueInt || value.Int != 7 {
				t.Fatalf("duplicate input binding returned %v, %v; want Integer 7", value, err)
			}
		})
		// Both arguments are scalars, so neither needs original-value storage.
		const maxAllocs = 7
		if allocs > maxAllocs {
			t.Fatalf("scalar duplicate binding allocated %.0f objects per call, want at most %d", allocs, maxAllocs)
		}
	})

	program, err := CompileAnonymous("input.put('key', 'value');")
	if err != nil {
		t.Fatal(err)
	}
	const mapType = "Map<String,String>"
	for _, tc := range []struct {
		name   string
		middle []Param
		args   []Value
	}{
		{name: "adjacent"},
		{name: "with scalar", middle: []Param{{Name: "unused", Type: "Integer"}}, args: []Value{Int(1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			params := []Param{{Name: "input", Type: mapType}}
			params = append(params, tc.middle...)
			params = append(params, Param{Name: "input", Type: mapType})
			method := Method{Name: "Example.run", ReturnType: "void", Params: params, IsStatic: true, Program: program}
			machine := New(nil)
			first, last := Map(), Map()
			first.Type, last.Type = mapType, mapType
			machine.Globals["first"], machine.Globals["last"] = first, last
			args := append([]Value{first}, tc.args...)
			args = append(args, last)
			if _, err := machine.callMethodWithReceiver(method, Null, args, &Result{}); err != nil {
				t.Fatal(err)
			}
			firstAlias, lastAlias := machine.Globals["first"], machine.Globals["last"]
			key := mapKey(String("key"))
			if firstAlias.Ref != first.Ref || len(firstAlias.Coll.GetMap()) != 0 {
				t.Fatalf("shadowed argument changed: %v", firstAlias)
			}
			if lastAlias.Ref != last.Ref || len(lastAlias.Coll.GetMapOrder()) != 1 || lastAlias.Coll.GetMapOrder()[0] != key || lastAlias.Coll.GetMap()[key].Text != "value" {
				t.Fatalf("bound argument or its insertion order changed: %v", lastAlias)
			}
		})
	}
}

func BenchmarkDistinctScalarParameterReturn(b *testing.B) {
	program, err := CompileAnonymous("return p31;")
	if err != nil {
		b.Fatal(err)
	}
	method := Method{Name: "Example.run", ReturnType: "Integer", IsStatic: true, Program: program}
	var args []Value
	for i := 0; i < 32; i++ {
		method.Params = append(method.Params, Param{Name: fmt.Sprintf("p%d", i), Type: "Integer"})
		args = append(args, Int(int64(i)))
	}
	machine := New(nil)
	var result Result
	b.ReportAllocs()
	for b.Loop() {
		v, err := machine.callMethodWithReceiver(method, Null, args, &result)
		if err != nil || v.Int != 31 {
			b.Fatalf("return = %v, %v", v, err)
		}
	}
}
