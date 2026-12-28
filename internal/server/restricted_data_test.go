package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
)

func remotePageForUser(t *testing.T, f signedInFixture) signedInFixture {
	t.Helper()
	srv := newVisualforceRemotingFixtureServer(t, "RemoteObjects.page", `<apex:page><apex:remoteObjects><apex:remoteObjectModel name="Entry__c" fields="Id,Name,Visible__c,Secret__c"/></apex:remoteObjects></apex:page>`, "")
	srv.Org = f.s.Org
	srv.Org.IDSequences["Entry__c"] = uint64(len(srv.Org.Objects["Entry__c"].Records))
	srv.VisualforceHTMLUserID = f.actor
	root := srv.Source.Project.Root
	if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(userEvidence+"/force-app")); err != nil {
		t.Fatal(err)
	}
	var err error
	srv.Source.Project, err = project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return signedInFixture{s: srv}
}

func TestRestrictedRemoteObjectsPageUser(t *testing.T) {
	f := signedInServer(t, "Standard User", "67.0", 1)
	browser := remotePageForUser(t, f)
	srv := browser.s
	for _, op := range []string{"query", "describe", "retrieve", "update", "delete", "create"} {
		first := browser.request("GET", "/apex/RemoteObjects", "")
		if first.Code != 200 {
			t.Fatalf("page HTTP %d: %.160s", first.Code, first.Body)
		}
		if strings.Contains(first.Body.String(), "Secret__c") {
			t.Error("page advertised an unreadable field")
		}
		req := visualforce.RemoteObjectCRUDRequest{Operation: op, ObjectName: "Entry__c", ViewState: extractHTMLInput(first.Body.String(), visualforce.ViewStateFormFieldName()), CSRF: extractHTMLInput(first.Body.String(), "__vf_csrf")}
		switch op {
		case "retrieve", "update", "delete":
			req.IDs = []string{string(f.hidden)}
		case "create":
			req.Fields = map[string]any{"Name": "New", "Secret__c": "changed"}
		}
		if op == "update" {
			req.Fields = map[string]any{"Name": "changed"}
		}
		raw, _ := json.Marshal(req)
		w := browser.request("POST", "/apex/RemoteObjects/remoteObjects", string(raw))
		var res visualforce.RemoteObjectCRUDResult
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &res) != nil {
			t.Fatalf("%s HTTP %d", op, w.Code)
		}
		switch op {
		case "query", "describe":
			if !res.Success || strings.Contains(w.Body.String(), "Secret__c") || strings.Contains(w.Body.String(), "Invisible") || op == "query" && (len(res.Records) != 1 || !strings.Contains(w.Body.String(), "Visible")) {
				t.Errorf("%s returned unfiltered data or no visible record", op)
			}
		default:
			if res.Success {
				t.Errorf("%s succeeded without access", op)
			}
		}
	}
	rows := srv.Org.Objects["Entry__c"].Records
	if len(rows) != 2 || rows[f.hidden].System.IsDeleted || rows[f.hidden].Fields["Name"].String != "Invisible" {
		t.Error("denied save changed storage")
	}
}

func TestRestrictedLightningMetadata(t *testing.T) {
	f := signedInServer(t, "Minimum Access - Salesforce", "68.0", 1)
	for _, op := range []string{"getRecordCreateDefaults", "getLayout", "getPicklistValuesByRecordType", "getObjectInfo"} {
		w := f.request("POST", "/lightning/wire/"+op, `{"objectApiName":"Account"}`)
		if !strings.Contains(w.Body.String(), "error") || strings.Contains(w.Body.String(), `"fields":`) {
			t.Errorf("%s exposed a denied object", op)
		}
	}
}

