package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

const selfUpdateRejectTrigger = `
for (Account a : Trigger.new) {
	if (a.Name != null && a.Name.startsWith('bad')) {
		a.addError('synthetic rejection ' + a.Name);
	}
}
`

type selfUpdateReplayTrigger struct{ timing, body string }

func selfUpdateReplayVM(t *testing.T, triggers ...selfUpdateReplayTrigger) (*VM, []storage.Record) {
	t.Helper()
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
	for i, trigger := range triggers {
		program, err := CompileAnonymous(trigger.body)
		if err != nil {
			t.Fatal(err)
		}
		name := "SyntheticReplay" + string(rune('A'+i))
		if err := machine.RegisterTrigger(Trigger{Name: name, Object: "Account", Timing: trigger.timing, Operation: "update", Program: program}); err != nil {
			t.Fatal(err)
		}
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

// storeFlowWrites puts each Flow-written image into the store, as the Flow's
// Update Records element does before the deferred trigger replay.
func storeFlowWrites(t *testing.T, machine *VM, images ...storage.Record) {
	t.Helper()
	object := machine.Org.Objects["Account"]
	for _, image := range images {
		storedID, _, ok := storage.LookupRecordByID(object.Records, image.ID)
		if !ok {
			t.Fatalf("record %s not stored", image.ID)
		}
		object.PutRecord(storedID, image.Clone())
	}
	machine.Org.Objects["Account"] = object
}

func storedAccount(t *testing.T, machine *VM, id storage.ID) storage.Record {
	t.Helper()
	_, record, ok := storage.LookupRecordByID(machine.Org.Objects["Account"].Records, id)
	if !ok {
		t.Fatalf("record %s not stored", id)
	}
	return record
}

func renamedReplayImages(rows []storage.Record, names ...string) (prior, current []storage.Record) {
	prior = make([]storage.Record, len(rows))
	current = make([]storage.Record, len(rows))
	for i, row := range rows {
		prior[i] = row.Clone()
		current[i] = row.Clone()
		if i < len(names) {
			current[i].Fields["Name"] = storage.StringValue(names[i])
		}
	}
	return prior, current
}

// A before-update rejection of one row must not hide the rejection of a later
// row nor stop the surviving rows, and must undo the rejected rows' Flow
// writes.
func TestDeferredSelfUpdateRecordsEveryBeforeUpdateRejection(t *testing.T) {
	machine, rows := selfUpdateReplayVM(t, selfUpdateReplayTrigger{triggerTimingBefore, selfUpdateRejectTrigger})
	prior, current := renamedReplayImages(rows, "bad first", "fine", "bad third")
	storeFlowWrites(t, machine, current...)
	failures, err := machine.runAutomationUpdateTriggers("Account", current, prior, true, &Result{})
	if err != nil {
		t.Fatal(err)
	}
	if len(failures) != 3 || failures[0].Success || failures[2].Success || !failures[1].Success || failures[1].Error != "" {
		t.Fatalf("rejections were not recorded per row: %+v", failures)
	}
	if failures[0].Error == failures[2].Error {
		t.Fatalf("rows share one error: %+v", failures)
	}
	if got := storedAccount(t, machine, rows[1].ID).Fields["Name"].String; got != "fine" {
		t.Fatalf("surviving row lost its Flow write: %q", got)
	}
	for _, i := range []int{0, 2} {
		want := prior[i].Fields["Name"].String
		if got := storedAccount(t, machine, rows[i].ID).Fields["Name"].String; got != want {
			t.Fatalf("rejected row %d kept its Flow write: got %q, want %q", i, got, want)
		}
	}
	// Non-deferred callers keep the aborting behaviour.
	if _, err := machine.runAutomationUpdateTriggers("Account", current, prior, false, &Result{}); err == nil {
		t.Fatal("non-deferred before-update rejection must still abort")
	}
}

// Rows rejected in before update are rolled back before the surviving rows'
// after-update triggers run, so the survivors cannot query their Flow writes.
func TestDeferredSelfUpdateSurvivorsDoNotSeeRejectedWrites(t *testing.T) {
	machine, rows := selfUpdateReplayVM(t,
		selfUpdateReplayTrigger{triggerTimingBefore, selfUpdateRejectTrigger},
		selfUpdateReplayTrigger{triggerTimingAfter, `
Integer seen = [SELECT count() FROM Account WHERE Name LIKE 'bad%'];
if (seen > 0) {
	for (Account a : Trigger.new) {
		a.addError('survivor saw ' + seen + ' rejected writes');
	}
}
`})
	prior, current := renamedReplayImages(rows, "bad first", "fine", "bad third")
	storeFlowWrites(t, machine, current...)
	failures, err := machine.runAutomationUpdateTriggers("Account", current, prior, true, &Result{})
	if err != nil {
		t.Fatal(err)
	}
	if len(failures) != 3 || !failures[1].Success || failures[1].Error != "" {
		t.Fatalf("survivor observed rejected rows: %+v", failures)
	}
	if failures[0].Success || failures[2].Success {
		t.Fatalf("rejections lost: %+v", failures)
	}
}

// A before trigger that sets a Flow-changed field back to its original value,
// or back to null, keeps that assignment.
func TestDeferredSelfUpdateKeepsTriggerRestoredValues(t *testing.T) {
	machine, rows := selfUpdateReplayVM(t, selfUpdateReplayTrigger{triggerTimingBefore, `
for (Account a : Trigger.new) {
	if (a.Name == 'restore') {
		a.Rating = 'Original';
	} else if (a.Name == 'clear') {
		a.Rating = null;
	}
}
`})
	prior, current := renamedReplayImages(rows[:2], "restore", "clear")
	prior[0].Fields["Rating"] = storage.StringValue("Original")
	prior[1].ExplicitNulls = map[string]bool{"Rating": true}
	for i := range current {
		current[i].Fields["Rating"] = storage.StringValue("FlowSet")
		delete(current[i].ExplicitNulls, "Rating")
	}
	storeFlowWrites(t, machine, current...)
	failures, err := machine.runAutomationUpdateTriggers("Account", current, prior, true, &Result{})
	if err != nil || hasDMLFailures(failures) {
		t.Fatalf("replay failed: %+v %v", failures, err)
	}
	if got := storedAccount(t, machine, rows[0].ID).Fields["Rating"]; got.String != "Original" {
		t.Fatalf("restored value lost: %+v", got)
	}
	cleared := storedAccount(t, machine, rows[1].ID)
	if got, ok := cleared.Fields["Rating"]; ok && got.Kind != storage.ValueNull {
		t.Fatalf("restored null lost: %+v", got)
	}
}

// An exception in a surviving row's after-update trigger fails the survivors
// without discarding the earlier before-update rejections.
func TestDeferredSelfUpdateMergesSurvivorAfterException(t *testing.T) {
	machine, rows := selfUpdateReplayVM(t,
		selfUpdateReplayTrigger{triggerTimingBefore, selfUpdateRejectTrigger},
		selfUpdateReplayTrigger{triggerTimingAfter, `
throw new IllegalArgumentException('synthetic after failure');
`})
	prior, current := renamedReplayImages(rows, "bad first", "fine", "bad third")
	storeFlowWrites(t, machine, current...)
	failures, err := machine.runAutomationUpdateTriggers("Account", current, prior, true, &Result{})
	if err != nil {
		t.Fatalf("survivor exception discarded the row failures: %v", err)
	}
	if len(failures) != 3 || failures[0].Success || failures[1].Success || failures[2].Success {
		t.Fatalf("rows not all failed: %+v", failures)
	}
	if !strings.Contains(failures[0].Error, "synthetic rejection bad first") || !strings.Contains(failures[2].Error, "synthetic rejection bad third") {
		t.Fatalf("before-update rejections lost: %+v", failures)
	}
	if !strings.Contains(failures[1].Error, "synthetic after failure") {
		t.Fatalf("survivor exception not attributed: %+v", failures[1])
	}
}

// Replaying a historical image must write only the fields its triggers
// changed: a field both images hold at its original value keeps the store's
// later value.
func TestDeferredSelfUpdateReplayKeepsLaterFieldUpdates(t *testing.T) {
	machine, rows := selfUpdateReplayVM(t, selfUpdateReplayTrigger{triggerTimingAfter, selfUpdateRejectTrigger})
	prior := rows[0].Clone()
	prior.Fields["Rating"] = storage.StringValue("Original")
	current := prior.Clone()
	current.Fields["Name"] = storage.StringValue("renamed")
	// The Flow write, then a later write to a field the replayed update never
	// touched.
	later := current.Clone()
	later.Fields["Rating"] = storage.StringValue("Later")
	storeFlowWrites(t, machine, later)
	if _, err := machine.runAutomationUpdateTriggers("Account", []storage.Record{current}, []storage.Record{prior}, true, &Result{}); err != nil {
		t.Fatal(err)
	}
	got := storedAccount(t, machine, rows[0].ID)
	if got.Fields["Name"].String != "renamed" {
		t.Fatalf("Flow write lost: %+v", got.Fields["Name"])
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
