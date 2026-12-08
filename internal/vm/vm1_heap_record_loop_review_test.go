package vm

import (
	"fmt"
	"testing"
)

func TestVM1StrictHeapLoopBreakSkipsOwnershipScan(t *testing.T) {
	previous := heapVerifyAgainstFullWalk
	heapVerifyAgainstFullWalk = false
	defer func() { heapVerifyAgainstFullWalk = previous }()

	const iterations = 48
	rows := make([]Value, 2048)
	for i := range rows {
		rows[i] = Object("Account")
		rows[i].Fields["Name"] = String("row")
	}
	list := List(rows...)
	list.Type = "List<Account>"

	allocs := func(write string) float64 {
		t.Helper()
		program, err := CompileAnonymous(fmt.Sprintf(`
Integer hits = 0;
Boolean done = true;
for (Integer i = 0; i < %d; i++) {
    for (Account row : rows) {
        hits++;
        if (done) { break; }
        %s
    }
}
`, iterations, write))
		if err != nil {
			t.Fatal(err)
		}
		return testing.AllocsPerRun(3, func() {
			machine := New(nil)
			machine.SetLimitMode(LimitModeStrict)
			machine.Globals["rows"] = list
			machine.VarTypes["rows"] = list.Type
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			if hits := machine.Globals["hits"].Int; hits != iterations {
				t.Fatalf("entered %d loop bodies, want %d", hits, iterations)
			}
			if _, written := rows[0].Fields["Description"]; written {
				t.Fatal("wrote the row after breaking")
			}
		})
	}

	// The unreachable write can add a loop descriptor per visit. It must
	// stay within a constant allocation budget independent of list width.
	plain := allocs("")
	withWrite := allocs("row.Description = 'never written';")
	if extra := withWrite - plain; extra > 2*iterations {
		t.Fatalf("unreached write added %.0f allocations across %d loop entries over %d rows, budget %d", extra, iterations, len(rows), 2*iterations)
	}
}
