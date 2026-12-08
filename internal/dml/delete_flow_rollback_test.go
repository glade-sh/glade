package dml

import (
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPartialDeletePublishesOnlyCommittedChanges(t *testing.T) {
	org := testOrg()
	engine := NewEngine(&org)
	seeds := engine.Insert([]storage.Record{
		{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Blocked")}},
		{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Allowed")}},
	})
	if !seeds[0].Success || !seeds[1].Success {
		t.Fatalf("seed Accounts: %+v", seeds)
	}
	blocked, allowed := seeds[0].ID, seeds[1].ID
	account := org.Objects["Account"]
	account.Definition.FlowRules = []storage.FlowRule{{
		Name: "RejectDelete", APIVersion: "67.0", Active: true,
		TriggerType: "RecordBeforeDelete", RecordTriggerType: "Delete",
		Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "Blocked"}},
		Steps: []storage.FlowStep{
			{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{
				Name: "CreateMarker", ObjectName: "Account",
				InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "Rollback marker"}},
			}},
			{Kind: "customError", CustomError: storage.FlowCustomError{
				Name: "Reject", Messages: []storage.FlowCustomErrorMessage{{Message: "Delete rejected by Flow"}},
			}},
		},
	}}
	org.Objects["Account"] = account

	type notification struct {
		operation     string
		before, after storage.ID
	}
	var notifications []notification
	engine.ChangeObserver = func(operation string, before, after storage.Record) {
		notifications = append(notifications, notification{operation, before.ID, after.ID})
	}
	deleted := engine.Delete([]storage.Record{{Object: "Account", ID: blocked}, {Object: "Account", ID: allowed}})
	if deleted[0].Success || !strings.Contains(deleted[0].Error, "Delete rejected by Flow") || !deleted[1].Success {
		t.Fatalf("delete results: %+v", deleted)
	}
	records := org.Objects["Account"].Records
	if len(records) != 2 || records[blocked].System.IsDeleted || !records[allowed].System.IsDeleted {
		t.Fatalf("unexpected Account state after delete: %+v", records)
	}
	want := []notification{{operation: "DELETE", before: allowed}}
	if !slices.Equal(notifications, want) {
		t.Errorf("notifications = %+v, want %+v", notifications, want)
	}
}
