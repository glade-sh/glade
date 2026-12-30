package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The last row is visible to the first after-save interview in this batch.
func TestFlowCompositeSaveSeesAllRows(t *testing.T) {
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

// The flow of each row deletes shared records by a filter. The interviews of one save find
// them together, so no row is refused. NATIVE flow-same-record-twice/org.tsv
// FwTwiceTest.EachFilter_atomic, _partial istest 50.0 62.0 67.0 68.0: ok x3, for an insert
// from Apex; a request has no row.
func TestFlowDeletesSharedRecordsOnceOnEveryRoute(t *testing.T) {
	for _, route := range []string{"insert", "upsert", "restricted insert", "restricted upsert"} {
		for _, all := range []bool{false, true} {
			f := signedInServer(t, "Standard User", "68.0", 1)
			if !strings.HasPrefix(route, "restricted") {
				f.actor = ""
			}
			org := f.s.Org
			entry := org.Objects["Entry__c"]
			entry.Definition = entry.Definition.Clone()
			key := entry.Definition.Fields["Visible__c"]
			key.ExternalID = true
			entry.Definition.Fields["Visible__c"] = key
			entry.Definition.FlowRules = []storage.FlowRule{{
				Name: "DropShared", APIVersion: "62.0", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
				Steps: []storage.FlowStep{{Kind: "recordDelete", RecordDelete: storage.FlowRecordDelete{Name: "Drop", ObjectName: "Vault__c", Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "shared"}}}}},
			}}
			org.Objects["Entry__c"] = entry
			org.IDSequences["Entry__c"] = uint64(len(entry.Records))
			vault := org.Objects["Vault__c"]
			if vault.Records == nil {
				vault.Records = map[storage.ID]storage.Record{}
			}
			id := storage.ID(vault.Definition.KeyPrefix + "000000000001AAA")
			vault.Records[id] = storage.Record{Object: "Vault__c", ID: id, Fields: map[string]storage.Value{"Name": storage.StringValue("shared")}}
			org.Objects["Vault__c"] = vault
			method, path := "POST", "composite/sobjects"
			if strings.HasSuffix(route, "upsert") {
				method, path = "PATCH", "composite/sobjects/Entry__c/Visible__c"
			}
			w := f.request(method, path, fmt.Sprintf(`{"allOrNone":%t,"records":[{"attributes":{"type":"Entry__c"},"Name":"a","Visible__c":"k1"},{"attributes":{"type":"Entry__c"},"Name":"b","Visible__c":"k2"}]}`, all))
			if rows := stagingRows(t, w); len(rows) != 2 || rows[0]["success"] != true || rows[1]["success"] != true {
				t.Errorf("%s, allOrNone=%t: HTTP %d: %s", route, all, w.Code, w.Body)
			}
			if live := org.Objects["Vault__c"].Records[id]; live.ID != "" && !live.System.IsDeleted {
				t.Errorf("%s, allOrNone=%t: the shared record is still there", route, all)
			}
		}
	}
}
