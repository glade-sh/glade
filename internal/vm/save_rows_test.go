package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func TestSummaryFailureSlotsAcrossViews(t *testing.T) {
	good := dml.Result{Success: true}
	bad := dml.Result{Error: "refused", StatusCode: "FIELD_CUSTOM_VALIDATION_EXCEPTION"}
	var failures []saveFailure
	rows := saveRows{}.chunk(200, 205)
	rows = rows.survivors([]dml.Result{good, bad, good, good, good}, "preflight", &failures)
	rows = rows.chunk(1, 4)
	before := rows.survivors([]dml.Result{good, bad, good}, "before trigger", &failures)
	after := before.survivors([]dml.Result{bad, good}, "write", &failures)
	after.survivors([]dml.Result{bad}, "after trigger", &failures)
	if len(failures) != 4 {
		t.Fatal(failures)
	}
	for i, want := range []int{201, 203, 202, 204} {
		if failures[i].slot != want || len(failures[i].errors) != 1 || failures[i].errors[0].Message != "refused" {
			t.Fatal(failures)
		}
	}
	if rows.slot(0) != 202 || failures[3].stage != "after trigger" {
		t.Fatal("lost original slots or failure stage")
	}
}

func TestSummaryMoveKeepsBothRefusalSources(t *testing.T) {
	org := summaryValidationScopeOrg(false)
	machine := New(nil)
	machine.SetOrg(&org)
	engine := dml.NewEngine(&org)
	const oldID storage.ID = "001000000000001"
	const newID storage.ID = "001000000000002"
	const childID storage.ID = "a05000000000001"
	line := func(parent storage.ID) storage.Record {
		return storage.Record{Object: "Line__c", ID: childID, Fields: map[string]storage.Value{"Account__c": storage.IDValue(parent)}}
	}
	for _, id := range []storage.ID{oldID, newID} {
		refused := summaryRefusals{sources: saveRows{slots: []int{203}}}
		refused.add("Account", map[storage.ID]dml.Result{storage.IDIdentityKey(id): {Error: "refused", StatusCode: "FIELD_CUSTOM_VALIDATION_EXCEPTION"}})
		out := machine.refuseChildren(&engine, "update", &refused, []storage.Record{line(newID)}, []storage.Record{line(oldID)}, []dml.Result{{Success: true, ID: childID}})
		if out[0].Success || !out[0].RefusedByParent || len(refused.failures) != 1 {
			t.Fatalf("results %v causes %v", out, refused.failures)
		}
		origin := refused.failures[0]
		if origin.slot != 203 || origin.detail != childID || !storage.IDsEqual(origin.parent, id) || origin.field != "Account__c" {
			t.Fatal(origin)
		}
	}
}
