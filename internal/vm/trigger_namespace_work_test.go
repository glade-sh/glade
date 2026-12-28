package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestTriggerStatementNamespaceWork(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprint(bound), func(t *testing.T) {
			defer SetBoundTier(bound)()
			machine := New(nil)
			org := testDataOrg()
			machine.SetOrg(&org)
			program, err := CompileAnonymous("for (Integer i=0; i<1000; i++) { System.debug(i); }")
			if err != nil {
				t.Fatal(err)
			}
			var last Trigger
			for i := 0; i < 500; i++ {
				last = Trigger{Name: fmt.Sprintf("Observe%d", i), Object: "Account", Timing: "before", Operation: "insert", Program: program}
				if err := machine.RegisterTrigger(last); err != nil {
					t.Fatal(err)
				}
			}
			var result Result
			if _, err := machine.runTrigger(last, []storage.Record{{Object: "Account"}}, nil, &result); err != nil {
				t.Fatal(err)
			}
			if len(result.Debug) != 1000 || result.Debug[999] != "999" {
				t.Fatalf("debug lines: %d", len(result.Debug))
			}
			n := machine.work.triggerNamespaceVisits
			t.Logf("500 triggers, 1000 statements, %d namespace comparisons", n)
			if n > 500 {
				t.Errorf("repeated trigger scans: %d visits", n)
			}
		})
	}
}
