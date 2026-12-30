package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
)

// NATIVE junction_parent_sharing/matrix.tsv:939,1002. Partial writes keep
// both master IDs. Every transport uses the request engine.
func TestRestrictedJunctionUpdate(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	org := f.s.Org
	child := org.Objects["Entry__c"]
	child.Definition = child.Definition.Clone()
	child.Definition.SharingModel = "ControlledByParent"
	for i, field := range []string{"First__c", "Second__c"} {
		name := fmt.Sprintf("Master%d__c", i)
		id := storage.ID(fmt.Sprintf("a%d1000000000001", i))
		child.Definition.Fields[field] = storage.Field{APIName: field, Type: storage.FieldReference, ReferenceTo: []string{name}, MasterDetail: true, WriteRequiresMasterRead: true, ReparentableMasterDetail: true}
		org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: name, SharingModel: "Private", KeyPrefix: string(id[:3])}, Records: map[storage.ID]storage.Record{id: {Object: name, ID: id, System: storage.SystemFields{OwnerID: f.actor}}}}
		child.Records[f.visible].Fields[field] = storage.IDValue(id)
	}
	org.Objects["Entry__c"] = child
	for _, test := range []struct{ path, body, want string }{
		{"sobjects/Entry__c/" + string(f.visible), `{"Visible__c":"rest"}`, "rest"},
		{"composite/sobjects", fmt.Sprintf(`{"records":[{"attributes":{"type":"Entry__c"},"Id":%q,"Visible__c":"batch"}]}`, f.visible), "batch"},
		{"/services/Soap/u/68.0", partnerSOAPEnvelope(fmt.Sprintf(`<urn:upsert><urn:externalIDFieldName>Id</urn:externalIDFieldName><urn:sObjects xsi:type="sf:Entry__c"><sf:Id>%s</sf:Id><sf:Visible__c>soap</sf:Visible__c></urn:sObjects></urn:upsert>`, f.visible)), "soap"},
	} {
		method := "PATCH"
		if test.want == "soap" {
			method = "POST"
		}
		w := f.request(method, test.path, test.body)
		if w.Code >= 300 || org.Objects["Entry__c"].Records[f.visible].Fields["Visible__c"].String != test.want {
			t.Errorf("%s partial update HTTP %d, reference error %t", test.want, w.Code, strings.Contains(w.Body.String(), "CROSS_REFERENCE"))
		}
	}
	for _, v2 := range []bool{false, true} {
		req := httptest.NewRequest("POST", f.base+"jobs/ingest", nil)
		req.Header.Set("X-GLADE-User-Id", string(f.actor))
		value := fmt.Sprintf("bulk%t", v2)
		rows, ok := f.s.runBulkCSVRows(httptest.NewRecorder(), req, "update", "Entry__c", "", [][]string{{"Id", "Visible__c"}, {string(f.visible), value}}, v2, nil)
		if !ok || len(rows) != 1 || !rows[0].Success || org.Objects["Entry__c"].Records[f.visible].Fields["Visible__c"].String != value {
			t.Errorf("Bulk v2=%t lost stored parents", v2)
		}
	}
	browser := remotePageForUser(t, f)
	page := browser.request("GET", "/apex/RemoteObjects", "")
	req := visualforce.RemoteObjectCRUDRequest{Operation: "update", ObjectName: "Entry__c", IDs: []string{string(f.visible)}, Fields: map[string]any{"Visible__c": "remote"}, ViewState: extractHTMLInput(page.Body.String(), visualforce.ViewStateFormFieldName()), CSRF: extractHTMLInput(page.Body.String(), "__vf_csrf")}
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	w := browser.request("POST", "/apex/RemoteObjects/remoteObjects", string(raw))
	var result visualforce.RemoteObjectCRUDResult
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || !result.Success || org.Objects["Entry__c"].Records[f.visible].Fields["Visible__c"].String != "remote" {
		t.Errorf("Remote Objects partial update HTTP %d", w.Code)
	}
}

