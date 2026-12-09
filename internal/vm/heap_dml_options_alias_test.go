package vm

import (
	"reflect"
	"strings"
	"testing"
)

// A DMLOptions field has two casings. Writing one also writes the other, and
// the heap account must price that second write. The miss only shows on the
// account path, so the writes come after more than heapAccountDeferStatements (32)
// checks in one scope. runHeapSelector verifies every check against a full walk.
func TestStrictHeapDMLOptionsAliasWritesArePriced(t *testing.T) {
	source := "Integer n = 0;\n" + strings.Repeat("n = n + 1;\n", 48) + `
Database.DMLOptions o = new Database.DMLOptions();
o.optAllOrNone = true;
o.OptAllOrNone = false;
o.allowFieldTruncation = true;
o.AllowFieldTruncation = false;
o.localizeErrors = true;
for (Integer i = 0; i < 8; i++) { n = n + i; }
System.debug(n + ' ' + o.optAllOrNone + ' ' + o.AllowFieldTruncation + ' ' + Limits.getHeapSize());
`
	run := func(plansOff bool) strictHeapDiffOutcome {
		m, _ := staticHeapSelector(t, 16, 1)
		return runHeapSelector(t, m, compileHeapSelector(t, source), plansOff, 0)
	}
	want, got := run(true), run(false)
	if want.err != "" || got.err != "" {
		t.Fatalf("full walk error %q, priced error %q", want.err, got.err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("priced %+v, want %+v", got, want)
	}
}
