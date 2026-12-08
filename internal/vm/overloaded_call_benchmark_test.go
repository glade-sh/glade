package vm

import (
	"fmt"
	"testing"
)

func BenchmarkOverloadedMethodCalls(b *testing.B) {
	const calls = 100_000
	integer, err := CompileAnonymous("return n;")
	if err != nil {
		b.Fatal(err)
	}
	fallback, err := CompileAnonymous("return -1;")
	if err != nil {
		b.Fatal(err)
	}
	for _, tc := range []struct {
		name, call string
	}{
		{"instance", "receiver.score(i)"},
		{"static", "DispatchBench.score(i)"},
		{"lexical", "score(i)"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			body, err := CompileAnonymous(fmt.Sprintf(`
DispatchBench receiver = new DispatchBench();
Long total = 0;
for (Integer i = 0; i < %d; i++) {
	total += %s;
}
System.assertEquals(4999950000L, total);
`, calls, tc.call))
			if err != nil {
				b.Fatal(err)
			}
			machine := New(nil)
			if err := machine.RegisterClass(Class{Name: "DispatchBench"}); err != nil {
				b.Fatal(err)
			}
			for _, method := range []Method{
				{Name: "DispatchBench.score", ClassName: "DispatchBench", ReturnType: "Integer", Params: []Param{{Name: "n", Type: "Integer"}}, Program: integer, IsStatic: tc.name == "static"},
				{Name: "DispatchBench.score", ClassName: "DispatchBench", ReturnType: "Integer", Params: []Param{{Name: "n", Type: "String"}}, Program: fallback, IsStatic: tc.name == "static"},
				{Name: "DispatchBench.run", ClassName: "DispatchBench", ReturnType: "void", Program: body},
			} {
				if err := machine.RegisterMethod(method); err != nil {
					b.Fatal(err)
				}
			}
			machine.FreezeClassLookup()
			run, ok, _ := machine.resolveInstanceMethodForArgs("DispatchBench", "run", nil)
			if !ok {
				b.Fatal("DispatchBench.run is missing")
			}
			receiver := Object("DispatchBench")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := machine.callMethodWithReceiver(run, receiver, nil, &Result{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
