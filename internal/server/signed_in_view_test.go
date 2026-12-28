package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Entry__c.Visible__c looks up an Account that both users can read.
func signedInParentFixture(t *testing.T) (signedInFixture, storage.ID) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	org := f.s.Org
	f.s.Source.ListViews = map[string][]listViewMetadata{"Entry__c": {{ID: "00B000000000001AAA", ObjectName: "Entry__c", DeveloperName: "Sample", Label: "Sample", Columns: []string{"Name", "Secret__c"}}}}
	child := org.Objects["Entry__c"]
	child.Definition = child.Definition.Clone()
	lookup := child.Definition.Fields["Visible__c"]
	lookup.Type, lookup.ReferenceTo, lookup.RelationshipName = storage.FieldReference, []string{"Account"}, "Visible__r"
	child.Definition.Fields["Visible__c"] = lookup
	child.Definition.Relations = append(child.Definition.Relations, storage.Relationship{Field: "Visible__c", ParentObjects: []string{"Account"}, ChildRelationship: "Entries__r", ParentRelationship: "Visible__r"})
	account := org.Objects["Account"]
	gen := storage.NewRuntimeIDGeneratorForOrg(org)
	id, err := gen.NextUnoccupied("Account", account.Records)
	if err != nil {
		t.Fatal(err)
	}
	account.PutRecord(id, storage.Record{ID: id, Object: "Account", System: storage.SystemFields{OwnerID: f.actor}, Fields: map[string]storage.Value{"Name": storage.StringValue("Parent")}})
	org.Objects["Account"] = account
	for _, record := range child.Records {
		record.Fields["Visible__c"] = storage.IDValue(id)
	}
	row := child.Records[f.visible]
	row.System.CreatedDate = "2026-03-04T05:06:00.000Z"
	child.PutRecord(f.visible, row)
	org.Objects["Entry__c"] = child
	users := org.Objects["User"]
	admin := users.Records[defaultLocalUserID]
	admin.Fields["TimeZoneSidKey"], admin.Fields["LocaleSidKey"] = storage.StringValue("America/Los_Angeles"), storage.StringValue("en_US")
	users.PutRecord(defaultLocalUserID, admin)
	org.Objects["User"] = users
	return f, id
}

func wireRecordFields(t *testing.T, f signedInFixture, op, body string) []map[string]any {
	t.Helper()
	w := f.request("POST", "/lightning/wire/"+op, body)
	var res struct{ Data map[string]any }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &res) != nil || res.Data == nil {
		t.Fatalf("%s HTTP %d %.200s", op, w.Code, w.Body)
	}
	if op == "getRecord" {
		return []map[string]any{res.Data["fields"].(map[string]any)}
	}
	if records, ok := res.Data["records"].(map[string]any); ok {
		res.Data = records
	}
	var out []map[string]any
	for _, row := range res.Data["records"].([]any) {
		record := row.(map[string]any)
		if record["id"] == string(f.visible) {
			out = append(out, record["fields"].(map[string]any))
		}
	}
	if len(out) != 1 {
		t.Fatalf("%s rows %d", op, len(out))
	}
	return out
}

func TestRestrictedListParentsAndTimes(t *testing.T) {
	f, parent := signedInParentFixture(t)
	admin := f
	admin.actor = ""
	fields := `["Entry__c.Visible__r.Name","Entry__c.CreatedDate"]`
	for _, c := range []struct{ op, body string }{
		{"getRecord", fmt.Sprintf(`{"recordId":%q,"fields":%s}`, f.visible, fields)},
		{"getListRecordsByName", `{"objectApiName":"Entry__c","listViewApiName":"Sample","fields":` + fields + `}`},
		{"getRelatedListRecords", fmt.Sprintf(`{"parentRecordId":%q,"relatedListId":"Entries__r","fields":%s}`, parent, fields)},
		{"getRelatedListRecordsBatch", fmt.Sprintf(`{"parentRecordId":%q,"relatedListParameters":[{"relatedListId":"Entries__r","fields":%s}]}`, parent, fields)},
	} {
		if c.op == "getRelatedListRecordsBatch" {
			w := f.request("POST", "/lightning/wire/"+c.op, c.body)
			if w.Code != 200 || !strings.Contains(w.Body.String(), `"Parent"`) || !strings.Contains(w.Body.String(), "3/3/2026, 9:06 PM") {
				t.Errorf("%s lost the parent or the zone: %d %.300s", c.op, w.Code, w.Body)
			}
			continue
		}
		got, want := wireRecordFields(t, f, c.op, c.body)[0], wireRecordFields(t, admin, c.op, c.body)[0]
		for _, name := range []string{"Visible__r", "CreatedDate"} {
			a, _ := json.Marshal(got[name])
			b, _ := json.Marshal(want[name])
			if !strings.Contains(string(b), map[string]string{"Visible__r": "Parent", "CreatedDate": "2026-03-0"}[name]) {
				t.Errorf("%s administrator %s: %.200s", c.op, name, b)
			}
			var av, bv map[string]any
			_ = json.Unmarshal(a, &av)
			_ = json.Unmarshal(b, &bv)
			if !reflect.DeepEqual(av["displayValue"], bv["displayValue"]) || (av["value"] == nil) != (bv["value"] == nil) {
				t.Errorf("%s %s: got %.200s, administrator %.200s", c.op, name, a, b)
			}
		}
	}
}

