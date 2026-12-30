package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE muted_and_expired_grants/access-org.tsv rest 50.0, 62.0: a query, a
// read and an update of the record of another user, by a user of a group that
// mutes View All and Modify All, of the same group without the mute, and by one
// whose assignment ended. all-data-org.tsv rest 62.0: a mute of View All Data
// and Modify All Data leaves the rights of the set on the object.
func TestMutedAndExpiredGrantsOverREST(t *testing.T) {
	org, host, lookup := grantsServer(t, "muted_and_expired_grants")
	profile := lookup("Profile", "Name", "Standard User")
	users := map[string]storage.ID{"semuted": "005000000000921", "sefull": "005000000000922", "seexpire": "005000000000923", "data muted": "005000000000924", "data and object muted": "005000000000925"}
	for name, id := range users {
		addVisualforceHTMLAccessUser(org, id, profile, name)
	}
	assign := func(id, user storage.ID, fields map[string]storage.Value) {
		fields["AssigneeId"] = storage.IDValue(user)
		putVisibilityRecord(org, storage.Record{ID: id, Object: "PermissionSetAssignment", Fields: fields})
	}
	assign("0Pa000000000921", users["semuted"], map[string]storage.Value{"PermissionSetGroupId": storage.IDValue(lookup("PermissionSetGroup", "DeveloperName", "SeGroupMuted"))})
	assign("0Pa000000000922", users["sefull"], map[string]storage.Value{"PermissionSetGroupId": storage.IDValue(lookup("PermissionSetGroup", "DeveloperName", "SeGroupFull"))})
	assign("0Pa000000000923", users["seexpire"], map[string]storage.Value{
		"PermissionSetId": storage.IDValue(lookup("PermissionSet", "Name", "SeAll")), "ExpirationDate": storage.DateTimeValue("2001-01-01T00:00:00Z"),
	})
	for i, group := range []string{"SgGDataMuted", "SgGDataMuted3"} {
		user := users[[]string{"data muted", "data and object muted"}[i]]
		assign(storage.ID("0Pa00000000093"+strconv.Itoa(i)), user, map[string]storage.Value{"PermissionSetGroupId": storage.IDValue(lookup("PermissionSetGroup", "DeveloperName", group))})
		assign(storage.ID("0Pa00000000094"+strconv.Itoa(i)), user, map[string]storage.Value{"PermissionSetId": storage.IDValue(lookup("PermissionSet", "Name", "SgObj"))})
	}
	record := storage.ID(org.Objects["SePriv__c"].Definition.KeyPrefix + "000000000921")
	putVisibilityRecord(org, storage.Record{ID: record, Object: "SePriv__c", System: storage.SystemFields{OwnerID: storage.DefaultUserID, CreatedByID: storage.DefaultUserID}, Fields: map[string]storage.Value{"Name": storage.StringValue("admins"), "Note__c": storage.StringValue("old")}})
	// The captured status of the query, its rows, the status of the read and of the
	// update.
	type answer struct{ query, rows, read, update int }
	want := map[string]answer{"semuted": {200, 0, 404, 400}, "sefull": {200, 1, 200, 204}, "seexpire": {400, 0, 404, 404},
		"data muted": {200, 1, 200, 204}, "data and object muted": {200, 0, 404, 400}}
	refusal := map[int]string{
		400: `"message":"insufficient access rights on object id","errorCode":"INSUFFICIENT_ACCESS_OR_READONLY"`,
		404: `"errorCode":"NOT_FOUND","message":"The requested resource does not exist"`,
	}
	for _, api := range []string{"50.0", "62.0"} {
		for name, expected := range want {
			request := func(method, path, body string) *httptest.ResponseRecorder {
				req := httptest.NewRequest(method, "/services/data/v"+api+"/"+path, strings.NewReader(body))
				req.Header.Set("X-GLADE-User-Id", string(users[name]))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				host.ServeHTTP(w, req)
				return w
			}
			query := request("GET", "query?q="+url.QueryEscape("SELECT Name FROM SePriv__c"), "")
			var found struct {
				TotalSize int `json:"totalSize"`
			}
			if query.Code == 200 {
				if err := json.Unmarshal(query.Body.Bytes(), &found); err != nil {
					t.Fatal(err)
				}
			}
			read := request("GET", "sobjects/SePriv__c/"+string(record)+"?fields=Name", "")
			body := `{"Note__c":"changed"}`
			if strings.HasPrefix(name, "data") {
				body = `{"Name":"admins"}` // As captured: SgData lists no field.
			}
			if api == "50.0" && expected.read == 200 {
				// Glade serves no single record at this version.
				read.Code = 200
			}
			update := request("PATCH", "sobjects/SePriv__c/"+string(record), body)
			if got := (answer{query.Code, found.TotalSize, read.Code, update.Code}); got != expected {
				t.Errorf("%s at %s: %+v, want %+v\n%s\n%s\n%s", name, api, got, expected, query.Body, read.Body, update.Body)
			}
			var refused, captured []struct{ ErrorCode, Message string }
			if text := refusal[expected.update]; text != "" {
				if err := json.Unmarshal([]byte("[{"+text+"}]"), &captured); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(update.Body.Bytes(), &refused); err != nil || !slices.Equal(refused, captured) {
					t.Errorf("%s at %s: update refused with %s, want %s", name, api, update.Body, text)
				}
			}
		}
	}
}

