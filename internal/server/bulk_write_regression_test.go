package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func completeBulkWriteJob(t *testing.T, s *Server, root, spec, data string) string {
	t.Helper()
	base := root + "/jobs/ingest"
	rec := fieldServiceRouteRequest(s, http.MethodPost, base, "application/json", spec)
	var job struct{ ID string }
	if err := json.Unmarshal(rec.Body.Bytes(), &job); rec.Code != http.StatusOK || err != nil || job.ID == "" {
		t.Fatalf("create job: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
	}
	path := base + "/" + job.ID
	rec = fieldServiceRouteRequest(s, http.MethodPut, path+"/batches", "text/csv", data)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload job: HTTP %d, %s", rec.Code, rec.Body)
	}
	rec = fieldServiceRouteRequest(s, http.MethodPatch, path, "application/json", `{"state":"UploadComplete"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("close job: HTTP %d, %s", rec.Code, rec.Body)
	}
	return path
}

func readBulkWriteResult(t *testing.T, s *Server, path string) [][]string {
	t.Helper()
	rec := fieldServiceRouteRequest(s, http.MethodGet, path, "", "")
	rows, err := csv.NewReader(strings.NewReader(rec.Body.String())).ReadAll()
	if rec.Code != http.StatusOK || err != nil {
		t.Fatalf("read result: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
	}
	return rows
}

func TestPartialDeleteRollsBackBlockedCascade(t *testing.T) {
	const blocked = "001000000000901"
	const allowed = "001000000000902"
	const child = "003000000000901"
	for _, route := range []string{"bulk", "composite"} {
		t.Run(route, func(t *testing.T) {
			org := testOrg()
			addAccountForTest(&org, blocked, "Blocked")
			addAccountForTest(&org, allowed, "Allowed")
			org.Objects["Contact"] = storage.ObjectState{
				Definition: storage.ObjectDefinition{APIName: "Contact", KeyPrefix: "003",
					Relations: []storage.Relationship{{Field: "AccountId", ParentObjects: []string{"Account"}, CascadeDelete: true}}},
			}
			seedFieldServiceLookup(&org, "Contact", child, "AccountId", blocked)
			org.Objects["Blocker__c"] = storage.ObjectState{
				Definition: storage.ObjectDefinition{APIName: "Blocker__c", KeyPrefix: "a00",
					Relations: []storage.Relationship{{Field: "Contact__c", ParentObjects: []string{"Contact"}, RestrictedDelete: true}}},
			}
			seedFieldServiceLookup(&org, "Blocker__c", "a00000000000901", "Contact__c", child)
			s := New(&org)
			t.Cleanup(func() { s.Close() })

			if route == "bulk" {
				path := completeBulkWriteJob(t, s, serverTestDataPath, `{"object":"Account","operation":"delete"}`, "Id\n"+blocked+"\n"+allowed+"\n")
				failed := readBulkWriteResult(t, s, path+"/failedResults")
				if len(failed) != 2 || failed[1][2] != blocked || !strings.HasPrefix(failed[1][1], "DELETE_FAILED:") {
					t.Fatalf("failed results = %q", failed)
				}
				succeeded := readBulkWriteResult(t, s, path+"/successfulResults")
				if len(succeeded) != 2 || succeeded[1][2] != allowed {
					t.Fatalf("successful results = %q", succeeded)
				}
			} else {
				path := serverTestDataPath + "/composite/sobjects?ids=" + blocked + "," + allowed + "&allOrNone=false"
				rec := fieldServiceRouteRequest(s, http.MethodDelete, path, "", "")
				var rows []struct {
					Success bool
					Errors  []struct{ StatusCode string }
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &rows); rec.Code != http.StatusOK || err != nil ||
					len(rows) != 2 || rows[0].Success || len(rows[0].Errors) != 1 || rows[0].Errors[0].StatusCode != "DELETE_FAILED" || !rows[1].Success {
					t.Fatalf("collection delete: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
				}
			}

			if org.Objects["Account"].Records[blocked].System.IsDeleted || org.Objects["Contact"].Records[child].System.IsDeleted {
				t.Error("blocked parent or its cascade child was deleted")
			}
			if !org.Objects["Account"].Records[allowed].System.IsDeleted {
				t.Error("independent parent was not deleted")
			}
		})
	}
}

func TestPartialDeleteRollsBackRejectedFlow(t *testing.T) {
	const blocked = "001000000000901"
	const allowed = "001000000000902"
	const rejection = "Delete rejected by Flow"
	for _, route := range []string{"bulk", "composite"} {
		t.Run(route, func(t *testing.T) {
			org := testOrg()
			addAccountForTest(&org, blocked, "Blocked")
			addAccountForTest(&org, allowed, "Allowed")
			account := org.Objects["Account"]
			account.Definition.FlowRules = []storage.FlowRule{{
				Name: "RejectDelete", Active: true, TriggerType: "RecordBeforeDelete", RecordTriggerType: "Delete",
				Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "Blocked"}},
				Steps: []storage.FlowStep{
					{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{
						Name: "CreateAccount", ObjectName: "Account",
						InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "Leaked"}},
					}},
					{Kind: "customError", CustomError: storage.FlowCustomError{
						Name: "Reject", Messages: []storage.FlowCustomErrorMessage{{Message: rejection}},
					}},
				},
			}}
			org.Objects["Account"] = account
			s := New(&org)
			t.Cleanup(func() { s.Close() })

			if route == "bulk" {
				path := completeBulkWriteJob(t, s, serverTestDataPath, `{"object":"Account","operation":"delete"}`, "Id\n"+blocked+"\n"+allowed+"\n")
				failed := readBulkWriteResult(t, s, path+"/failedResults")
				if len(failed) != 2 || failed[1][2] != blocked || !strings.Contains(failed[1][1], rejection) {
					t.Fatalf("failed results = %q", failed)
				}
				successful := readBulkWriteResult(t, s, path+"/successfulResults")
				if len(successful) != 2 || successful[1][2] != allowed {
					t.Fatalf("successful results = %q", successful)
				}
			} else {
				path := serverTestDataPath + "/composite/sobjects?ids=" + blocked + "," + allowed + "&allOrNone=false"
				rec := fieldServiceRouteRequest(s, http.MethodDelete, path, "", "")
				var rows []struct {
					Success bool
					Errors  []struct{ Message string }
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &rows); rec.Code != http.StatusOK || err != nil ||
					len(rows) != 2 || rows[0].Success || len(rows[0].Errors) != 1 ||
					!strings.Contains(rows[0].Errors[0].Message, rejection) || !rows[1].Success {
					t.Fatalf("collection delete: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
				}
			}

			records := org.Objects["Account"].Records
			if len(records) != 2 || records[blocked].System.IsDeleted || !records[allowed].System.IsDeleted {
				t.Fatalf("got %d Accounts, blocked deleted: %t, allowed deleted: %t", len(records), records[blocked].System.IsDeleted, records[allowed].System.IsDeleted)
			}
		})
	}
}

func TestPartialDeleteSeesRelationshipsCreatedByFlow(t *testing.T) {
	const first = storage.ID("001000000000901")
	const second = storage.ID("001000000000902")
	const childObject = "FlowChild__c"
	for _, route := range []string{"bulk", "composite", "apex"} {
		for _, rel := range []storage.Relationship{
			{RestrictedDelete: true},
			{CascadeDelete: true},
			{SetNullOnDelete: true},
		} {
			rel.Field = "Parent__c"
			rel.ParentObjects = []string{"Account"}
			behavior := "set-null"
			if rel.RestrictedDelete {
				behavior = "restrict"
			} else if rel.CascadeDelete {
				behavior = "cascade"
			}
			for _, target := range []storage.ID{first, second} {
				t.Run(fmt.Sprintf("%s/%s/parent-%s", route, behavior, target), func(t *testing.T) {
					org := testOrg()
					addAccountForTest(&org, first, "Create child on delete")
					addAccountForTest(&org, second, "Independent row")
					account := org.Objects["Account"]
					account.Definition.FlowRules = []storage.FlowRule{{
						Name: "LinkChildOnDelete", Active: true, TriggerType: "RecordBeforeDelete", RecordTriggerType: "Delete",
						Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "Create child on delete"}},
						Steps: []storage.FlowStep{{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{
							Name: "CreateChild", ObjectName: childObject,
							InputAssignments: []storage.WorkflowFieldUpdate{
								{Field: "Name", LiteralValue: "Created by Flow"},
								{Field: rel.Field, LiteralValue: string(target)},
							},
						}}},
					}}
					org.Objects["Account"] = account
					org.Objects[childObject] = storage.ObjectState{Definition: storage.ObjectDefinition{
						APIName: childObject, KeyPrefix: "a00",
						Fields: map[string]storage.Field{
							"Name":    {APIName: "Name", Type: storage.FieldString, Required: true},
							rel.Field: {APIName: rel.Field, Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
						},
						Relations: []storage.Relationship{rel},
					}}
					s := New(&org)
					t.Cleanup(func() { s.Close() })
					firstSuccess := !rel.RestrictedDelete || target != first
					secondSuccess := !rel.RestrictedDelete || target != second
					switch route {
					case "bulk":
						path := completeBulkWriteJob(t, s, serverTestDataPath, `{"object":"Account","operation":"delete"}`, "Id\n"+string(first)+"\n"+string(second)+"\n")
						failed := readBulkWriteResult(t, s, path+"/failedResults")
						successful := readBulkWriteResult(t, s, path+"/successfulResults")
						if rel.RestrictedDelete {
							if len(failed) != 2 || failed[1][2] != string(target) || !strings.HasPrefix(failed[1][1], "DELETE_FAILED:") || len(successful) != 2 {
								t.Fatalf("successful = %q, failed = %q", successful, failed)
							}
						} else if len(failed) != 1 || len(successful) != 3 {
							t.Fatalf("successful = %q, failed = %q", successful, failed)
						}
					case "composite":
						path := serverTestDataPath + "/composite/sobjects?ids=" + string(first) + "," + string(second) + "&allOrNone=false"
						rec := fieldServiceRouteRequest(s, http.MethodDelete, path, "", "")
						var rows []dml.Result
						if err := json.Unmarshal(rec.Body.Bytes(), &rows); rec.Code != http.StatusOK || err != nil ||
							len(rows) != 2 || rows[0].Success != firstSuccess || rows[1].Success != secondSuccess {
							t.Fatalf("collection delete: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
						}
					case "apex":
						requireRecordProbeAnonymousSuccess(t, s, "67.0", fmt.Sprintf(`
							List<Database.DeleteResult> rows = Database.delete(new List<Account>{
								new Account(Id = '%s'), new Account(Id = '%s')
							}, false);
							System.assertEquals(%t, rows[0].isSuccess());
							System.assertEquals(%t, rows[1].isSuccess());`, first, second, firstSuccess, secondSuccess))
					}
					accounts := org.Objects["Account"].Records
					if accounts[first].System.IsDeleted != firstSuccess || accounts[second].System.IsDeleted != secondSuccess {
						t.Fatal("stored parent deletion does not match the row results")
					}
					children := org.Objects[childObject].Records
					if !firstSuccess {
						if len(children) != 0 {
							t.Fatalf("failed row left %d children", len(children))
						}
						return
					}
					if len(children) != 1 {
						t.Fatalf("Flow created %d children, want 1", len(children))
					}
					for _, child := range children {
						parent, present := child.GetField(rel.Field)
						if child.System.IsDeleted != rel.CascadeDelete ||
							(rel.SetNullOnDelete && present && parent.Kind != storage.ValueNull) ||
							(!rel.SetNullOnDelete && (!present || parent.ID != target)) {
							t.Fatalf("child deleted = %t, lookup = %v (present = %t)", child.System.IsDeleted, parent, present)
						}
					}
				})
			}
		}
	}
}

func TestBulkIngestUpsertKeepsValidRowAtRowLimit(t *testing.T) {
	const live = "001000000000901"
	org := testOrg()
	addAccountForTest(&org, live, "Before")
	s := New(&org)
	t.Cleanup(func() { s.Close() })

	var data strings.Builder
	fmt.Fprintf(&data, "Id,Name\n%s,Updated\n", live)
	for i := 1; i < 10000; i++ {
		fmt.Fprintf(&data, "001%012d,Missing\n", 10000+i)
	}
	path := completeBulkWriteJob(t, s, "/services/data/v65.0", `{"object":"Account","operation":"upsert","externalIdFieldName":"Id"}`, data.String())
	failed := readBulkWriteResult(t, s, path+"/failedResults")
	if len(failed) != 10000 || !strings.HasPrefix(failed[1][1], "INVALID_CROSS_REFERENCE_KEY:") {
		t.Fatalf("got %d failed CSV rows including header", len(failed))
	}
	successful := readBulkWriteResult(t, s, path+"/successfulResults")
	if len(successful) != 2 || successful[1][2] != live {
		t.Fatalf("successful results = %q", successful)
	}
	if name, _ := org.Objects["Account"].Records[live].GetField("Name"); name.String != "Updated" {
		t.Fatalf("stored Account name = %q, want Updated", name.String)
	}
}

func TestBulkWorkOrderLineItemUpsertResolvesKeysInOrder(t *testing.T) {
	for _, tc := range []struct {
		name, data, failure string
		count               int
	}{
		{"changed-key", "Id,CaptureKey__c,WorkOrderId,Subject\n<line>,replacement,,First\n,replacement,,Second\n", "", 2},
		{"missing-key", "CaptureKey__c,WorkOrderId,Subject\n,,Missing key\nnew,<order>,Inserted\n", "MISSING_ARGUMENT:", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const orderID = "0WO000000000901"
			const lineID = "0WL000000000901"
			org := testOrg()
			storage.EnsureStandardObject(&org, "WorkOrder")
			storage.EnsureStandardObject(&org, "WorkOrderLineItem")
			orders := org.Objects["WorkOrder"]
			orders.PutRecord(orderID, storage.Record{ID: orderID, Object: "WorkOrder"})
			org.Objects["WorkOrder"] = orders
			lines := org.Objects["WorkOrderLineItem"]
			lines.Definition.Fields["CaptureKey__c"] = storage.Field{APIName: "CaptureKey__c", Type: storage.FieldString, ExternalID: true, Unique: true}
			lines.PutRecord(lineID, storage.Record{ID: lineID, Object: "WorkOrderLineItem", Fields: map[string]storage.Value{
				"WorkOrderId": storage.IDValue(orderID), "CaptureKey__c": storage.StringValue("original"),
			}})
			org.Objects["WorkOrderLineItem"] = lines
			s := New(&org)
			t.Cleanup(func() { s.Close() })
			data := strings.NewReplacer("<line>", lineID, "<order>", orderID).Replace(tc.data)
			path := completeBulkWriteJob(t, s, serverTestDataPath, `{"object":"WorkOrderLineItem","operation":"upsert","externalIdFieldName":"CaptureKey__c"}`, data)
			successful := readBulkWriteResult(t, s, path+"/successfulResults")
			failed := readBulkWriteResult(t, s, path+"/failedResults")
			if len(successful) != tc.count+1 || len(failed) != 3-tc.count ||
				(tc.failure != "" && !strings.HasPrefix(failed[1][1], tc.failure)) {
				t.Fatalf("successful = %q, failed = %q", successful, failed)
			}
			if tc.name == "changed-key" {
				for _, row := range successful[1:] {
					if row[0] != lineID || row[1] != "false" {
						t.Fatalf("expected an update to %s, got %q", lineID, row)
					}
				}
				if subject, _ := org.Objects["WorkOrderLineItem"].Records[lineID].GetField("Subject"); subject.String != "Second" {
					t.Fatalf("stored Subject = %q, want Second", subject.String)
				}
			} else {
				_, inserted, found := storage.LookupRecordByID(org.Objects["WorkOrderLineItem"].Records, storage.ID(successful[1][0]))
				key, _ := inserted.GetField("CaptureKey__c")
				if !found || key.String != "new" || successful[1][1] != "true" {
					t.Fatalf("valid sibling did not insert: %q", successful[1])
				}
			}
		})
	}
}
