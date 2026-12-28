package vm

import (
	"fmt"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
)

// Time a reversed save, excluding the initial insert and trigger registration.
func BenchmarkTriggerOrderSave1000(b *testing.B) {
	for _, op := range []string{"update", "delete"} {
		for _, triggers := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/triggers=%t", op, triggers), func(b *testing.B) {
				check, err := CompileAnonymous(`System.assertEquals(Trigger.size, Trigger.old.size());`)
				if err != nil {
					b.Fatal(err)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					b.StopTimer()
					machine := New(nil)
					org := testDataOrg()
					machine.SetOrg(&org)
					if triggers {
						for _, timing := range []string{triggerTimingBefore, triggerTimingAfter} {
							if err := machine.RegisterTrigger(Trigger{Name: "Check" + timing, Object: "Account", Timing: timing, Operation: op, Program: check}); err != nil {
								b.Fatal(err)
							}
						}
					}
					rows := make([]Value, 1000)
					for j := range rows {
						rows[j] = Object("Account")
						rows[j].Fields["Name"] = String("original")
					}
					inserted, err := machine.applyDML("insert", List(rows...), true, "", dml.Options{}, &Result{})
					if err != nil || len(inserted) != len(rows) || hasDMLFailures(inserted) {
						b.Fatalf("insert failed: %v", err)
					}
					slices.Reverse(rows)
					for _, row := range rows {
						row.Fields["Name"] = String("edited")
					}
					input := List(rows...)
					b.StartTimer()
					saved, err := machine.applyDML(op, input, true, "", dml.Options{}, &Result{})
					b.StopTimer()
					if err != nil || len(saved) != len(rows) || hasDMLFailures(saved) {
						b.Fatalf("%s failed: %v", op, err)
					}
					for j := range saved {
						if saved[j].ID != inserted[len(rows)-1-j].ID {
							b.Fatalf("%s result out of order at %d", op, j)
						}
					}
				}
			})
		}
	}
}
