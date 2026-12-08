package vm

import "testing"

func setupMethodValueDispatch(tb testing.TB) (*VM, []Value) {
	tb.Helper()
	body, err := CompileAnonymous("return value;")
	if err != nil {
		tb.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{Name: "MethodValueBench"}); err != nil {
		tb.Fatal(err)
	}
	for _, typeName := range []string{"Object", "String", "Integer"} {
		method := Method{
			Name:       "MethodValueBench.selectValue",
			ClassName:  "MethodValueBench",
			Params:     []Param{{Name: "value", Type: typeName}},
			ReturnType: typeName,
			IsStatic:   true,
			Program:    body,
		}
		if err := machine.RegisterMethod(method); err != nil {
			tb.Fatal(err)
		}
	}
	args := []Value{String("payload")}
	args[0].Static = "String"
	return machine, args
}

func BenchmarkMethodValueDispatch(b *testing.B) {
	machine, args := setupMethodValueDispatch(b)
	for _, benchmark := range []struct {
		name    string
		resolve func() (Method, bool, bool)
	}{
		{"UncachedResolution", func() (Method, bool, bool) {
			return machine.matchLocalStaticMethodAtType("MethodValueBench", "selectValue", args)
		}},
		{"WarmResolution", func() (Method, bool, bool) {
			return machine.resolveStaticMethodForArgs("MethodValueBench", "selectValue", args)
		}},
	} {
		b.Run(benchmark.name, func(b *testing.B) {
			if method, ok, ambiguous := benchmark.resolve(); !ok || ambiguous || method.Params[0].Type != "String" {
				b.Fatal("expected the String overload")
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmark.resolve()
			}
		})
	}

	program, err := CompileAnonymous(`
String payload = 'payload';
for (Integer i = 0; i < 32; i++) {
	MethodValueBench.selectValue(payload);
}
`)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("Execute", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := machine.Execute(program); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestMethodResolveCacheKeyValueShapes(t *testing.T) {
	machine := New(nil)
	args := []Value{
		Null,
		Int(7),
		{Kind: ValueString, Type: "String", Static: "Object"},
		{Kind: ValueObject, Runtime: "Model", Static: "Base"},
		{Kind: ValueList, Type: "List<String>", Static: "List<Object>", Runtime: "List<String>"},
		{Kind: ValueObject, Type: "a|b", Runtime: "x:y"},
	}
	want := "s:project||owner|member"
	for _, arg := range args {
		want += "|" + valueShape(arg)
	}
	if got := string(machine.appendMethodResolveCacheKey(nil, 's', []string{"Owner"}, "Member", args)); got != want {
		t.Errorf("cache key = %q, want %q", got, want)
	}

	t.Run("WarmResolutionAllocations", func(t *testing.T) {
		machine, args := setupMethodValueDispatch(t)
		resolve := func() (Method, bool, bool) {
			return machine.resolveStaticMethodForArgs("MethodValueBench", "selectValue", args)
		}
		if method, ok, ambiguous := resolve(); !ok || ambiguous || method.Params[0].Type != "String" {
			t.Fatal("expected the String overload")
		}
		const maxAllocs = 7
		allocs := testing.AllocsPerRun(100, func() {
			resolve()
		})
		if allocs > maxAllocs {
			t.Errorf("warm method resolution allocated %.2f times per call, want at most %d", allocs, maxAllocs)
		}
	})
}
