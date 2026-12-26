package vm

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// stopAtPoll is canceled when the machine asks it often enough. It notes the most
// work between two questions until then, and in which method, and in which bound
// body, it said so first.
type stopAtPoll struct {
	context.Context
	machine          *VM
	left, last, most int
	in, bound        string
}

func (c *stopAtPoll) Err() error {
	if c.left == 0 {
		return context.Canceled
	}
	c.most, c.last = max(c.most, c.machine.cpuBudgetUsed-c.last), c.machine.cpuBudgetUsed
	if c.left--; c.left == 0 {
		c.in = c.machine.currentMethod.Name
		if top := c.machine.boundTop; top != nil {
			c.bound = top.unit.name
		}
		return context.Canceled
	}
	return nil
}

// A run that is stopped leaves an endless loop at the next question, and asks at
// the latest after 64 statements, in both tiers.
func TestLoopsLeaveSoonAfterAStop(t *testing.T) {
	step := collisionProgram(t, "Integer s = 0; for (Integer i = 0; i < 100000; i++) { s = s + 1; }")
	step.Source = "Integer s = 0; for (Integer i = 0; i < 100000; i++) { s = s + 1; }"
	for _, c := range []struct{ name, source, in string }{
		{"one loop", "Integer n = 0; while (true) { " + strings.Repeat("n = n + 1; ", 200) + "}", "Worker.run"},
		{"nested loops", "Integer n = 0; while (true) { for (Integer i = 0; i < 1000; i++) { Integer j = 0; do { n = i + j; j++; } while (j < 1000); } }", "Worker.run"},
		{"a called method", "while (true) { Worker.step(); }", "Worker.step"},
	} {
		for _, bound := range []bool{false, true} {
			name := c.name + ", interpreter"
			if bound {
				name = c.name + ", bound"
			}
			t.Run(name, func(t *testing.T) {
				defer SetBoundTier(bound)()
				machine := typeContextVM(t)
				machine.SetTraceEnabled(false)
				called := Method{Name: "Worker.step", ClassName: "Worker", IsStatic: true, ReturnType: "void", APIVersion: "67.0", Program: step}
				if err := machine.RegisterClass(Class{Name: "Worker", Methods: map[string]Method{"step": called}}); err != nil {
					t.Fatal(err)
				}
				machine.FreezeClassLookup()
				method := Method{Name: "Worker.run", ClassName: "Worker", IsStatic: true, APIVersion: "67.0", Program: collisionProgram(t, c.source)}
				method.Program.Source = c.source
				stop := &stopAtPoll{Context: context.Background(), machine: machine, left: 500}
				machine.SetContext(stop)
				var err error
				inClass(machine, "Worker", func() {
					machine.currentMethod = method
					if !bound {
						_, err = machine.executeProgram(method.Program, &Result{})
						return
					}
					_, _, err = machine.runBoundBody(&method, &Result{})
				})
				if !errors.Is(err, context.Canceled) || stop.in != c.in {
					t.Errorf("stopped in %q with %v, want %q", stop.in, err, c.in)
				}
				if used := machine.cpuBudgetUsed; stop.most > 65 || used != stop.last {
					t.Errorf("%d units between two questions, %d after the stop", stop.most, used-stop.last)
				}
				if want := map[bool]string{true: c.in}[bound]; stop.bound != want {
					t.Errorf("stopped in the bound body %q, want %q", stop.bound, want)
				}
			})
		}
	}
}
