package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const repeatedID = "001000000000901"

// repeatedIDServer has one account and flows before and after its update. The
// first copies the phone, the second creates a contact when the type becomes Closed.
func repeatedIDServer(t *testing.T, triggers map[string]string) (s *Server, org *storage.OrgState, reset func()) {
	t.Helper()
	s, org = upsertRunServer(t, triggers)
	account := org.Objects["Account"]
	for _, name := range []string{"Phone", "Fax", "Type", "Site", "Description"} {
		if _, ok := account.Definition.Fields[name]; !ok {
			account.Definition.Fields[name] = storage.Field{APIName: name, Type: storage.FieldString, DisplayType: "STRING", Length: 80}
		}
	}
	account.Definition.FlowRules = []storage.FlowRule{{
		Name: "CopyPhone", Active: true, TriggerType: "RecordBeforeSave", RecordTriggerType: "Update",
		Steps: []storage.FlowStep{{Kind: "fieldUpdate", FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "Description", SourceField: "Phone"}}}},
	}, {
		Name: "WhenClosed", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Update", DoesRequireRecordChangedToMeetCriteria: true,
		Criteria: []storage.WorkflowCriteriaItem{{Field: "Type", Operation: "equals", Value: "Closed"}},
		Steps: []storage.FlowStep{{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Note", ObjectName: "Contact",
			InputAssignments: []storage.WorkflowFieldUpdate{{Name: "LastName", Field: "LastName", LiteralValue: "closed"}}}}},
	}}
	org.Objects["Account"] = account
	return s, org, func() {
		putAccount(org, repeatedID, map[string]storage.Value{"Name": storage.StringValue("Twice"), "Phone": storage.StringValue("0"), "Fax": storage.StringValue("0"), "Type": storage.StringValue("Open")})
		contacts := org.Objects["Contact"]
		contacts.SetRecords(map[storage.ID]storage.Record{})
		org.Objects["Contact"] = contacts
	}
}

// saveTwice updates the account in two rows of one request and gives their success.
func saveTwice(t *testing.T, s *Server, route, first, second, fax string) string {
	t.Helper()
	if all, collection := strings.CutPrefix(route, "collection "); collection {
		row := `{"attributes":{"type":"Account"},"Id":"%s","%s":"%s","Type":"Closed"}`
		body := fmt.Sprintf(`{"allOrNone":%s,"records":[`+row+`,`+row+`]}`, all, first, "Phone", "1", second, "Fax", fax)
		var out []any
		for _, saved := range stagingRows(t, stagingPost(s, http.MethodPatch, "/composite/sobjects", body)) {
			out = append(out, saved["success"])
		}
		return fmt.Sprint(out)
	}
	path := gateBase("67") + "jobs/ingest"
	if route == "bulk 1" {
		path = bulkV1TestPath + "/job/750000000000001/batch"
	}
	var out []any
	// A blank cell leaves the field as it is in Bulk API 2.0.
	results, _ := s.runBulkCSVRows(httptest.NewRecorder(), httptest.NewRequest("POST", path, nil), "update", "Account", "", [][]string{
		{"Id", "Phone", "Fax", "Type"}, {first, "1", "", "Closed"}, {second, "", fax, "Closed"},
	}, route == "bulk 2", nil)
	for _, result := range results {
		out = append(out, result.Success)
	}
	return fmt.Sprint(out)
}

