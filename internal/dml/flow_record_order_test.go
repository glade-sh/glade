package dml

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A flow element that finds records by its criteria goes through them in one
// order. The records of an object are a Go map.
func TestFlowElementsTakeRecordsInOneOrder(t *testing.T) {
	same := []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "same"}}
	setup := func(t *testing.T) (*Engine, []storage.ID) {
		org := testOrg()
		engine := NewEngine(&org)
		var records []storage.Record
		for range 12 {
			records = append(records, storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("same")}})
		}
		var ids []storage.ID
		for _, result := range engine.Insert(records) {
			if !result.Success {
				t.Fatal(result)
			}
			ids = append(ids, result.ID)
		}
		return &engine, ids
	}
	observed := func(engine *Engine, operation string) *[]storage.ID {
		var seen []storage.ID
		engine.ChangeObserver = func(op string, before, after storage.Record) {
			if op != operation {
				return
			}
			if after.ID != "" {
				before = after
			}
			seen = append(seen, before.ID)
		}
		return &seen
	}
	for name, run := range map[string]func(engine *Engine) ([]storage.ID, error){
		"get all": func(engine *Engine) ([]storage.ID, error) {
			records, _, err := engine.flowRecordLookupRecords(storage.FlowRecordLookup{Name: "Get", ObjectName: "Account", Criteria: same}, storage.Record{}, storage.ObjectDefinition{}, newFlowFrame())
			return flowRecordIDs(records), err
		},
		"get all by an equal field": func(engine *Engine) ([]storage.ID, error) {
			records, _, err := engine.flowRecordLookupRecords(storage.FlowRecordLookup{Name: "Get", ObjectName: "Account", Criteria: same, SortField: "Name", SortOrder: "Asc"}, storage.Record{}, storage.ObjectDefinition{}, newFlowFrame())
			return flowRecordIDs(records), err
		},
		"get the first": func(engine *Engine) ([]storage.ID, error) {
			records, _, err := engine.flowRecordLookupRecords(storage.FlowRecordLookup{Name: "Get", ObjectName: "Account", Criteria: same, GetFirstRecordOnly: true}, storage.Record{}, storage.ObjectDefinition{}, newFlowFrame())
			return flowRecordIDs(records), err
		},
		"update": func(engine *Engine) ([]storage.ID, error) {
			seen := observed(engine, "UPDATE")
			_, err := engine.executeFlowRecordUpdate(storage.FlowRecordUpdate{Name: "Update", ObjectName: "Account", Criteria: same,
				InputAssignments: []storage.WorkflowFieldUpdate{{Name: "Name", Field: "Name", LiteralValue: "other"}}}, storage.Record{}, storage.ObjectDefinition{}, newFlowFrame())
			return *seen, err
		},
		"delete": func(engine *Engine) ([]storage.ID, error) {
			seen := observed(engine, "DELETE")
			_, err := engine.executeFlowRecordDelete(storage.FlowRecordDelete{Name: "Delete", ObjectName: "Account", Criteria: same}, storage.Record{}, storage.ObjectDefinition{}, newFlowFrame())
			return *seen, err
		},
	} {
		t.Run(name, func(t *testing.T) {
			for round := range 20 {
				engine, want := setup(t)
				if name == "get the first" {
					want = want[:1]
				}
				got, err := run(engine)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(got, want) {
					t.Fatalf("round %d: records %v\nwant %v", round, got, want)
				}
			}
		})
	}
}

// Whether a criterion that Glade does not support fails the element or a record
// comes first depends on the records, not on the walk over them.
func TestFirstFlowRecordBesideAnUnsupportedCriterion(t *testing.T) {
	lookup := storage.FlowRecordLookup{Name: "Get", ObjectName: "Account", GetFirstRecordOnly: true, CriteriaLogic: "or", Criteria: []storage.WorkflowCriteriaItem{
		{Field: "Name", Operation: "equals", Value: "same"}, {Field: "Name", Operation: "NoSuchOperation", Value: "x"},
	}}
	for _, tc := range []struct {
		name  string
		fails bool
	}{{"same", false}, {"other", true}} {
		for round := range 20 {
			org := testOrg()
			engine := NewEngine(&org)
			var records []storage.Record
			for i := range 12 {
				name := tc.name
				if i > 0 {
					name = map[bool]string{true: "same", false: "other"}[i%2 == 0]
				}
				records = append(records, storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(name)}})
			}
			first := engine.Insert(records)[0].ID
			found, _, err := engine.flowRecordLookupRecords(lookup, storage.Record{}, storage.ObjectDefinition{}, newFlowFrame())
			if tc.fails && err == nil || !tc.fails && (err != nil || len(found) != 1 || found[0].ID != first) {
				t.Fatalf("first record %q, round %d: %v, %v", tc.name, round, flowRecordIDs(found), err)
			}
		}
	}
}

func TestFlowLookupRecordAccessPass(t *testing.T) {
	org := testOrg()
	e := NewEngine(&org)
	e.RecordCreations = &RecordCreations{}
	for _, name := range []string{"first", "second"} {
		if result := e.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(name)}}})[0]; !result.Success {
			t.Fatal(result)
		}
	}
	opened, closed, reads := 0, 0, 0
	e.SetRecordAccessPass(func() func() {
		opened++
		return func() { closed++ }
	})
	e.UserModeRecordVisible = func(_ string, r storage.Record) bool {
		if opened != closed+1 {
			t.Fatal("visibility outside the read pass")
		}
		reads++
		return true
	}
	frame := newFlowFrame()
	frame.userMode = true
	for i := 1; i <= 2; i++ {
		rows, _, err := e.flowRecordLookupRecords(storage.FlowRecordLookup{Name: "Get", ObjectName: "Account"}, storage.Record{}, storage.ObjectDefinition{}, frame)
		if err != nil || len(rows) != 2 || opened != i || closed != i || reads != 2*i {
			t.Fatalf("rows=%d opened=%d closed=%d reads=%d err=%v", len(rows), opened, closed, reads, err)
		}
	}
}