func TestRestrictedSaveIdentity(t *testing.T) {
	for _, op := range []string{"ui-api/records", "/lightning/wire/createRecord", "/lightning/wire/updateRecord"} {
		f := signedInServer(t, "Standard User", "68.0", 1)
		f.s.Org.IDSequences["Entry__c"] = uint64(len(f.s.Org.Objects["Entry__c"].Records))
		body := fmt.Sprintf(`{"apiName":"Entry__c","fields":{"Name":"Transferred","OwnerId":%q}}`, defaultLocalUserID)
		if strings.HasSuffix(op, "updateRecord") {
			body = fmt.Sprintf(`{"fields":{"Id":%q,"Name":"Transferred","OwnerId":%q}}`, f.visible, defaultLocalUserID)
		}
		w := f.request("POST", op, body)
		var saved storage.ID
		for id, row := range f.s.Org.Objects["Entry__c"].Records {
			if row.Fields["Name"].String == "Transferred" && row.System.OwnerID == defaultLocalUserID {
				saved = id
			}
		}
		if saved == "" || w.Code >= 300 || !strings.Contains(w.Body.String(), string(saved)) || strings.Contains(w.Body.String(), "Transferred") || strings.Contains(w.Body.String(), "Secret__c") {
			t.Errorf("%s: HTTP %d, stored=%t, missing saved id or disclosed private fields", op, w.Code, saved != "")
		}
	}
}

func TestRestrictedFileLinks(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	id := addLinkedFiles(t, f, 2)
	for _, path := range []string{"sobjects/ContentDocument/" + string(id), "query?q=" + url.QueryEscape(fmt.Sprintf("SELECT Title FROM ContentDocument WHERE Id='%s'", id))} {
		w := f.request("GET", path, "")
		if w.Code != 200 || !strings.Contains(w.Body.String(), "Report") {
			t.Errorf("linked file missing: HTTP %d", w.Code)
		}
	}
	docs := f.s.Org.Objects["ContentDocument"]
	docs.Records[id].Fields["SharingPrivacy"] = storage.StringValue("P")
	if w := f.request("GET", "sobjects/ContentDocument/"+string(id), ""); w.Code != 404 {
		t.Errorf("private file HTTP %d", w.Code)
	}
}

func TestRestrictedShareSemiJoin(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	share := f.s.Org.Objects["Entry__Share"]
	gen := storage.NewStandardIDGenerator()
	id, err := gen.Next("AccountShare")
	if err != nil {
		t.Fatal(err)
	}
	for _, parent := range []storage.ID{f.hidden, f.visible} {
		share.PutRecord(id, storage.Record{Object: "Entry__Share", ID: id, Fields: map[string]storage.Value{"UserOrGroupId": storage.IDValue(defaultLocalUserID), "ParentId": storage.IDValue(parent), "AccessLevel": storage.StringValue("Read"), "RowCause": storage.StringValue("Manual")}})
		f.s.Org.Objects["Entry__Share"] = share
		for _, q := range []string{"SELECT UserOrGroupId FROM Entry__Share", "SELECT Id FROM User WHERE Id IN (SELECT UserOrGroupId FROM Entry__Share)"} {
			w := f.request("GET", "query?q="+url.QueryEscape(q), "")
			if w.Code != 200 || strings.Contains(w.Body.String(), string(defaultLocalUserID)) != (parent == f.visible) {
				t.Errorf("wrong recipient visibility for %s, visible=%t HTTP %d", q, parent == f.visible, w.Code)
			}
		}
	}
}