// A record that comes twice in one update is saved twice, and the second save starts
// from what the first has saved. No captured row has such a request: v0.5.5 does this.
func TestRepeatedIDInOneUpdateKeepsBothRows(t *testing.T) {
	mark := `trigger Mark on Account (before update) {
		for (Account a : Trigger.new) {
			a.Site = (a.Site == null ? '' : a.Site) + 'x';
			if (a.Fax == 'bad') a.addError('bad fax');
		}
	}`
	for _, triggered := range []bool{false, true} {
		triggers, site := map[string]string{}, ""
		if triggered {
			triggers["Mark"], site = mark, "xx"
		}
		s, org, reset := repeatedIDServer(t, triggers)
		for _, route := range []string{"collection false", "collection true", "bulk 1", "bulk 2"} {
			for _, ids := range [][2]string{{repeatedID, repeatedID}, {repeatedID, repeatedID + "AAA"}, {repeatedID + "AAA", repeatedID}, {repeatedID + "AAA", repeatedID + "AAA"}} {
				t.Run(fmt.Sprintf("trigger=%t/%s/%d,%d", triggered, route, len(ids[0]), len(ids[1])), func(t *testing.T) {
					reset()
					saved := saveTwice(t, s, route, ids[0], ids[1], "2")
					f := org.Objects["Account"].Records[repeatedID].Fields
					got := fmt.Sprint(saved, " phone ", f["Phone"].String, " fax ", f["Fax"].String, " copy ", f["Description"].String, " site ", f["Site"].String, " contacts ", len(org.Objects["Contact"].Records))
					phone := "1"
					if route == "bulk 1" {
						phone = "" // Here the blank cell of the second row clears the text.
					}
					if want := "[true true] phone " + phone + " fax 2 copy " + phone + " site " + site + " contacts 1"; got != want {
						t.Errorf("got  %s\nwant %s", got, want)
					}
				})
			}
		}
	}
	s, org, reset := repeatedIDServer(t, map[string]string{"Mark": mark})
	for route, want := range map[string]string{
		"collection false": "[true false] phone 1 contacts 1", "collection true": "[false false] phone 0 contacts 0",
		"bulk 1": "[true false] phone 1 contacts 1", "bulk 2": "[true false] phone 1 contacts 1",
	} {
		reset()
		saved := saveTwice(t, s, route, repeatedID, repeatedID, "bad")
		got := fmt.Sprint(saved, " phone ", org.Objects["Account"].Records[repeatedID].Fields["Phone"].String, " contacts ", len(org.Objects["Contact"].Records))
		if got != want {
			t.Errorf("%s, second row refused: got %s, want %s", route, got, want)
		}
	}
}

// A refused row keeps its place among the 200 that may not repeat a key. No captured
// row has a refused one before the pair: v0.5.5 does this.
func TestRefusedRowKeepsThePlacesOfRepeatedKeys(t *testing.T) {
	for _, triggers := range []map[string]string{{}, {"Mark": markAccounts}} {
		for _, bulk2 := range []bool{false, true} {
			for _, number := range []string{"1" + strings.Repeat("0", 30), "abc"} {
				s, org := upsertRunServer(t, triggers)
				rows := [][]string{{"Name", "Text__c", "Num__c"}, {"Refused", "first", number}}
				for i := 1; i < 199; i++ {
					rows = append(rows, []string{"New", fmt.Sprintf("k%d", i), "1"})
				}
				rows = append(rows, []string{"New", "K", "1"}, []string{"Last", "K", "1"})
				path := gateBase("67") + "jobs/ingest"
				if !bulk2 {
					path = bulkV1TestPath + "/job/750000000000001/batch"
				}
				results, _ := s.runBulkCSVRows(httptest.NewRecorder(), httptest.NewRequest("POST", path, nil), "upsert", "Account", "Text__c", rows, bulk2, nil)
				if len(results) != 201 || results[0].Success || !results[199].Created || !results[200].Success || results[200].Created {
					t.Errorf("triggers=%d bulk2=%t %.5s: %+v, %+v, %+v", len(triggers), bulk2, number, results[0], results[199], results[200])
				}
				if n := len(org.Objects["Account"].Records); n != 199 {
					t.Errorf("triggers=%d bulk2=%t %.5s: %d accounts, want 199", len(triggers), bulk2, number, n)
				}
			}
		}
	}
}

// A request that sends the stored number again changes nothing, whatever its spelling.
func TestSameNumberFromARequestStartsNoChangedFlow(t *testing.T) {
	for _, triggers := range []map[string]string{{}, {"Mark": markAccounts}} {
		for sent, want := range map[string]int{"5": 0, "5.0": 0, "6": 1} {
			s, org := upsertRunServer(t, triggers)
			account := org.Objects["Account"]
			account.Definition.Fields["Whole__c"] = storage.Field{APIName: "Whole__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 18, ScaleSpecified: true}
			account.Definition.FlowRules = []storage.FlowRule{{
				Name: "NumberChanged", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Update",
				Criteria: []storage.WorkflowCriteriaItem{{Field: "Whole__c", Operation: "isChanged", Value: "true"}},
				Steps: []storage.FlowStep{{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Note", ObjectName: "Contact",
					InputAssignments: []storage.WorkflowFieldUpdate{{Name: "LastName", Field: "LastName", LiteralValue: "changed"}}}}},
			}}
			org.Objects["Account"] = account
			putAccount(org, repeatedID, map[string]storage.Value{"Name": storage.StringValue("Same"), "Whole__c": storage.DecimalValue("5")})
			reply := sendAccount(s, http.MethodPatch, "sobjects/Account/"+repeatedID, `{"Whole__c":`+sent+`}`)
			if n := len(org.Objects["Contact"].Records); n != want || !strings.HasPrefix(reply, "204") {
				t.Errorf("triggers=%d sent %s: %d contacts, want %d; %.200s", len(triggers), sent, n, want, reply)
			}
		}
	}
}
