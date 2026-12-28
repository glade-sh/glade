package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Compare the same records through independent adapters. The permission set
// grants access to both owners' records and all of the object's fields.
func TestPermissionSetReadParity(t *testing.T) {
	f := signedInServer(t, "RestrictedReader", "68.0", 2)
	admin := f
	admin.actor = ""
	org := f.s.Org
	var set, secret storage.ID
	for id, row := range org.Objects["PermissionSet"].Records {
		if row.Fields["Name"].String == "EntryAdmin" {
			set = id
		}
	}
	if set == "" {
		t.Fatal("missing permission set")
	}
	objects := org.Objects["ObjectPermissions"]
	for id, row := range objects.Records {
		if storage.IDsEqual(row.Fields["ParentId"].ID, set) {
			row = row.Clone()
			row.Fields["PermissionsModifyAllRecords"] = storage.BooleanValue(true)
			row.Fields["PermissionsViewAllRecords"] = storage.BooleanValue(true)
			objects.PutRecord(id, row)
		}
	}
	org.Objects["ObjectPermissions"] = objects
	fields := org.Objects["FieldPermissions"]
	for id, row := range fields.Records {
		if storage.IDsEqual(row.Fields["ParentId"].ID, set) && row.Fields["Field"].String == "Entry__c.Secret__c" {
			secret = id
		}
	}
	if secret == "" {
		t.Fatal("missing field permission")
	}
	w := admin.request("POST", "sobjects/PermissionSetAssignment", fmt.Sprintf(`{"PermissionSetId":%q,"AssigneeId":%q}`, set, f.actor))
	if w.Code != 201 {
		t.Fatalf("assign: HTTP %d", w.Code)
	}
	routes := []struct{ method, path, body string }{
		{"GET", "query?q=" + url.QueryEscape("SELECT FIELDS(ALL) FROM Entry__c ORDER BY Id LIMIT 10"), ""},
		{"GET", "search?q=" + url.QueryEscape("FIND {Invisible} RETURNING Entry__c(Id,Name)"), ""},
		{"GET", "sobjects/Entry__c/" + string(f.hidden), ""},
		{"GET", "glade/db-manager/objects/Entry__c/records", ""},
		{"GET", "/lightning/local/records.json?object=Entry__c&q=Invisible", ""},
		{"POST", "/lightning/wire/recordPickerSearch", `{"objectApiName":"Entry__c","searchTerm":"Invisible","fields":["Name","Secret__c"]}`},
	}
	full := make([]any, len(routes))
	for i, tc := range routes {
		want := admin.request(tc.method, tc.path, tc.body)
		if err := json.Unmarshal(want.Body.Bytes(), &full[i]); err != nil {
			t.Fatalf("%s: %v", tc.path, err)
		}
		got := f.request(tc.method, tc.path, tc.body)
		if want.Code != 200 || !bytes.Contains(want.Body.Bytes(), []byte("Invisible")) || got.Code != want.Code || !bytes.Equal(got.Body.Bytes(), want.Body.Bytes()) {
			t.Errorf("full grants: %s returned HTTP %d/%d, %d/%d bytes", tc.path, want.Code, got.Code, want.Body.Len(), got.Body.Len())
		}
	}
	fields.DeleteRecord(secret)
	org.Objects["FieldPermissions"] = fields
	for i, tc := range routes {
		got := f.request(tc.method, tc.path, tc.body)
		removeResponseField(full[i], "Secret__c")
		var result any
		if json.Unmarshal(got.Body.Bytes(), &result) != nil || !reflect.DeepEqual(result, full[i]) {
			t.Errorf("%s changed more than the withdrawn field", tc.path)
		}
		if got.Code != 200 || !bytes.Contains(got.Body.Bytes(), []byte("Invisible")) || bytes.Contains(got.Body.Bytes(), []byte("Hidden")) {
			t.Errorf("omitted grant: %s HTTP %d, owner or field visibility changed incorrectly", tc.path, got.Code)
		}
	}
}

func removeResponseField(value any, field string) {
	switch item := value.(type) {
	case map[string]any:
		delete(item, field)
		for _, child := range item {
			removeResponseField(child, field)
		}
	case []any:
		for _, child := range item {
			removeResponseField(child, field)
		}
	}
}

func TestSignedInDataVersionWindow(t *testing.T) {
	f := signedInServer(t, "Standard User", "50.0", 1)
	admin := f
	admin.actor = ""
	for _, route := range []string{"sobjects/Entry__c/describe", "query?q=" + url.QueryEscape("SELECT Id FROM Entry__c LIMIT 1")} {
		user := f.request("GET", route, "")
		unrestricted := admin.request("GET", route, "")
		if user.Code != 200 || unrestricted.Code != user.Code {
			t.Errorf("%s returned HTTP %d for the user and %d for the administrator", route, user.Code, unrestricted.Code)
		}
	}
}

func TestSignedInRecordSaveProjection(t *testing.T) {
	f, _ := signedInParentFixture(t)
	read := func(id storage.ID) map[string]any {
		r := httptest.NewRequest("POST", f.base+"ui-api/records", nil)
		r.Header.Set("X-GLADE-User-Id", string(id))
		data, err := f.s.savedRecord(r, "Entry__c", f.visible, false)
		if err != nil || data["fields"] == nil {
			t.Fatal("missing save result")
		}
		return data
	}
	want := read(defaultLocalUserID)
	if len(want["childRelationships"].([]map[string]any)) == 0 {
		t.Fatal("missing supplied relationship metadata")
	}
	delete(want["fields"].(map[string]any), "Secret__c")
	if got := read(f.actor); !reflect.DeepEqual(got, want) {
		t.Error("save response changed outside the inaccessible field")
	}
}

func TestSignedInToolingRouteErrors(t *testing.T) {
	f := signedInServer(t, "RestrictedReader", "68.0", 1)
	admin := f
	admin.actor = ""
	for _, tc := range []struct {
		method string
		code   int
	}{{"GET", 501}, {"POST", 405}} {
		const path = "tooling/sobjects/ApexClass/describe"
		want := admin.request(tc.method, path, "")
		got := f.request(tc.method, path, "")
		if want.Code != tc.code || got.Code != want.Code || !bytes.Equal(got.Body.Bytes(), want.Body.Bytes()) {
			t.Errorf("%s unmodeled describe: HTTP %d/%d, expected %d", tc.method, want.Code, got.Code, tc.code)
		}
	}
	// Tooling creates serve every signed-in user, as in v0.5.4.
	f = signedInServer(t, "Minimum Access - Salesforce", "68.0", 1)
	r := httptest.NewRequest("POST", f.base+"tooling/sobjects/MetadataContainer", nil)
	r.Header.Set("X-GLADE-User-Id", string(f.actor))
	if a := f.s.dataAccess(r); a == nil || a.Object("MetadataContainer", "isCreateable") {
		t.Fatal("expected a reader without a create grant")
	}
	for path, body := range map[string]string{
		"tooling/sobjects/MetadataContainer": `{"Name":"Example"}`,
		"tooling/sobjects/ApexClass":         `{"Body":"public class ReaderMade {}"}`,
	} {
		if w := f.request("POST", path, body); w.Code != 201 {
			t.Errorf("%s: HTTP %d %s", path, w.Code, w.Body.String())
		}
	}
}