func TestRestrictedRelationshipKeys(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	org := f.s.Org
	obj := org.Objects["Entry__c"]
	obj.Definition = obj.Definition.Clone()
	lookup := obj.Definition.Fields["Visible__c"]
	lookup.Type, lookup.ReferenceTo, lookup.RelationshipName = storage.FieldReference, []string{"Entry__c"}, "Visible__r"
	obj.Definition.Fields["Visible__c"] = lookup
	for _, key := range []string{"Name", "Secret__c"} {
		field := obj.Definition.Fields[key]
		field.ExternalID = true
		obj.Definition.Fields[key] = field
	}
	obj.Records[f.hidden].Fields["Secret__c"] = storage.StringValue("Private")
	org.Objects["Entry__c"] = obj
	storage.RebuildObjectIndexes(org, "Entry__c")
	for _, c := range []struct{ key, value string }{{"Name", "Invisible"}, {"Secret__c", "Hidden"}, {"Name", "Missing"}} {
		for _, v2 := range []bool{false, true} {
			req := httptest.NewRequest("POST", f.base+"jobs/ingest", nil)
			req.Header.Set("X-GLADE-User-Id", string(f.actor))
			results, ok := f.s.runBulkCSVRows(httptest.NewRecorder(), req, "update", "Entry__c", "", [][]string{{"Id", "Visible__r." + c.key}, {string(f.visible), c.value}}, v2, nil)
			if !ok || len(results) != 1 || results[0].Success || results[0].StatusCode != "NOT_FOUND" || !strings.Contains(results[0].Error, nativeRESTResourceNotFoundMessage) {
				t.Errorf("Bulk v2=%t: %s should be an unknown key", v2, c.value)
			}
		}
		soap := partnerSOAPEnvelope(fmt.Sprintf(`<urn:upsert><urn:externalIDFieldName>Id</urn:externalIDFieldName><urn:sObjects xsi:type="sf:Entry__c"><sf:Id>%s</sf:Id><sf:Visible__r xsi:type="sf:Entry__c"><sf:%s>%s</sf:%s></sf:Visible__r></urn:sObjects></urn:upsert>`, f.visible, c.key, c.value, c.key))
		w := f.request("POST", "/services/Soap/u/68.0", soap)
		if !strings.Contains(w.Body.String(), "NOT_FOUND") || !strings.Contains(w.Body.String(), nativeRESTResourceNotFoundMessage) {
			t.Errorf("SOAP %s should be an unknown key", c.value)
		}
	}
	body := fmt.Sprintf(`{"Visible__c":%q}`, f.hidden)
	if w := f.request("PATCH", "sobjects/Entry__c/"+string(f.visible), body); w.Code != 400 || !strings.Contains(w.Body.String(), "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY") {
		t.Errorf("hidden reference PATCH HTTP %d", w.Code)
	}
	body = fmt.Sprintf(`{"records":[{"attributes":{"type":"Entry__c"},"Id":%q,"Visible__c":%q}]}`, f.visible, f.hidden)
	if w := f.request("PATCH", "composite/sobjects", body); !strings.Contains(w.Body.String(), "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY") {
		t.Errorf("hidden composite reference HTTP %d", w.Code)
	}
	if org.Objects["Entry__c"].Records[f.visible].Fields["Visible__c"].String != "Sample" {
		t.Error("changed lookup without access")
	}
	if w := f.request("PATCH", "sobjects/Entry__c/"+string(f.visible), `{"Visible__c":null}`); w.Code != 204 {
		t.Errorf("clearing reference HTTP %d", w.Code)
	}
}

// NATIVE restricted_user_routes/org.tsv:565. A deployed profile without
// activity edit or field grants reads the subject, but cannot write it.
func TestRestrictedStandardDescribeGrants(t *testing.T) {
	f := signedInServer(t, "RestrictedReader", "68.0", 1)
	w := f.request("GET", "sobjects/Task/describe", "")
	var res struct {
		Createable, Updateable, Deletable bool
		Fields                            []struct {
			Name                   string
			Createable, Updateable bool
		}
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &res) != nil {
		t.Fatalf("describe HTTP %d", w.Code)
	}
	if res.Createable || res.Updateable || res.Deletable {
		t.Error("activity write without grant")
	}
	found := false
	for _, field := range res.Fields {
		switch field.Name {
		case "Subject":
			found = true
			if field.Createable || field.Updateable {
				t.Error("writable subject")
			}
		case "Description", "ActivityDate":
			t.Errorf("ungranted field %s", field.Name)
		}
	}
	if !found {
		t.Error("missing subject")
	}
}

