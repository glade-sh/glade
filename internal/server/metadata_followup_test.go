package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func metadataWireResult(t *testing.T, s *Server, op, body, want string) {
	t.Helper()
	rec := neighborHTTPRequest(s, http.MethodPost, "/lightning/wire/"+op, "application/json", body)
	var result struct {
		Data  json.RawMessage
		Error any
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || rec.Code != http.StatusOK || result.Error != nil || !strings.Contains(string(result.Data), want) {
		t.Fatalf("%s returned HTTP %d, error %v, want %s in data", op, rec.Code, result.Error, want)
	}
}

func sparseLightningServer(t *testing.T) *Server {
	t.Helper()
	seed := testOrg()
	addAccountForTest(&seed, "001000000000001AAA", "Parent")
	store, _ := storeMetadataTestOrg(t, seed)
	org, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	return NewWithStore(&org, store)
}

func TestLightningStandardFieldsAfterLookup(t *testing.T) {
	s := sparseLightningServer(t)
	metadataWireResult(t, s, "getObjectInfo", `{"objectApiName":"Account"}`, `"AccountNumber":`)
	const records = `{"recordIds":["001000000000001AAA"],"fields":["Account.AccountNumber"]}`
	for _, tc := range []struct{ op, body string }{
		{"getRecord", `{"recordId":"001000000000001AAA","fields":["Account.AccountNumber"]}`},
		{"getRecords", `{"records":[` + records + `]}`},
		{"getRecordUi", records},
	} {
		t.Run(tc.op, func(t *testing.T) { metadataWireResult(t, s, tc.op, tc.body, `"AccountNumber":`) })
	}
	t.Run("updateRecord", func(t *testing.T) {
		metadataWireResult(t, s, "updateRecord", `{"fields":{"Id":"001000000000001AAA","AccountNumber":"123"}}`, `"id":"001000000000001AAA"`)
		metadataWireResult(t, s, "getRecord", `{"recordId":"001000000000001AAA","fields":["Account.AccountNumber"]}`, `"value":"123"`)
	})
}

func TestLightningRelatedListsAfterLookup(t *testing.T) {
	s := sparseLightningServer(t)
	metadataWireResult(t, s, "getObjectInfo", `{"objectApiName":"Contact"}`, `"apiName":"Contact"`)
	const child = `{"parentRecordId":"001000000000001AAA","relatedListId":"Contacts","fields":["Contact.LastName"]}`
	for _, tc := range []struct{ op, body, want string }{
		{"getRelatedListInfo", `{"parentObjectApiName":"Account","relatedListId":"Contacts"}`, `"fieldApiName":"AccountId"`},
		{"getRelatedListsInfo", `{"parentObjectApiName":"Account"}`, `"relatedListId":"Contacts"`},
		{"getRelatedListInfoBatch", `{"parentObjectApiName":"Account","relatedListNames":["Contacts"]}`, `"fieldApiName":"AccountId"`},
		{"getRelatedListCount", child, `"count":0`},
		{"getRelatedListRecords", child, `"records":[]`},
		{"getRelatedListRecordsBatch", `{"parentRecordId":"001000000000001AAA","relatedListParameters":[` + child + `]}`, `"records":[]`},
	} {
		t.Run(tc.op, func(t *testing.T) { metadataWireResult(t, s, tc.op, tc.body, tc.want) })
	}
}

func TestVisualforceRemotingAfterViewPage(t *testing.T) {
	s := newVisualforceRemotingFixtureServer(t, "Remote.page", `<apex:page controller="AjaxController"></apex:page>`, `public class AjaxController {
 @RemoteAction public static Integer total() {
  ApexPages.StandardSetController rows = new ApexPages.StandardSetController(new List<Account>{new Account()});
  return rows.getListViewOptions().size();
 }
 }`)
	addPageListView(t, s)
	responses := postVisualforceRemotingWithViewState(t, s, `[{"action":"AjaxController","method":"total","data":[],"type":"rpc","tid":1}]`)
	if len(responses) != 1 || !responses[0].Status || responses[0].Result != float64(1) {
		t.Fatalf("want one project view, got %+v", responses)
	}
}

func TestVisualforceStaticPageWithChangeTrigger(t *testing.T) {
	s := newVisualforceFixtureServer(t, "Views.page", `<apex:page>static page</apex:page>`, "")
	s.Org.Objects["Account"] = testOrg().Objects["Account"]
	if err := s.runtime.RegisterTrigger(vm.Trigger{Name: "Observe", Object: "AccountChangeEvent", Timing: "after", Operation: "insert"}); err != nil {
		t.Fatal(err)
	}
	s.Store = &failingStore{}
	checkViewPage(t, s, "static page")
}

func TestVisualforceRemotingViewQuery(t *testing.T) {
	s := newVisualforceRemotingFixtureServer(t, "Remote.page", `<apex:page controller="AjaxController"></apex:page>`, `public class AjaxController {
 @RemoteAction public static Integer total() {
  return [SELECT COUNT() FROM ListView WHERE DeveloperName = 'Local'];
 }
 }`)
	addPageListView(t, s)
	responses := postVisualforceRemotingWithViewState(t, s, `[{"action":"AjaxController","method":"total","data":[],"type":"rpc","tid":1}]`)
	if len(responses) != 1 || !responses[0].Status || responses[0].Result != float64(1) {
		t.Fatalf("want one project view, got %+v", responses)
	}
}

func TestLightningDeleteAfterChildLookup(t *testing.T) {
	seed := testOrg()
	const parent = "001000000000001AAA"
	const child = "003000000000001AAA"
	addAccountForTest(&seed, parent, "Parent")
	contacts := storage.NewObjectState(storage.ObjectDefinition{
		APIName: "Contact", KeyPrefix: "003",
		Fields: map[string]storage.Field{
			"AccountId": {APIName: "AccountId", Type: storage.FieldReference},
			"LastName":  {APIName: "LastName", Type: storage.FieldString},
		},
	})
	contacts.PutRecord(child, storage.Record{ID: child, Object: "Contact", Fields: map[string]storage.Value{
		"AccountId": storage.IDValue(parent), "LastName": storage.StringValue("Child"),
	}})
	seed.Objects["Contact"] = contacts
	store, path := storeMetadataTestOrg(t, seed)
	org, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := NewWithStore(&org, store)
	metadataWireResult(t, s, "getObjectInfo", `{"objectApiName":"Contact"}`, `"apiName":"Contact"`)
	metadataWireResult(t, s, "deleteRecord", `{"recordId":"001000000000001AAA"}`, `"deleted":true`)
	disk, err := storage.LoadSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	for where, state := range map[string]*storage.OrgState{"live": s.Org, "reopened": &disk} {
		if !state.Objects["Account"].Records[parent].System.IsDeleted {
			t.Errorf("%s: parent was not deleted", where)
		}
		if !state.Objects["Contact"].Records[child].System.IsDeleted {
			t.Errorf("%s: linked child was not cascade deleted", where)
		}
	}
}

func TestRESTRecordAfterLightningLookup(t *testing.T) {
	seed := testOrg()
	addAccountForTest(&seed, "001000000000001AAA", "Parent")
	seed.Objects["Account"].Records["001000000000001AAA"].Fields["External_Id__c"] = storage.StringValue("parent")
	store, _ := storeMetadataTestOrg(t, seed)
	s := NewWithStore(&seed, store)
	metadataWireResult(t, s, "getObjectInfo", `{"objectApiName":"Account"}`, `"AccountNumber":`)
	for _, key := range []string{"001000000000001AAA", "External_Id__c/parent"} {
		t.Run(key, func(t *testing.T) {
			rec := neighborHTTPRequest(s, http.MethodGet, "/services/data/v67.0/sobjects/Account/"+key+"?fields=Name,AccountNumber", "", "")
			var fields map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &fields); rec.Code != http.StatusOK || err != nil || fields["Name"] != "Parent" {
				t.Fatalf("REST field projection returned HTTP %d", rec.Code)
			}
			if value, ok := fields["AccountNumber"]; !ok || value != nil {
				t.Error("expected an explicit null AccountNumber")
			}
			if _, found := s.Org.Objects["Account"].Definition.Fields["AccountNumber"]; found {
				t.Error("REST read changed the saved definition")
			}
		})
	}
}

func TestRESTVersionedFieldsAfterLightningLookup(t *testing.T) {
	s := gate113Server(t, "core")
	s.Store = &failingStore{}
	users := s.Org.Objects["User"]
	users.Definition = storage.ObjectDefinition{APIName: "User", KeyPrefix: "005"}
	s.Org.Objects["User"] = users
	const field = "UserPreferencesHideLegacyRetirementModal"
	path := "/services/data/v50.0/sobjects/User/" + string(storage.DefaultUserID) + "?fields=" + field
	check := func() {
		t.Helper()
		rec := neighborHTTPRequest(s, http.MethodGet, path, "", "")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"`+field+`":`) {
			t.Fatalf("versioned REST field returned HTTP %d", rec.Code)
		}
	}
	check()
	metadataWireResult(t, s, "getObjectInfo", `{"objectApiName":"User"}`, `"apiName":"User"`)
	check()
}
