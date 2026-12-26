package vm

import (
	"strings"
	"testing"
)

// The Integer of a finished counting loop counts at the first use of a class. When
// the start of the loop throws in a later pass, the loop has no Integer any more.
func TestIntegersOfFinishedLoopsCountAlike(t *testing.T) {
	const loop = "Integer n = 0; for (Integer k = 0; k < 2; k++) { try { for (START; i < 3; i++) { n++; } } catch (Exception e) { n++; } }"
	for _, c := range []struct {
		name, start string
		integers    int
	}{
		{"no start throws", "Integer i = 0", 2},
		{"the first start throws", "Integer i = 1 / k", 2},
		{"the second start throws", "Integer i = 1 / (1 - k)", 1},
		{"the second start throws after a variable", "Integer i = 0, j = 1 / (1 - k)", 2},
		{"the second start throws before a variable", "Integer j = 1 / (1 - k), i = 0", 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			machine := typeContextVM(t)
			machine.SetTraceEnabled(false)
			source := strings.Replace(loop, "START", c.start, 1)
			method := Method{Name: "FirstOwner.run", ClassName: "FirstOwner", IsStatic: true, APIVersion: "67.0", Program: collisionProgram(t, source)}
			method.Program.Source = source
			count := func(run func() error) int {
				loops, globals, types := machine.heapLoops, machine.Globals, machine.VarTypes
				machine.heapLoops, machine.Globals, machine.VarTypes = heapLoopFrame{}, map[string]Value{}, map[string]string{}
				defer func() { machine.heapLoops, machine.Globals, machine.VarTypes = loops, globals, types }()
				inClass(machine, "FirstOwner", func() {
					machine.currentMethod = method
					if err := run(); err != nil {
						t.Fatal(err)
					}
				})
				return len(machine.heapLoops.integers)
			}
			if got := count(func() error { _, err := machine.executeProgram(method.Program, &Result{}); return err }); got != c.integers {
				t.Errorf("the interpreter counts %d Integers, want %d", got, c.integers)
			}
			if got := count(func() error {
				_, bound, err := machine.runBoundBody(&method, &Result{})
				if !bound {
					t.Fatal("the body is not bound")
				}
				return err
			}); got != c.integers {
				t.Errorf("the bound body counts %d Integers, want %d", got, c.integers)
			}
		})
	}
}