func TestRestrictedCompositeExternalID(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	org := f.s.Org
	obj := org.Objects["Entry__c"]
	obj.Definition = obj.Definition.Clone()
	for _, key := range []string{"Visible__c", "Secret__c"} {
		field := obj.Definition.Fields[key]
		field.ExternalID = true
		obj.Definition.Fields[key] = field
	}
	obj.Records[f.hidden].Fields["Visible__c"] = storage.StringValue("Other")
	org.Objects["Entry__c"] = obj
	for _, key := range []string{"Secret__c", "Visible__c"} {
		value := "Hidden"
		if key == "Visible__c" {
			value = "Other"
		}
		w := f.request("PATCH", "composite/sobjects/Entry__c/"+key, fmt.Sprintf(`{"records":[{"Name":"Changed",%q:%q}]}`, key, value))
		if !strings.Contains(w.Body.String(), "NOT_FOUND") || !strings.Contains(w.Body.String(), nativeRESTResourceNotFoundMessage) {
			t.Errorf("external key %s: expected unknown record, HTTP %d", key, w.Code)
		}
	}
	if org.Objects["Entry__c"].Records[f.hidden].Fields["Name"].String != "Invisible" {
		t.Error("wrote hidden row")
	}
}

func TestRestrictedDetailRead(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 50)
	r := f.s.withRequestAccess(httptest.NewRequest("GET", f.base+"sobjects", nil))
	r.Header.Set("X-GLADE-User-Id", string(f.actor))
	a := f.s.dataAccess(r)
	if a == nil || a != f.s.dataAccess(r.Clone(r.Context())) {
		t.Fatal("same request lost its access pass")
	}
	d := f.s.details(a)
	d.selectFields([]string{string(f.visible), string(f.hidden)}, []string{"Entry__c.Name"}, nil, false)
	rows := d.view.Org.Objects["Entry__c"].Records
	if len(rows) != 1 || rows[f.visible].Fields["Name"].String != "Visible" {
		t.Fatalf("read %d rows, want only the requested visible record", len(rows))
	}
	if _, ok := rows[f.visible].Fields["Secret__c"]; ok {
		t.Error("unreadable field in projection")
	}
	rows[f.visible].Fields["Name"] = storage.StringValue("Local")
	if f.s.Org.Objects["Entry__c"].Records[f.visible].Fields["Name"].String != "Visible" {
		t.Error("detail shares live field map")
	}
	engine := f.s.requestEngine(r, f.s.Org)
	result := engine.Update([]storage.Record{{Object: "Entry__c", ID: f.visible, Fields: map[string]storage.Value{"Name": storage.StringValue("Updated")}}})
	if len(result) != 1 || !result[0].Success || f.s.dataAccess(r) == a {
		t.Error("update did not start a fresh read")
	}
}

func TestRestrictedPickerFilter(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 2)
	for _, term := range []string{"Invisible", "Hidden", "Visible"} {
		w := f.request("POST", "/lightning/wire/recordPickerSearch", fmt.Sprintf(`{"objectApiName":"Entry__c","searchTerm":%q,"fields":["Name","Secret__c"],"matchingFields":["Name","Secret__c"],"pageSize":1}`, term))
		body := w.Body.String()
		if w.Code != 200 || strings.Contains(body, "Hidden") || strings.Contains(body, "Invisible") || strings.Contains(body, `"id":`) != (term == "Visible") {
			t.Errorf("unexpected picker match for %s, HTTP %d", term, w.Code)
		}
	}
}

