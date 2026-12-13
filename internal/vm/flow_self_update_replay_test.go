package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func selfUpdateReplayVM(t *testing.T, timing string) (*VM, []storage.Record) {
	t.Helper()
	trigger, err := CompileAnonymous(`
for (Account a : Trigger.new) {
	if (a.Name != null && a.Name.startsWith('bad')) {
		a.addError('synthetic rejection ' + a.Name);
	}
}
`)
	if err != nil {
		t.Fatal(err)
	}
	setup, err := CompileAnonymous(`
insert new List<Account>{new Account(Name = 'one'), new Account(Name = 'two'), new Account(Name = 'three')};
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["Rating"] = storage.Field{APIName: "Rating", Type: storage.FieldString}
	org.Objects["Account"] = account
	machine.SetOrg(&org)
	if err := machine.RegisterTrigger(Trigger{Name: "SyntheticReject", Object: "Account", Timing: timing, Operation: "update", Program: trigger}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(setup); err != nil {
		t.Fatal(err)
	}
	var rows []storage.Record
	for _, record := range machine.Org.Objects["Account"].Records {
		rows = append(rows, record.Clone())
	}
	if len(rows) != 3 {
		t.Fatalf("setup produced %d rows", len(rows))
	}
	for i := range rows {
		rows[i].Object = "Account"
	}
	return machine, rows
}

// A before-update rejection of one row must not hide the rejection of a later
// row nor stop the surviving rows.
func TestDeferredSelfUpdateRecordsEveryBeforeUpdateRejection(t *testing.T) {
	machine, rows := selfUpdateReplayVM(t, triggerTimingBefore)
	prior := make([]storage.Record, len(rows))
	current := make([]storage.Record, len(rows))
	for i, row := range rows {
		prior[i] = row.Clone()
		current[i] = row.Clone()
	}
	current[0].Fields["Name"] = storage.StringValue("bad first")
	current[1].Fields["Name"] = storage.StringValue("fine")
	current[2].Fields["Name"] = storage.StringValue("bad third")
	failures, err := machine.runAutomationUpdateTriggers("Account", current, prior, true, &Result{})
	if err != nil {
		t.Fatal(err)
	}
	if len(failures) != 3 || failures[0].Success || failures[2].Success || failures[1].Error != "" {
		t.Fatalf("rejections were not recorded per row: %+v", failures)
	}
	if failures[0].Error == failures[2].Error {
		t.Fatalf("rows share one error: %+v", failures)
	}
	_, stored, _ := storage.LookupRecordByID(machine.Org.Objects["Account"].Records, rows[1].ID)
	if stored.Fields["Name"].String != "fine" {
		t.Fatalf("surviving row was not replayed: %+v", stored.Fields["Name"])
	}
	_, rejected, _ := storage.LookupRecordByID(machine.Org.Objects["Account"].Records, rows[2].ID)
	if rejected.Fields["Name"].String == "bad third" {
		t.Fatal("rejected row was stored")
	}
	// Non-deferred callers keep the aborting behaviour.
	if _, err := machine.runAutomationUpdateTriggers("Account", current, prior, false, &Result{}); err == nil {
		t.Fatal("non-deferred before-update rejection must still abort")
	}
}

// Replaying a historical image must write only the fields it changed.
func TestDeferredSelfUpdateReplayKeepsLaterFieldUpdates(t *testing.T) {
	machine, rows := selfUpdateReplayVM(t, triggerTimingAfter)
	prior := rows[0].Clone()
	current := rows[0].Clone()
	current.Fields["Name"] = storage.StringValue("renamed")
	// A later write to a field the replayed update never touched.
	object := machine.Org.Objects["Account"]
	_, stored, _ := storage.LookupRecordByID(object.Records, rows[0].ID)
	stored = stored.Clone()
	stored.Fields["Rating"] = storage.StringValue("Later")
	object.PutRecord(rows[0].ID, stored)
	machine.Org.Objects["Account"] = object
	current.Fields["Rating"] = prior.Fields["Rating"]
	if _, err := machine.runAutomationUpdateTriggers("Account", []storage.Record{current}, []storage.Record{prior}, true, &Result{}); err != nil {
		t.Fatal(err)
	}
	_, got, _ := storage.LookupRecordByID(machine.Org.Objects["Account"].Records, rows[0].ID)
	if got.Fields["Name"].String != "renamed" {
		t.Fatalf("changed field not replayed: %+v", got.Fields["Name"])
	}
	if got.Fields["Rating"].String != "Later" {
		t.Fatalf("replay clobbered a later update: %+v", got.Fields["Rating"])
	}
}

// A rejection that belongs to a record the save did not write (a nested
// Flow's own record) must stay an error, not be attributed to a saved row.
func TestProcessFailureDMLResultsIgnoresForeignRecordRejection(t *testing.T) {
	saved := []dml.Result{{Success: true, ID: "001000000000001"}, {Success: true, ID: "001000000000002"}}
	records := []storage.Record{{ID: "001000000000001"}, {ID: "001000000000002"}}
	foreign := &dml.ProcessFailure{
		Result:     dml.Result{Error: "synthetic"},
		Failed:     map[storage.ID]bool{"001000000000009": true},
		RowResults: map[storage.ID]dml.Result{"001000000000009": {Error: "synthetic"}},
	}
	if _, ok := processFailureDMLResults("update", saved, records, foreign); ok {
		t.Fatal("foreign rejection was attributed to the saved rows")
	}
	own := &dml.ProcessFailure{
		Result:     dml.Result{Error: "own"},
		Failed:     map[storage.ID]bool{"001000000000002": true},
		RowResults: map[storage.ID]dml.Result{"001000000000002": {Error: "own"}},
	}
	got, ok := processFailureDMLResults("update", saved, records, own)
	if !ok || !got[0].Success || got[1].Success || got[1].Error != "own" {
		t.Fatalf("own rejection misattributed: %+v ok=%v", got, ok)
	}
}