func TestRestrictedLookupPrecedence(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 2)
	org := f.s.Org
	obj := org.Objects["Entry__c"]
	obj.Definition = obj.Definition.Clone()
	lookup := obj.Definition.Fields["Visible__c"]
	lookup.Type, lookup.ReferenceTo, lookup.RelationshipName = storage.FieldReference, []string{"Entry__c"}, "Visible__r"
	obj.Definition.Fields["Visible__c"] = lookup
	key := obj.Definition.Fields["Name"]
	key.ExternalID = true
	obj.Definition.Fields["Name"] = key
	var other storage.ID
	for id, row := range obj.Records {
		if id != f.visible && id != f.hidden {
			other = id
			row.Fields["Name"] = storage.StringValue("Other")
		}
	}
	// A record cannot look up to itself
	// (NATIVE save_of_a_record_ring/org.tsv RingT.updateItselfById), so the
	// readable parent is a second row beside Other.
	gen := storage.NewRuntimeIDGeneratorForOrg(org)
	parent, err := gen.NextUnoccupied("Entry__c", obj.Records)
	if err != nil {
		t.Fatal(err)
	}
	row := obj.Records[other].Clone()
	row.ID = parent
	row.Fields["Name"] = storage.StringValue("Parent")
	obj.PutRecord(parent, row)
	obj.Records[f.visible].Fields["Visible__c"] = storage.IDValue(f.hidden)
	org.Objects["Entry__c"] = obj
	storage.RebuildObjectIndexes(org, "Entry__c")
	// An Id or null beside a key is refused, and the lookup stays.
	// NATIVE parent_key_update/org.tsv 2 collection.bothid and bothnull at v62.0
	for i, test := range []struct {
		fields string
		want   storage.ID
	}{
		{fmt.Sprintf(`"Visible__c":%q`, f.hidden), f.hidden},
		{fmt.Sprintf(`"visible__c":%q,"Visible__r":{"Name":"Parent"}`, other), f.hidden},
		{fmt.Sprintf(`"Visible__r":{"Name":"Invisible"},"Visible__c":%q`, other), f.hidden},
		{`"visible__r":{"Name":"Parent"},"Visible__r":{"Name":"Other"}`, parent},
		{`"Visible__r":{"Name":"Other"},"visible__r":{"Name":"Parent"}`, other},
		{fmt.Sprintf(`"visible__c":%q,"Visible__c":%q`, parent, other), parent},
		{`"Visible__r":{"name":"Other","Name":"Parent"}`, other},
		{`"Visible__c":null,"Visible__r":{"Name":"Other"}`, other},
	} {
		body := fmt.Sprintf(`{"records":[{"attributes":{"type":"Entry__c"},"Id":%q,%s}]}`, f.visible, test.fields)
		w := f.request("PATCH", "composite/sobjects", body)
		// Explicit JSON IDs are stored as text. Resolved keys are ID values.
		saved := org.Objects["Entry__c"].Records[f.visible].Fields["Visible__c"]
		got := saved.ID
		if saved.Kind == storage.ValueString {
			got = storage.ID(saved.String)
		}
		both := strings.Contains(strings.ToLower(test.fields), `"visible__c"`) && strings.Contains(test.fields, `"Visible__r"`)
		if strings.Contains(w.Body.String(), `"success":true`) == both || both != strings.Contains(w.Body.String(), "Cannot specify both an external ID reference Visible__r and a salesforce id, Visible__c") || got != test.want {
			t.Errorf("lookup precedence failed at %d, HTTP %d", i, w.Code)
		}
	}
	for _, v2 := range []bool{false, true} {
		r := httptest.NewRequest("POST", f.base+"jobs/ingest", nil)
		r.Header.Set("X-GLADE-User-Id", string(f.actor))
		rows, ok := f.s.runBulkCSVRows(httptest.NewRecorder(), r, "update", "Entry__c", "", [][]string{{"Id", "Visible__c", "Visible__r.Name"}, {string(f.visible), string(other), "Invisible"}}, v2, nil)
		if !ok || len(rows) != 1 || !rows[0].Success || storageValueJSON(org.Objects["Entry__c"].Records[f.visible].Fields["Visible__c"]) != string(other) {
			t.Errorf("Bulk v2=%t replaced explicit ID", v2)
		}
	}
	soap := partnerSOAPEnvelope(fmt.Sprintf(`<urn:upsert><urn:externalIDFieldName>Id</urn:externalIDFieldName><urn:sObjects xsi:type="sf:Entry__c"><sf:Id>%s</sf:Id><sf:Visible__r xsi:type="sf:Entry__c"><sf:Name>Invisible</sf:Name></sf:Visible__r><sf:Visible__c>%s</sf:Visible__c></urn:sObjects></urn:upsert>`, f.visible, parent))
	if w := f.request("POST", "/services/Soap/u/68.0", soap); w.Code != 200 || storageValueJSON(org.Objects["Entry__c"].Records[f.visible].Fields["Visible__c"]) != string(parent) {
		t.Errorf("SOAP explicit ID HTTP %d", w.Code)
	}
}