func TestRestrictedCompositeParentKeys(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 3)
	org := f.s.Org
	obj := org.Objects["Entry__c"]
	obj.Definition = obj.Definition.Clone()
	lookup := obj.Definition.Fields["Visible__c"]
	lookup.Type, lookup.ReferenceTo, lookup.RelationshipName = storage.FieldReference, []string{"Entry__c"}, "Visible__r"
	obj.Definition.Fields["Visible__c"] = lookup
	name := obj.Definition.Fields["Name"]
	name.ExternalID = true
	obj.Definition.Fields["Name"] = name
	var parent, sibling storage.ID
	for id, row := range obj.Records {
		if id != f.visible && id != f.hidden {
			if parent == "" {
				parent = id
				row.Fields["Name"] = storage.StringValue("Parent")
			} else {
				sibling = id
			}
		}
	}
	org.Objects["Entry__c"] = obj
	storage.RebuildObjectIndexes(org, "Entry__c")
	for _, rollback := range []bool{true, false} {
		body := fmt.Sprintf(`{"allOrNone":%t,"records":[{"attributes":{"type":"Entry__c"},"Id":%q,"Visible__r":{"Name":"Invisible"}},{"attributes":{"type":"Entry__c"},"Id":%q,"Visible__r":{"Name":"Parent"}}]}`, rollback, sibling, f.visible)
		w := f.request("PATCH", "composite/sobjects", body)
		rows := org.Objects["Entry__c"].Records
		if !strings.Contains(w.Body.String(), "NOT_FOUND") || !strings.Contains(w.Body.String(), nativeRESTResourceNotFoundMessage) || rows[sibling].Fields["Visible__c"].String != "Sample" {
			t.Errorf("hidden parent must be unknown, allOrNone=%t", rollback)
		}
		if (rows[f.visible].Fields["Visible__c"].ID == parent) == rollback {
			t.Errorf("readable parent not saved as expected, allOrNone=%t", rollback)
		}
	}
}

func TestRestrictedFileParentScans(t *testing.T) {
	const count = 10000
	f := signedInServer(t, "Standard User", "68.0", count)
	addLinkedFiles(t, f, count)
	org := f.s.Org
	obj := org.Objects["Entry__c"]
	rows := make(map[storage.ID]storage.Record)
	var parents []storage.ID
	for id, row := range obj.Records {
		row.ID = storage.ID(storage.ID18(string(id)))
		rows[row.ID] = row
		if id != f.hidden {
			parents = append(parents, row.ID[:15])
		}
	}
	obj.SetRecords(rows)
	org.Objects["Entry__c"] = obj
	storage.RebuildObjectIndexes(org, "Entry__c")
	for _, row := range org.Objects["ContentDocumentLink"].Records {
		row.Fields["LinkedEntityId"] = storage.IDValue(parents[0])
		parents = parents[1:]
	}
	r := httptest.NewRequest("GET", f.base+"sobjects", nil)
	r.Header.Set("X-GLADE-User-Id", string(f.actor))
	a := f.s.dataAccess(r)
	var populated, keys uint64
	for _, table := range org.Objects {
		if len(table.Records) > 0 {
			populated++
			keys += uint64(len(table.Records))
		}
	}
	visits := storage.RecordIdentityVisitCount()
	before := storage.RecordIdentityScanCount()
	for _, doc := range org.Objects["ContentDocument"].Records {
		if !a.Visible("ContentDocument", doc) {
			t.Fatal("file with readable parent denied")
		}
	}
	if n := storage.RecordIdentityVisitCount() - visits; n > keys {
		t.Errorf("visited %d keys across %d stored records", n, keys)
	} else {
		t.Logf("visited %d keys across %d stored records", n, keys)
	}
	if scans := storage.RecordIdentityScanCount() - before; scans > populated {
		t.Errorf("parent lookups made %d scans across %d populated tables", scans, populated)
	}
	visits = storage.RecordIdentityVisitCount()
	w := f.request("POST", "/lightning/wire/recordPickerSearch", `{"objectApiName":"ContentDocument","searchTerm":"absent"}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"records":[]`) {
		t.Fatalf("picker HTTP %d", w.Code)
	}
	if n := storage.RecordIdentityVisitCount() - visits; n > keys {
		t.Errorf("picker visited %d keys across %d records", n, keys)
	} else {
		t.Logf("picker visited %d keys across %d records", n, keys)
	}
}
