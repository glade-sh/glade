package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The last row is visible to the first after-save interview in this batch.
func TestFlowCompositeSaveSeesAllRows(t *testing.T) {
	needsApexInSaves(t)
	for _, all := range []bool{false, true} {
		org := testOrg()
		a := org.Objects["Account"]
		a.Definition.FlowRules = []storage.FlowRule{{
			Name: "ReadSibling", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
			Steps: []storage.FlowStep{
				{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Sibling", ObjectName: "Account", GetFirstRecordOnly: true, StoreOutputAutomatically: true, Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "last"}}}},
				{Kind: "fieldUpdate", FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "Description", SourceField: "Sibling.Name"}}},
			},
		}}
		org.Objects["Account"] = a
		rows := stagingRows(t, stagingPost(New(&org), http.MethodPost, "/composite/sobjects", stagingInsertBody(all, "first", "last")))
		if len(rows) != 2 || rows[0]["success"] != true || rows[1]["success"] != true {
			t.Fatalf("allOrNone=%v: %v", all, rows)
		}
		for _, row := range rows {
			record := org.Objects["Account"].Records[storage.ID(row["id"].(string))]
			if got := record.Fields["Description"].String; got != "last" {
				t.Errorf("allOrNone=%v: %s saw %q", all, record.Fields["Name"].String, got)
			}
		}
	}
}

// A before-save lookup cannot see a sibling until its batch has finished.
func TestFlowBulkSaveSeesEarlierBatch(t *testing.T) {
	needsApexInSaves(t)
	org := testOrg()
	a := org.Objects["Account"]
	a.Definition.FlowRules = []storage.FlowRule{{
		Name: "ReadPrevious", Active: true, TriggerType: "RecordBeforeSave", RecordTriggerType: "Create",
		Steps: []storage.FlowStep{
			{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Sibling", ObjectName: "Account", GetFirstRecordOnly: true, StoreOutputAutomatically: true, Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "first"}}}},
			{Kind: "fieldUpdate", FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "Description", SourceField: "Sibling.Name"}}},
		},
	}}
	org.Objects["Account"] = a
	handler := New(&org)
	job := createBulkV1TestJob(t, handler, "insert", "Account", "")
	csv := "Name\nfirst\n" + strings.Repeat("middle\n", 199) + "last\n"
	reply := httptest.NewRecorder()
	handler.ServeHTTP(reply, httptest.NewRequest(http.MethodPost, bulkV1TestPath+"/job/"+job+"/batch", strings.NewReader(csv)))
	records := org.Objects["Account"].Records
	if reply.Code != http.StatusCreated || len(records) != 201 {
		t.Fatalf("status %d, saved %d: %s", reply.Code, len(records), reply.Body.String())
	}
	for _, r := range records {
		name := r.Fields["Name"].String
		if got := r.Fields["Description"].String; (got == "first") != (name == "last") {
			t.Fatalf("%s saw %q", name, got)
		}
	}
}
