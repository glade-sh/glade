package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Only the reader changes. The second pass must see the new recipient.
func flowDeleteShareScan(tb testing.TB, n int, check bool) func() {
	tb.Helper()
	org := testDataOrg()
	rows := storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Folder__c", SharingModel: "Private", Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}}}, Records: make(map[storage.ID]storage.Record)}
	shares := storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Folder__Share"}, Records: make(map[storage.ID]storage.Record)}
	for i := range n {
		id := storage.ID(fmt.Sprintf("row%05d", i))
		rows.PutRecord(id, storage.Record{Object: "Folder__c", ID: id, System: storage.SystemFields{OwnerID: "owner"}, Fields: map[string]storage.Value{"Name": storage.StringValue("other")}})
		shares.PutRecord(id, storage.Record{Object: "Folder__Share", ID: id, Fields: map[string]storage.Value{
			"ParentId": storage.IDValue(id), "UserOrGroupId": storage.IDValue("recipient"), "AccessLevel": storage.StringValue("Read"),
		}})
	}
	org.Objects["Folder__c"], org.Objects["Folder__Share"] = rows, shares
	child := storage.FlowRule{Name: "Remove", Active: true, ProcessType: "AutoLaunchedFlow", Steps: []storage.FlowStep{{Kind: "recordDelete", RecordDelete: storage.FlowRecordDelete{
		Name: "DeleteMatches", ObjectName: "Folder__c", Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "absent"}},
	}}}}
	org.Metadata.Flows = []storage.FlowRule{child}
	rule := storage.FlowRule{Name: "Relay", Active: true, RunInMode: "SystemModeWithSharing", Steps: []storage.FlowStep{{Kind: "subflow", Subflow: storage.FlowSubflow{Name: "Run", FlowName: child.Name}}}}
	machine := New(nil)
	machine.SetOrg(&org)
	engine := machine.newDMLEngine(&Result{})
	visits, visible := 0, 0
	reader := "other"
	var pass *recordAccessPass
	engine.SharingRecordVisible = func(name string, row storage.Record) bool {
		visits++
		if check {
			if machine.recordAccess == nil || pass != nil && pass != machine.recordAccess {
				tb.Fatal("delete candidates must share one access pass")
			}
			pass = machine.recordAccess
		}
		ok := machine.currentUserHasDirectCustomShare(name, row.ID, reader, false)
		if ok {
			visible++
		}
		return ok
	}
	engine.FlowDML = func(string, []storage.Record, dml.Options) ([]dml.Result, error) {
		tb.Fatal("unmatched delete reached DML")
		return nil, nil
	}
	return func() {
		visits, visible, pass = 0, 0, nil
		if err := engine.RunAutolaunchedFlow(rule, dml.FlowInterviewInput{InterviewStart: true}); !dml.FlowDeleteFoundNothing(err) {
			tb.Fatalf("a delete that finds nothing is a fault (flow_in_not_in/org.tsv, 1.del rows never), got %v", err)
		}
		want := 0
		if reader == "recipient" {
			want = n
		}
		if visits != n || visible != want || machine.recordAccess != nil {
			tb.Fatalf("visits=%d visible=%d want=%d pass open=%t", visits, visible, want, machine.recordAccess != nil)
		}
		if check {
			reader = "recipient"
		}
	}
}

func TestFlowDeleteSharePass(t *testing.T) {
	scan := flowDeleteShareScan(t, 10000, true)
	scan()
	scan()
}

func BenchmarkFlowDeleteSharePass(b *testing.B) {
	scan := flowDeleteShareScan(b, 10000, false)
	b.ReportAllocs()
	for b.Loop() {
		scan()
	}
}
