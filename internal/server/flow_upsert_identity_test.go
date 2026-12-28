package server

import (
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A flow must not turn an upsert with another object's Id into an insert.
func TestBulkUpsertRetainsSuppliedID(t *testing.T) {
	for _, trigger := range []string{"", "RecordBeforeSave", "RecordAfterSave"} {
		t.Run("flow"+trigger, func(t *testing.T) {
			org := stagingOrg(t, 1)
			obj := org.Objects["Account"]
			obj.Definition.FlowRules = nil
			if trigger != "" {
				obj.Definition.FlowRules = []storage.FlowRule{{Name: "SaveAccount", Active: true, TriggerType: trigger, RecordTriggerType: "CreateAndUpdate",
					Steps: []storage.FlowStep{{Kind: "fieldUpdate", FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "Description", LiteralValue: "saved"}}}},
				}}
			}
			org.Objects["Account"] = obj
			handler := New(&org)
			job := createBulkV1TestJob(t, handler, "upsert", "Account", "Id")
			batch := uploadBulkV1TestBatch(t, handler, job, "Id,Name\n003000000000001,wrong\n001000000000001,changed\n,added\n")
			result := httptest.NewRecorder()
			handler.ServeHTTP(result, httptest.NewRequest(http.MethodGet, bulkV1TestPath+"/job/"+job+"/batch/"+batch+"/result", nil))
			rows, err := csv.NewReader(result.Body).ReadAll()
			if err != nil || len(rows) != 4 || len(rows[1]) != 4 || rows[1][1] != "false" || rows[1][3] == "" ||
				rows[2][1] != "true" || rows[2][2] != "false" || rows[3][1] != "true" || rows[3][2] != "true" {
				t.Errorf("upsert results %v, error %v", rows, err)
			}
			records := org.Objects["Account"].Records
			if len(records) != 2 || records["001000000000001"].Fields["Name"].String != "changed" {
				t.Fatalf("saved %d accounts, expected one update and one insert", len(records))
			}
			for _, row := range records {
				if row.Fields["Name"].String == "wrong" {
					t.Error("inserted an account with a contact Id")
				}
			}
		})
	}
}
