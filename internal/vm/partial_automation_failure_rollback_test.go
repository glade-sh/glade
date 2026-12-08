package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Review finding: an automation failure that escapes a partial-save statement
// as an exception rolls the statement back, as it does for an atomic one and
// for an unhandled trigger failure on the statement's own records.
func TestPartialDMLAutomationFailureRollsBackStatement(t *testing.T) {
	for name, statement := range map[string]string{
		"atomic insert":  "insert new Account(Name = 'Refired');",
		"partial insert": "Database.insert(new Account(Name = 'Refired'), false);",
		"atomic upsert":  "upsert new Account(Name = 'Refired');",
		"partial upsert": "Database.upsert(new Account(Name = 'Refired'), false);",
	} {
		t.Run(name, func(t *testing.T) {
			org := testDataOrg()
			account := org.Objects["Account"]
			// The Flow's update refires the update triggers, which throw.
			account.Definition.FlowRules = []storage.FlowRule{{
				Name: "TouchAccount", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
				Steps: []storage.FlowStep{{
					Kind: "fieldUpdate", FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "Description", LiteralValue: "Updated"}},
				}},
			}}
			org.Objects["Account"] = account
			machine := New(nil)
			machine.SetOrg(&org)
			reject, err := CompileAnonymous("throw new IllegalArgumentException('refired update failed');")
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterTrigger(Trigger{Name: "RejectUpdate", Object: "Account", Timing: triggerTimingAfter, Operation: "update", Program: reject}); err != nil {
				t.Fatal(err)
			}
			program, err := CompileAnonymousWithOptions(`
				try {
					`+statement+`
				} catch (Exception e) {
					System.debug('caught ' + e.getMessage());
				}
			`, CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			if count := countRecordsByName(t, *machine.Org, "Account", "Refired"); count != 0 {
				t.Fatalf("Accounts kept after the failed statement = %d, want 0", count)
			}
		})
	}
}