func TestRestrictedActivityAssignments(t *testing.T) {
	f := signedInServer(t, "RestrictedReader", "68.0", 1)
	org := f.s.Org
	org.Now = func() time.Time { return time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC) }
	tasks := org.Objects["Task"]
	taskGen := storage.NewRuntimeIDGeneratorForOrg(org)
	taskID, err := taskGen.NextUnoccupied("Task", tasks.Records)
	if err != nil {
		t.Fatal(err)
	}
	tasks.PutRecord(taskID, storage.Record{Object: "Task", ID: taskID, System: storage.SystemFields{OwnerID: f.actor}, Fields: map[string]storage.Value{"Subject": storage.StringValue("Original")}})
	org.Objects["Task"] = tasks
	sets := org.Objects["PermissionSet"]
	gen := storage.NewRuntimeIDGeneratorForOrg(org)
	set, err := gen.NextUnoccupied("PermissionSet", sets.Records)
	if err != nil {
		t.Fatal(err)
	}
	sets.PutRecord(set, storage.Record{ID: set, Object: "PermissionSet", Fields: map[string]storage.Value{"PermissionsEditTask": storage.BooleanValue(true), "PermissionsEditEvent": storage.BooleanValue(true)}})
	org.Objects["PermissionSet"] = sets
	assignments := org.Objects["PermissionSetAssignment"]
	id, err := gen.NextUnoccupied("PermissionSetAssignment", assignments.Records)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		revoked bool
		year    string
		want    bool
	}{{false, "2031", true}, {true, "2031", false}, {false, "2029", false}, {false, "2031", true}} {
		assignments.PutRecord(id, storage.Record{ID: id, Object: "PermissionSetAssignment", Fields: map[string]storage.Value{"PermissionSetId": storage.IDValue(set), "AssigneeId": storage.IDValue(f.actor), "IsRevoked": storage.BooleanValue(test.revoked), "ExpirationDate": storage.DateTimeValue(test.year + "-01-01T00:00:00Z")}})
		org.Objects["PermissionSetAssignment"] = assignments
		a := f.s.accessForUser(org.Objects["User"].Records[f.actor], "68.0")
		if !test.want {
			w := f.request("PATCH", "sobjects/Task/"+string(taskID), `{"Subject":"Changed"}`)
			if w.Code != 400 || !strings.Contains(w.Body.String(), "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY") || org.Objects["Task"].Records[taskID].Fields["Subject"].String != "Original" {
				t.Errorf("inactive task grant PATCH HTTP %d", w.Code)
			}
		}
		for _, object := range []string{"Task", "Event"} {
			if a.Object(object, "isUpdateable") != test.want {
				t.Errorf("%s revoked=%t expiry=%s want write=%t", object, test.revoked, test.year, test.want)
			}
		}
	}
}
