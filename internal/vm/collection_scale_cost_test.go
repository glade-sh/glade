package vm

import "testing"

// Measure repeated scale calls after the list has been constructed.
func TestDecimalViewScaleAllocations(t *testing.T) {
	setup, err := CompileAnonymous("List<Decimal> d = new List<Decimal>{12345};")
	if err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymous("d[0].scale();")
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(setup); err != nil {
		t.Fatal(err)
	}
	const reads = 128
	var result Result
	allocs := testing.AllocsPerRun(10, func() {
		for range reads {
			v, err := machine.eval(program.Instructions[0].Expr, &result)
			if err != nil || v.Kind != ValueInt || v.Int != 0 {
				t.Fatalf("d[0].scale() = %v, %v", v, err)
			}
		}
	})
	t.Logf("d[0].scale(): %.3f allocations/read", allocs/reads)
	// v0.5.3 used one allocation per read including the scale call.
	if allocs > reads {
		t.Errorf("got %.0f allocations for %d scale calls, want at most one per read", allocs, reads)
	}
}