func TestEmptyLookupIsNotAnID(t *testing.T) {
	for _, signedIn := range []bool{true, false} {
		f, parent := signedInParentFixture(t)
		if !signedIn {
			f.actor = ""
		}
		org := f.s.Org
		account := org.Objects["Account"]
		account.Definition = account.Definition.Clone()
		key := account.Definition.Fields["Name"]
		key.ExternalID = true
		account.Definition.Fields["Name"] = key
		org.Objects["Account"] = account
		storage.RebuildObjectIndexes(org, "Account")
		check := func(route string) {
			t.Helper()
			fields := org.Objects["Entry__c"].Records[f.visible].Fields
			if !storage.IDsEqual(storage.ID(fmt.Sprint(storageValueJSON(fields["Visible__c"]))), parent) {
				t.Errorf("signed in %t, %s saved %q", signedIn, route, fmt.Sprint(storageValueJSON(fields["Visible__c"])))
			}
			fields["Visible__c"] = storage.IDValue("")
		}
		org.Objects["Entry__c"].Records[f.visible].Fields["Visible__c"] = storage.IDValue("")
		req := httptest.NewRequest("POST", f.base+"jobs/ingest", nil)
		if signedIn {
			req.Header.Set("X-GLADE-User-Id", string(f.actor))
		}
		rows, ok := f.s.runBulkCSVRows(httptest.NewRecorder(), req, "update", "Entry__c", "", [][]string{{"Id", "Visible__c", "Visible__r.Name"}, {string(f.visible), "", "Parent"}}, false, nil)
		if !ok || len(rows) != 1 || !rows[0].Success {
			t.Errorf("signed in %t, Bulk v1 failed", signedIn)
		}
		check("Bulk v1")
		const nested = `<sf:Visible__r xsi:type="sf:Account"><sf:Name>Parent</sf:Name></sf:Visible__r>`
		for _, pair := range []string{`<sf:Visible__c></sf:Visible__c>` + nested, nested + `<sf:Visible__c/>`} {
			w := f.request("POST", "/services/Soap/u/68.0", partnerSOAPEnvelope(fmt.Sprintf(`<urn:upsert><urn:externalIDFieldName>Id</urn:externalIDFieldName><urn:sObjects xsi:type="sf:Entry__c"><sf:Id>%s</sf:Id>%s</urn:sObjects></urn:upsert>`, f.visible, pair)))
			if w.Code != 200 {
				t.Errorf("SOAP HTTP %d", w.Code)
			}
			check("SOAP")
		}
		if signedIn {
			w := f.request("PATCH", "composite/sobjects", fmt.Sprintf(`{"records":[{"attributes":{"type":"Entry__c"},"Id":%q,"Visible__c":"","Visible__r":{"Name":"Parent"}}]}`, f.visible))
			if w.Code != 200 {
				t.Errorf("composite HTTP %d", w.Code)
			}
			check("composite")
		}
	}
}

