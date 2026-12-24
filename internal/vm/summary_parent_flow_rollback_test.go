package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRollupParentFlowFailurePreservesOrg(t *testing.T) {
	for name, statement := range map[string]string{
		"atomic": "insert new Line__c(Account__c = parent.Id);",
		// The custom error of the parent's flow is the error of the row
		// (parent_refusal/org.tsv singleFlowa).
		"partial": "Database.SaveResult r = Database.insert(new Line__c(Account__c = parent.Id), false); if (!r.isSuccess()) throw new IllegalArgumentException(r.getErrors()[0].getMessage());",
		// Upsert takes the general roll-up path.
		"atomic upsert":  "upsert new Line__c(Account__c = parent.Id);",
		"partial upsert": "Database.UpsertResult r = Database.upsert(new Line__c(Account__c = parent.Id), false); if (!r.isSuccess()) throw new IllegalArgumentException(r.getErrors()[0].getMessage());",
	} {
		t.Run(name, func(t *testing.T) { testRollupParentFlowFailurePreservesOrg(t, statement) })
	}
}

// A partial statement on a child without triggers or automation rolls back when
// the parent's roll-up update throws, with or without a parent validation rule.
// Its rows get the exception as their error.
//
// NATIVE parent_refusal/org.tsv singleThrow, @IsTest at 50.0, 62.0, 67.0 and 68.0
func TestRollupParentTriggerFailureRollsBackPartialDML(t *testing.T) {
	for name, statement := range map[string]string{
		"insert": "failed = !Database.insert(new Line__c(Account__c = parent.Id), false).isSuccess();",
		"insert over 200 rows": `List<Line__c> lines = new List<Line__c>();
			for (Integer i = 0; i < 201; i++) { lines.add(new Line__c(Account__c = parent.Id)); }
			failed = !Database.insert(lines, false)[200].isSuccess();`,
		"update": "failed = !Database.update(new Line__c(Id = child.Id, Account__c = null), false).isSuccess();",
		"delete": "failed = !Database.delete(child, false).isSuccess();",
	} {
		t.Run(name, func(t *testing.T) {
			org := summaryValidationScopeOrg(false)
			account := org.Objects["Account"]
			account.Definition.ValidationRules = nil
			org.Objects["Account"] = account
			machine := New(nil)
			machine.SetOrg(&org)
			execute := func(source string) {
				t.Helper()
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "67.0"})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			}
			execute("Account parent = new Account(Name = 'Existing'); insert parent; insert new Line__c(Account__c = parent.Id);")
			reject, err := CompileAnonymous("throw new IllegalArgumentException('roll-up update failed');")
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterTrigger(Trigger{Name: "RejectRollup", Object: "Account", Timing: triggerTimingAfter, Operation: "update", Program: reject}); err != nil {
				t.Fatal(err)
			}
			execute(`
				Account parent = [SELECT Id FROM Account];
				Line__c child = [SELECT Id FROM Line__c];
				Boolean failed = false;
				try {
					` + statement + `
				} catch (Exception e) {
					failed = true;
				}
				System.assert(failed, 'expected the roll-up update to fail');
				System.assertEquals(1, [SELECT COUNT() FROM Line__c WHERE Account__c = :parent.Id]);
				System.assertEquals(1, [SELECT COUNT() FROM Line__c]);
			`)
		})
	}
}

func testRollupParentFlowFailurePreservesOrg(t *testing.T, statement string) {
	org := summaryValidationScopeOrg(false)
	account := org.Objects["Account"]
	// Keep the direct COUNT validation path active while allowing the update
	// to reach its after-save Flow.
	account.Definition.ValidationRules[0].ErrorConditionFormula = "Name = 'Invalid'"
	const parentID storage.ID = "001000000000001"
	account.Records[parentID] = storage.Record{
		Object: "Account", ID: parentID,
		Fields: map[string]storage.Value{"Name": storage.StringValue("Existing"), "LineCount__c": storage.IntegerValue(0)},
	}
	account.Definition.FlowRules = []storage.FlowRule{{
		Name: "RejectRollup", Active: true, APIVersion: "67.0",
		TriggerType: "RecordAfterSave", RecordTriggerType: "CreateAndUpdate",
		Steps: []storage.FlowStep{{Kind: "customError", CustomError: storage.FlowCustomError{
			Messages: []storage.FlowCustomErrorMessage{{Message: "Rejected roll-up update"}},
		}}},
	}}
	org.Objects["Account"] = account
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymousWithOptions(`
		Account parent = [SELECT Id FROM Account WHERE Name = 'Existing'];
		`+statement+`
	`, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err == nil || !strings.Contains(err.Error(), "Rejected roll-up update") {
		t.Fatalf("child insert error = %v, want parent Flow rejection", err)
	}
	parent, ok := machine.Org.Objects["Account"].Records[parentID]
	if !ok {
		t.Error("rollback lost the stored Account")
	} else if parent.Fields["Name"].String != "Existing" || parent.Fields["LineCount__c"].Kind != storage.ValueInteger || parent.Fields["LineCount__c"].Integer != 0 {
		t.Errorf("parent fields after rollback = %v, want original name and zero count", parent.Fields)
	}
	if lines, ok := machine.Org.Objects["Line__c"]; !ok || len(lines.Records) != 0 {
		t.Errorf("Line__c after rollback: present = %t, records = %d, want true and 0", ok, len(lines.Records))
	}
}
