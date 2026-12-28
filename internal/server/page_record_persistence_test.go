package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
)

func pageRecordServer(t *testing.T, markup, controller string) (*Server, string) {
	t.Helper()
	s := newVisualforceFixtureServer(t, "Edit.page", markup, controller)
	org := testOrg()
	org.Objects["Account"].Definition.Fields["Id"] = storage.Field{APIName: "Id", Type: storage.FieldID}
	s.Org = &org
	configureVisualforceTestPrincipal(t, s)
	path := filepath.Join(t.TempDir(), "edit.db")
	store, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	s.Store = store
	return s, path
}

func TestVisualforceInitialWritesReachSQLite(t *testing.T) {
	const controller = `public class AjaxController {
		public void save() { insert new Account(Name = 'Action'); }
		public String getLabel() { insert new Account(Name = 'Getter'); return 'done'; }
	}`
	for _, tc := range []struct{ name, markup string }{
		{"Action", `<apex:page controller="AjaxController" action="{!save}">done</apex:page>`},
		{"Getter", `<apex:page controller="AjaxController">{!label}</apex:page>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, path := pageRecordServer(t, tc.markup, controller)
			load := func() *httptest.ResponseRecorder {
				rec := httptest.NewRecorder()
				s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/apex/Edit", nil))
				return rec
			}
			if rec := load(); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "done") {
				t.Fatalf("page = HTTP %d, expected completed render", rec.Code)
			}
			live := s.Org.Objects["Account"].Records
			if len(live) != 1 {
				t.Fatalf("page wrote %d records, want one", len(live))
			}
			disk, err := storage.LoadSQLite(path)
			if err != nil {
				t.Fatal(err)
			}
			for id, row := range live {
				if row.Fields["Name"].String != tc.name || disk.Objects["Account"].Records[id].Fields["Name"].String != tc.name {
					t.Errorf("missing %s edit after reopen", tc.name)
				}
			}
			count := len(live)
			s.Store = &failingStore{}
			if rec := load(); rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "store failed") {
				t.Errorf("failed save = HTTP %d, want store error", rec.Code)
			}
			if len(s.Org.Objects["Account"].Records) != count || s.unsavedReason() != "" {
				t.Error("failed save left live changes")
			}
		})
	}
}

func TestVisualforceRemoteObjectWritesReachSQLite(t *testing.T) {
	s, path := pageRecordServer(t, `<apex:page><apex:remoteObjects>
		<apex:remoteObjectModel name="Account" fields="Id,Name"/>
	</apex:remoteObjects></apex:page>`, "")
	first := httptest.NewRecorder()
	s.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/apex/Edit", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("page = HTTP %d", first.Code)
	}
	var id string
	for _, operation := range []string{"create", "update", "delete"} {
		body := fmt.Sprintf(`{"operation":%q,"objectName":"Account","fields":{"Name":%q},"ids":[%q],"viewState":%q,"csrf":%q}`,
			operation, operation, id, extractHTMLInput(first.Body.String(), visualforce.ViewStateFormFieldName()), extractHTMLInput(first.Body.String(), "__vf_csrf"))
		req := httptest.NewRequest(http.MethodPost, "/apex/Edit/remoteObjects", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)
		var result visualforce.RemoteObjectCRUDResult
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || !result.Success || len(result.IDs) != 1 {
			t.Fatalf("%s = HTTP %d, errors %v", operation, rec.Code, result.Errors)
		}
		if id == "" {
			id = result.IDs[0]
		}
		disk, err := storage.LoadSQLite(path)
		if err != nil {
			t.Fatal(err)
		}
		row, ok := disk.Objects["Account"].Records[storage.ID(id)]
		if !ok || row.System.IsDeleted != (operation == "delete") || operation != "delete" && row.Fields["Name"].String != operation {
			t.Errorf("missing %s after reopen", operation)
		}
	}
}

func TestLightningRecordWritesReachSQLite(t *testing.T) {
	h := newRestartTest(t)
	var id string
	for _, operation := range []string{"create", "update", "delete"} {
		body := map[string]string{
			"create": `{"apiName":"Account","fields":{"Name":"create","Description":"value"}}`,
			"update": fmt.Sprintf(`{"fields":{"Id":%q,"Name":"update","Description":null}}`, id),
			"delete": fmt.Sprintf(`{"recordId":%q}`, id),
		}[operation]
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/lightning/wire/"+operation+"Record", strings.NewReader(body)))
		var result struct {
			Data  struct{ ID string }
			Error any
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || result.Error != nil || result.Data.ID == "" {
			t.Fatalf("%s = HTTP %d, error %v", operation, rec.Code, result.Error)
		}
		if id == "" {
			id = result.Data.ID
		}
		disk, err := h.peer.Load()
		if err != nil {
			t.Fatal(err)
		}
		row, ok := disk.Objects["Account"].Records[storage.ID(id)]
		if !ok || row.System.IsDeleted != (operation == "delete") || operation != "delete" && row.Fields["Name"].String != operation || operation == "update" && !row.ExplicitNulls["Description"] {
			t.Errorf("missing %s in second connection", operation)
		}
	}
	h.addByPeer("001000000000790", "Peer")
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/services/data/", nil))
	if h.starts != 2 || !h.current.Org.Objects["Account"].Records[storage.ID(id)].System.IsDeleted {
		t.Error("restart did not load the deletion")
	}
}

func TestLightningRecordCompetingUpdateAfterFailedReload(t *testing.T) {
	h := newRestartTest(t)
	const id = "001000000000791"
	h.addByPeer(id, "Original")
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/services/data/", nil))
	h.addByPeer(id, "Peer")
	start := h.start
	h.start = func() (*Server, error) { return nil, fmt.Errorf("project unavailable") }
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/lightning/wire/updateRecord", strings.NewReader(`{"fields":{"Id":"`+id+`","Name":"Rejected"}}`)))
	var result struct {
		Data  any
		Error struct{ Status int }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || result.Error.Status != http.StatusInternalServerError || result.Data != nil {
		t.Errorf("expected LDS store error without success data, got status %d, data present=%t, decode error=%v", result.Error.Status, result.Data != nil, err)
	}
	if h.current.Org.Objects["Account"].Records[id].Fields["Name"].String != "Original" {
		t.Error("failed save changed the live record")
	}
	h.wantSaved("Peer")
	h.start = start
	h.addByPeer("001000000000792", "Later")
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/services/data/", nil))
	if h.current.Org.Objects["Account"].Records[id].Fields["Name"].String != "Peer" {
		t.Error("failed save prevented recovery")
	}
}

func TestPageAndLightningReadsLeaveSQLiteAlone(t *testing.T) {
	s, path := pageRecordServer(t, `<apex:page controller="AjaxController">total={!total}</apex:page>`,
		`public class AjaxController { public Integer getTotal() { return [SELECT COUNT() FROM Account]; } }`)
	peer, _, err := storage.OpenSQLiteUnchanged(path)
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	page := httptest.NewRecorder()
	s.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/apex/Edit", nil))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "total=0") {
		t.Fatalf("read-only page = HTTP %d, expected empty count", page.Code)
	}
	for _, tc := range []struct{ operation, body string }{
		{"getRecord", `{"recordId":"001000000000790","fields":["Account.Name"]}`},
		{"createRecord", `{"apiName":"Account","fields":{"Description":"Missing required name"}}`},
	} {
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/lightning/wire/"+tc.operation, strings.NewReader(tc.body)))
		var result struct{ Error any }
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || result.Error == nil {
			t.Fatalf("expected %s error, got HTTP %d", tc.operation, rec.Code)
		}
	}
	if changed, _, err := peer.ChangedSinceLoad(); err != nil || changed {
		t.Errorf("unexpected SQLite write, changed=%t err=%v", changed, err)
	}
	if s.unsavedReason() != "" || len(s.Org.Objects["Account"].Records) != 0 {
		t.Error("a read or a rejected record edit dirtied the live org")
	}
}

func TestLightningFirstSaveAfterLookup(t *testing.T) {
	const object = `{"objectApiName":"Contact"}`
	const missingList = `{"objectApiName":"Contact","listViewApiName":"Missing"}`
	for _, tc := range []struct{ path, body string }{
		{"getObjectInfo", object},
		{"getObjectInfos", `{"objectApiNames":["Contact","Account"]}`},
		{"getLayout", object},
		{"getRecordCreateDefaults", object},
		{"getPicklistValues", `{"fieldApiName":"Contact.LastName"}`},
		{"getPicklistValuesByRecordType", object},
		{"recordPickerSearch", object},
		{"getListInfosByObjectName", object},
		{"getRelatedListsInfo", `{"parentObjectApiName":"Contact"}`},
		{"getRelatedListInfo", `{"parentObjectApiName":"Contact","relatedListId":"Missing"}`},
		{"deleteListInfo", missingList},
		{"updateListInfoByName", missingList},
		{"/lightning/local/records.json?object=Contact", ""},
		{"/services/data/v67.0/ui-api/records", `{"apiName":"Contact","fields":{"InvalidField__c":"reject"}}`},
	} {
		t.Run(tc.path, func(t *testing.T) {
			h := newRestartTest(t)
			method, path := http.MethodPost, tc.path
			if !strings.HasPrefix(path, "/") {
				path = "/lightning/wire/" + path
			} else if tc.body == "" {
				method = http.MethodGet
			}
			rec := neighborHTTPRequest(h.current, method, path, "application/json", tc.body)
			if rec.Code >= 500 || rec.Code == http.StatusNotFound || rec.Body.Len() == 0 {
				t.Fatalf("lookup returned HTTP %d", rec.Code)
			}
			if _, installed := h.current.Org.Objects["Contact"]; installed {
				t.Error("lookup added Contact to the saved baseline")
			}
			id := createContactAfterLookup(t, h.current)
			disk, err := h.peer.Load()
			if err != nil {
				t.Fatal(err)
			}
			if row := disk.Objects["Contact"].Records[id]; row.Fields["LastName"].String != "Smith" {
				t.Error("first Contact was not saved")
			}
		})
	}
}

func TestVisualforceProjectViewsDuringSave(t *testing.T) {
	const controller = `public class AjaxController {
		public void save() {
			ApexPages.StandardSetController rows = new ApexPages.StandardSetController(new List<Account>{new Account()});
			insert new Account(Name = rows.getListViewOptions()[0].getLabel());
		}
	}`
	s, path := pageRecordServer(t, `<apex:page controller="AjaxController" action="{!save}">saved</apex:page>`, controller)
	addPageListView(t, s)
	rec := neighborHTTPRequest(s, http.MethodGet, "/apex/Edit", "", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "saved") {
		t.Fatalf("page action returned HTTP %d", rec.Code)
	}
	disk, err := storage.LoadSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	for where, org := range map[string]*storage.OrgState{"live": s.Org, "reopened": &disk} {
		if len(org.Objects["Account"].Records) != 1 {
			t.Fatalf("%s: expected one Account", where)
		}
		for _, row := range org.Objects["Account"].Records {
			if row.Fields["Name"].String != "Project view" {
				t.Errorf("%s: controller could not see the list view", where)
			}
		}
		if _, found := org.Objects["ListView"]; found {
			t.Errorf("%s: page action published the project list view", where)
		}
	}
}

func TestVisualforceStoredViewSurvivesPage(t *testing.T) {
	s := newVisualforceFixtureServer(t, "Views.page", `<apex:page controller="AjaxController">views={!total}</apex:page>`, viewCountController)
	storage.EnsureStandardObject(s.Org, "ListView")
	views := s.Org.Objects["ListView"]
	generator := storage.NewRuntimeIDGeneratorForOrg(s.Org)
	id, err := generator.Next("ListView")
	if err != nil {
		t.Fatal(err)
	}
	views.PutRecord(id, storage.Record{ID: id, Object: "ListView", Fields: map[string]storage.Value{
		"DeveloperName": storage.StringValue("Local"), "Name": storage.StringValue("Stored view"), "SobjectType": storage.StringValue("Account"),
	}})
	s.Org.Objects["ListView"] = views
	addPageListView(t, s)
	store, path := storeMetadataTestOrg(t, *s.Org)
	s.Store = store
	checkViewPage(t, s, "views=1")
	disk, err := storage.LoadSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	for where, org := range map[string]*storage.OrgState{"live": s.Org, "reopened": &disk} {
		rows := org.Objects["ListView"].Records
		if len(rows) != 1 || rows[id].Fields["Name"].String != "Stored view" {
			t.Errorf("%s: renderer changed the stored view", where)
		}
	}
}

func TestLightningLayoutLookupDoesNotInstallTarget(t *testing.T) {
	org := testOrg()
	org.Objects["Account"].Definition.Fields["Primary__c"] = storage.Field{
		APIName: "Primary__c", Type: storage.FieldReference, RelationshipName: "Primary__r", ReferenceTo: []string{"Contact"},
	}
	store, path := storeMetadataTestOrg(t, org)
	s := NewWithStore(&org, store)
	column := layoutColumnMetadata{Items: []layoutItemMetadata{{Field: "Name"}, {Field: "Primary__c"}}}
	s.Source.Layouts = map[string][]layoutMetadata{"Account": {{Sections: []layoutSectionMetadata{{Columns: []layoutColumnMetadata{column}}}}}}
	rec := neighborHTTPRequest(s, http.MethodPost, "/lightning/wire/createRecord", "application/json", `{"apiName":"Account","fields":{"Name":"Parent"}}`)
	var result struct{ Data struct{ ID string } }
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || result.Data.ID == "" || !strings.Contains(rec.Body.String(), `"Primary__r"`) {
		t.Fatalf("create did not project the layout, HTTP %d", rec.Code)
	}
	disk, err := storage.LoadSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, installed := disk.Objects["Contact"]; installed {
		t.Error("projecting the created record saved the relationship target")
	}
	metadataWireResult(t, s, "getRelatedListInfo", `{"parentObjectApiName":"Account","relatedListId":"Contacts"}`, `"fieldApiName":"AccountId"`)
	rec = neighborHTTPRequest(s, http.MethodPost, "/lightning/wire/getRecord", "application/json",
		fmt.Sprintf(`{"recordId":%q,"layoutTypes":["Full"]}`, result.Data.ID))
	if !strings.Contains(rec.Body.String(), `"Primary__r"`) {
		t.Fatal("getRecord did not project the layout")
	}
	if _, installed := s.Org.Objects["Contact"]; installed {
		t.Error("projecting the stored record installed the relationship target")
	}
}