func TestRestrictedListPreferences(t *testing.T) {
	f, _ := signedInParentFixture(t)
	w := f.request("POST", "/lightning/wire/updateListPreferences", `{"objectApiName":"Entry__c","listViewApiName":"Sample","columnWidths":{"Name":120,"Secret__c":80},"columnWrap":{"Name":true}}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"Name":120`) || strings.Contains(w.Body.String(), "Secret__c") {
		t.Errorf("save preferences: %d %.300s", w.Code, w.Body)
	}
	for _, op := range []string{"getListPreferences", "getListInfoByName"} {
		w = f.request("POST", "/lightning/wire/"+op, `{"objectApiName":"Entry__c","listViewApiName":"Sample"}`)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"Name":120`) || strings.Contains(w.Body.String(), "Secret__c") {
			t.Errorf("%s: %d %.300s", op, w.Code, w.Body)
		}
	}
	w = f.request("POST", "/lightning/wire/deleteListInfo", `{"objectApiName":"Entry__c","listViewApiName":"Sample"}`)
	if w.Code == 403 || len(f.s.Source.ListViews["Entry__c"]) != 0 {
		t.Errorf("delete list view: %d %.200s", w.Code, w.Body)
	}
}

// A repeated key keeps its last value, as v0.5.4 did.
func TestRepeatedRequestKey(t *testing.T) {
	f, _ := signedInParentFixture(t)
	saved := func() string {
		return fmt.Sprint(storageValueJSON(f.s.Org.Objects["Entry__c"].Records[f.visible].Fields["Name"]))
	}
	for _, signedIn := range []bool{true, false} {
		user := f
		if !signedIn {
			user.actor = ""
		}
		user.request("PATCH", "composite/sobjects", fmt.Sprintf(`{"records":[{"attributes":{"type":"Entry__c"},"Id":%q,"Name":"one","Name":"two"}]}`, f.visible))
		if saved() != "two" {
			t.Errorf("signed in %t, composite saved %s", signedIn, saved())
		}
		user.request("POST", "/services/Soap/u/68.0", partnerSOAPEnvelope(fmt.Sprintf(`<urn:upsert><urn:externalIDFieldName>Id</urn:externalIDFieldName><urn:sObjects xsi:type="sf:Entry__c"><sf:Id>%s</sf:Id><sf:Name>three</sf:Name><sf:Name>four</sf:Name></urn:sObjects></urn:upsert>`, f.visible)))
		if saved() != "four" {
			t.Errorf("signed in %t, SOAP saved %s", signedIn, saved())
		}
		req := httptest.NewRequest("POST", f.base+"jobs/ingest", nil)
		if signedIn {
			req.Header.Set("X-GLADE-User-Id", string(f.actor))
		}
		f.s.runBulkCSVRows(httptest.NewRecorder(), req, "update", "Entry__c", "", [][]string{{"Id", "Name", "Name"}, {string(f.visible), "five", "six"}}, false, nil)
		if saved() != "six" {
			t.Errorf("signed in %t, Bulk saved %s", signedIn, saved())
		}
	}
}

// A junction child of a master created by the same tree request.
func TestRestrictedCompositeTreeJunction(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	org := f.s.Org
	account := org.Objects["Account"]
	account.Definition = account.Definition.Clone()
	account.Definition.SharingModel = "Private"
	// Far from the Ids the request will take.
	others := []storage.ID{"001999000000001", "001999000000002"}
	for i, owner := range []storage.ID{f.actor, defaultLocalUserID} {
		id := others[i]
		account.PutRecord(id, storage.Record{ID: id, Object: "Account", System: storage.SystemFields{OwnerID: owner}, Fields: map[string]storage.Value{"Name": storage.StringValue("Other")}})
	}
	child := org.Objects["Entry__c"]
	child.Definition = child.Definition.Clone()
	child.Definition.SharingModel = "ControlledByParent"
	for _, field := range []string{"First__c", "Second__c"} {
		child.Definition.Fields[field] = storage.Field{APIName: field, Type: storage.FieldReference, ReferenceTo: []string{"Account"}, MasterDetail: true, Required: true, WriteRequiresMasterRead: true}
		account.Definition.Relations = append(account.Definition.Relations, storage.Relationship{Field: field, ChildRelationship: field[:len(field)-1] + "r"})
	}
	child.SetRecords(make(map[storage.ID]storage.Record)) // their Ids are next in line
	org.Objects["Account"], org.Objects["Entry__c"] = account, child
	storage.RebuildObjectIndexes(org, "Entry__c")
	for i, want := range []int{201, 400} {
		body := fmt.Sprintf(`{"records":[{"attributes":{"type":"Account","referenceId":"a"},"Name":"New","First__r":{"records":[{"attributes":{"type":"Entry__c","referenceId":"e"},"Second__c":%q}]}}]}`, others[i])
		if w := f.request("POST", "composite/tree/Account", body); w.Code != want {
			t.Errorf("second master %d: HTTP %d %.300s", i, w.Code, w.Body)
		}
	}
}
