package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// A trigger rejection in the second batch rolls back the whole element.
func TestFlowCriteriaLaterBatchRollback(t *testing.T) {
	org := testDataOrg()
	machine := New(nil)
	machine.SetOrg(&org)
	trigger, err := CompileAnonymous(`for (Account a : Trigger.new) {
		if (a.Name == 'stop') a.addError('last batch rejected');
	}`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "CheckName", Object: "Account", Timing: triggerTimingBefore, Operation: "update", Program: trigger}); err != nil {
		t.Fatal(err)
	}
	rows := make([]storage.Record, 201)
	for i := range rows {
		rows[i] = storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("initial")}}
	}
	engine := dml.NewEngine(&org)
	for i, saved := range engine.Insert(rows) {
		if !saved.Success {
			t.Fatalf("setup row %d failed: %s", i, saved.StatusCode)
		}
		rows[i] = storage.Record{Object: "Account", ID: saved.ID, Fields: map[string]storage.Value{"Name": storage.StringValue("changed")}}
	}
	rows[200].Fields["Name"] = storage.StringValue("stop")
	saved, err := machine.saveFlowCriteriaRows("update", rows, dml.Options{}, &Result{})
	if err != nil || len(saved) != 1 || saved[0].Success || !strings.Contains(saved[0].Error, "last batch rejected") {
		t.Fatalf("expected rejection of the last batch, got %d results and %v", len(saved), err)
	}
	for i, row := range rows {
		if org.Objects["Account"].Records[row.ID].Fields["Name"].String != "initial" {
			t.Fatalf("row %d was not restored", i)
		}
	}
}
