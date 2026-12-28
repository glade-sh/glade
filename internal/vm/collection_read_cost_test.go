package vm

import "testing"

// Charge the index expression, not the one-time assignment to d.
func TestDecimalViewIndexAllocations(t *testing.T) {
	program, err := CompileAnonymous("d[0];")
	if err != nil {
		t.Fatal(err)
	}
	const reads = 128
	for _, src := range []Value{Int(12345), Decimal(12345)} {
		machine := New(nil)
		list := List(src)
		list.Type = "List<" + valueTypeName(src) + ">"
		d, err := machine.coerceAssignable("List<Decimal>", list)
		if err != nil {
			t.Fatal(err)
		}
		machine.Globals["d"], machine.VarTypes["d"] = d, "List<Decimal>"
		var result Result
		allocs := testing.AllocsPerRun(10, func() {
			for range reads {
				got, err := machine.eval(program.Instructions[0].Expr, &result)
				if err != nil || got.Kind != ValueDecimal || got.Decimal != 12345 {
					t.Fatalf("d[0] = %v, %v", got, err)
				}
			}
		})
		t.Logf("%s: %.3f allocations/read", list.Type, allocs/reads)
		// v0.5.3 used one allocation per read for either input.
		if allocs > reads {
			t.Errorf("%s: got %.0f allocations for %d reads, want at most one per read", list.Type, allocs, reads)
		}
	}
}

// A text-free read must still participate in exact Decimal arithmetic.
func TestDecimalViewExactArithmetic(t *testing.T) {
	program, err := CompileAnonymous(`
        List<Integer> src = new List<Integer>{3, -42, 0};
        List<Decimal> d = src;
        Decimal small = Decimal.valueOf('0.000000000000000001');
        System.assertEquals('3.000000000000000001',(d[0]+small).toPlainString());
        System.assertEquals('-42.000000000000000001',(d.get(1)-small).toPlainString());
        System.assertEquals('0.000000000000000001',(d[2]+small).toPlainString());
        System.assert(d[0] < Decimal.valueOf('3.000000000000000001'));
        List<Decimal> copied = new List<Decimal>();
        copied.addAll(d);
        System.assertEquals('3.000000000000000001',(copied[0]+small).toPlainString());
        System.assertEquals('1.50',d[0].divide(2,2).toPlainString());
        System.assert(!copied.contains(3.0));
        System.assertEquals('[3,-42,0]',JSON.serialize(src));
    `)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}