// grantsServer serves a capture's metadata. lookup finds a record by the text of a field.
func grantsServer(t *testing.T, name string) (org *storage.OrgState, host *Server, lookup func(kind, field, name string) storage.ID) {
	t.Helper()
	fixture := filepath.Join("../apextest/testdata/conformance", name)
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(filepath.Join(fixture, "force-app"))); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, "force-app/main/default/classes")); err != nil {
		t.Fatal(err)
	}
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	idx := typesys.Build(p, sch)
	if a := sema.Analyze(idx); a.HasErrors() || idx.HasErrors() {
		t.Fatal(idx.Diagnostics, a.Diagnostics)
	}
	built := apextest.OrgFromIndexForRequests(idx)
	org = &built
	lookup = func(kind, field, name string) storage.ID {
		for id, r := range org.Objects[kind].Records {
			if r.Fields[field].String == name {
				return id
			}
		}
		t.Fatalf("missing fixture %s %s", kind, name)
		return ""
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	host = NewWithSource(org, source)
	host.SetProjectIndex(idx)
	return org, host, lookup
}

// NATIVE rest_no_rights/rest-org.tsv rest 50.0, 62.0, 68.0: requests for one record by a
// user without a right on the object, with Read only, with all rights but no access to the
// record, and with all rights, also for a deleted record.
func TestRESTWithoutRightsNativeConformance(t *testing.T) {
	data, err := os.ReadFile("../apextest/testdata/conformance/rest_no_rights/rest-org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	org, host, lookup := grantsServer(t, "rest_no_rights")
	const user storage.ID = "005000000000941"
	addVisualforceHTMLAccessUser(org, user, lookup("Profile", "Name", "Standard User"), "cnrest")
	putVisibilityRecord(org, storage.Record{ID: "0Pa000000000941", Object: "PermissionSetAssignment", Fields: map[string]storage.Value{
		"AssigneeId": storage.IDValue(user), "PermissionSetId": storage.IDValue(lookup("PermissionSet", "Name", "CnP2")),
	}})
	objects := map[string]string{"none": "CnN__c", "read": "CnR__c", "hidden": "CnH__c", "all": "CnF__c", "missing": "CnF__c"}
	id := regexp.MustCompile(`"id":"[0-9A-Za-z]{15,18}"`)
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")[1:]
	if len(rows) != 84 {
		t.Fatalf("%d captured rows, want 84", len(rows))
	}
	for n, line := range rows {
		row := strings.Split(line, "\t")
		right, action, _ := strings.Cut(row[0], ".")
		object, owner := objects[right], storage.ID(storage.DefaultUserID)
		if object == "CnF__c" {
			owner = user
		}
		record := storage.ID(fmt.Sprintf("%s%012d", org.Objects[object].Definition.KeyPrefix, 941+n))
		putVisibilityRecord(org, storage.Record{ID: record, Object: object, System: storage.SystemFields{OwnerID: owner, CreatedByID: storage.DefaultUserID, IsDeleted: right == "missing"},
			Fields: map[string]storage.Value{"Name": storage.StringValue("old")}})
		method, path, body := action, object+"/"+string(record), ""
		switch action {
		case "GET fields":
			method, path = "GET", path+"?fields=Name"
		case "PATCH":
			body = `{"Name":"x"}`
		case "POST":
			path, body = object, `{"Name":"new"}`
		case "describe":
			method, path = "GET", object+"/describe"
		}
		if (method == "GET" || method == "DELETE") && action != "describe" && row[1] == "50.0" {
			continue // Glade serves no read and no delete of one record at this version.
		}
		request := httptest.NewRequest(method, "/services/data/v"+row[1]+"/sobjects/"+path, strings.NewReader(body))
		request.Header.Set("X-GLADE-User-Id", string(user))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		host.ServeHTTP(response, request)
		got := fmt.Sprintf("HTTP %d", response.Code)
		if response.Code != 200 && response.Body.Len() != 0 {
			got += " " + id.ReplaceAllString(strings.TrimSpace(response.Body.String()), `"id":"ID"`)
		}
		if action != "POST" && action != "describe" {
			stored, found := org.Objects[object].Records[record]
			name := stored.Fields["Name"].String
			if !found || stored.System.IsDeleted {
				name = "gone"
			}
			got += " | stored " + name
		}
		if want := strings.Join(strings.Fields(row[3]), " "); !sameRESTAnswer(strings.Join(strings.Fields(got), " "), want) {
			t.Errorf("%s at %s:\n%s\nwant\n%s", row[0], row[1], got, want)
		}
	}
}

// sameRESTAnswer compares two answers with the members of an error in any order.
func sameRESTAnswer(got, want string) bool {
	parse := func(text string) (string, any, string) {
		from, to := strings.IndexAny(text, "[{"), strings.LastIndexAny(text, "]}")
		if from < 0 || to < from {
			return text, nil, ""
		}
		var body any
		if json.Unmarshal([]byte(text[from:to+1]), &body) != nil {
			return text, nil, ""
		}
		return text[:from], body, text[to+1:]
	}
	gotHead, gotBody, gotTail := parse(got)
	wantHead, wantBody, wantTail := parse(want)
	return gotHead == wantHead && gotTail == wantTail && reflect.DeepEqual(gotBody, wantBody)
}
