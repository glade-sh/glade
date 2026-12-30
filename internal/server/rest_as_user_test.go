package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

const userEvidence = "testdata/conformance/rest_as_user"

type signedInFixture struct {
	s                      *Server
	actor, hidden, visible storage.ID
	base                   string
}

func signedInServer(t testing.TB, profile, api string, count int) signedInFixture {
	t.Helper()
	return signedInProject(t, userEvidence, profile, api, count)
}

func signedInProject(t testing.TB, dir, profile, api string, count int) signedInFixture {
	t.Helper()
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := apextest.OrgFromIndex(typesys.Build(p, sch))
	s := NewWithSource(&org, SourceMetadata{Project: p})
	t.Cleanup(func() { s.Close() })
	gen := storage.NewRuntimeIDGeneratorForOrg(&org)
	next := func(name string) storage.ID {
		id, err := gen.NextUnoccupied(name, org.Objects[name].Records)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	var profileID storage.ID
	for id, row := range org.Objects["Profile"].Records {
		if storage.ProfileName(row) == profile {
			profileID = id
			break
		}
	}
	if profileID == "" {
		t.Fatalf("missing profile %s", profile)
	}
	fixture := signedInFixture{s: s, actor: next("User"), base: "/services/data/v" + api + "/"}
	users := org.Objects["User"]
	users.PutRecord(fixture.actor, storage.Record{Object: "User", ID: fixture.actor, Fields: map[string]storage.Value{"ProfileId": storage.IDValue(profileID), "IsActive": storage.BooleanValue(true)}})
	org.Objects["User"] = users
	object := org.Objects["Entry__c"]
	for i := 0; i <= count; i++ {
		id := next("Entry__c")
		name, owner := "Visible", fixture.actor
		if i == 0 {
			name, owner = "Invisible", defaultLocalUserID
			fixture.hidden = id
		} else if i == 1 {
			fixture.visible = id
		}
		object.PutRecord(id, storage.Record{Object: "Entry__c", ID: id, System: storage.SystemFields{OwnerID: owner}, Fields: map[string]storage.Value{
			"Name": storage.StringValue(name), "Visible__c": storage.StringValue("Sample"), "Secret__c": storage.StringValue("Hidden"),
		}})
	}
	org.Objects["Entry__c"] = object
	storage.RebuildObjectIndexes(&org, "Entry__c")
	return fixture
}

func (f signedInFixture) request(method, path, body string) *httptest.ResponseRecorder {
	if !strings.HasPrefix(path, "/") {
		path = f.base + path
	}
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if f.actor != "" {
		r.Header.Set("X-GLADE-User-Id", string(f.actor))
	}
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	f.s.ServeHTTP(w, r)
	return w
}

func TestSignedInQueryPages(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 3)
	admin := f
	admin.actor = ""
	q := "SELECT Name FROM Entry__c ORDER BY Name"
	w := f.request("GET", "query?batchSize=1&q="+url.QueryEscape(q), "")
	var page struct {
		TotalSize      int
		NextRecordsURL string
		Records        []struct{ Name string }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil || page.NextRecordsURL == "" {
		t.Fatalf("page: %d %s", w.Code, w.Body)
	}
	if page.TotalSize != 3 || len(page.Records) != 1 || page.Records[0].Name != "Visible" {
		t.Errorf("unexpected first page: %+v", page)
	}
	for _, method := range []string{"GET", "HEAD"} {
		if w := admin.request(method, page.NextRecordsURL, ""); w.Code != 400 {
			t.Errorf("foreign %s page: %d", method, w.Code)
		}
	}
	if w := f.request("GET", page.NextRecordsURL, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "Visible") {
		t.Errorf("own page: %d %s", w.Code, w.Body)
	}
	w = f.request("POST", "jobs/query", fmt.Sprintf(`{"operation":"queryAll","query":%q}`, q))
	var job struct{ ID string }
	if err := json.Unmarshal(w.Body.Bytes(), &job); err != nil || job.ID == "" {
		t.Fatalf("job: %d %s", w.Code, w.Body)
	}
	path := "jobs/query/" + job.ID
	for _, suffix := range []string{"", "/results", "/results?maxRecords=1"} {
		// As in v0.5.4: no captured row shows that Salesforce refuses this.
		if w := admin.request("GET", path+suffix, ""); w.Code != 200 {
			t.Errorf("another user's job %s: %d", suffix, w.Code)
		}
	}
	w = f.request("GET", path+"/results?maxRecords=1", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Visible") || strings.Contains(w.Body.String(), "Invisible") {
		t.Errorf("own CSV: %d %s", w.Code, w.Body)
	}
	locator := w.Header().Get("Sforce-Locator")
	if locator == "" || locator == "null" {
		t.Fatal("no next CSV page")
	}
	w = admin.request("GET", path+"/results?locator="+url.QueryEscape(locator), "")
	if w.Code != 200 {
		t.Error("another user's CSV page")
	}
}

// Any version that issues a query page must serve its continuation to the
// same user. Check the returned URL, including versions outside discovery.
func TestSignedInQueryContinuation(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			f := signedInServer(t, "Standard User", api, 2)
			w := f.request("GET", "query?batchSize=1&q=SELECT+Name+FROM+Entry__c", "")
			var page struct {
				NextRecordsURL string
				TotalSize      int
			}
			if json.Unmarshal(w.Body.Bytes(), &page) != nil || page.NextRecordsURL == "" || page.TotalSize != 2 {
				t.Fatalf("first page: HTTP %d, size %d", w.Code, page.TotalSize)
			}
			for _, method := range []string{"HEAD", "GET"} {
				w := f.request(method, page.NextRecordsURL, "")
				if w.Code != 200 || method == "GET" && (!strings.Contains(w.Body.String(), "Visible") || strings.Contains(w.Body.String(), "Invisible")) {
					t.Errorf("%s continuation: HTTP %d", method, w.Code)
				}
			}
		})
	}
}

func TestSignedInReadAndWriteBoundaries(t *testing.T) {
	f := signedInServer(t, "RestrictedReader", "68.0", 1)
	q := func(q string) *httptest.ResponseRecorder { return f.request("GET", "query?q="+url.QueryEscape(q), "") }
	for _, query := range []string{"SELECT Id FROM Entry__c ORDER BY Secret__c", "SELECT MAX(Secret__c) FROM Entry__c", "SELECT Id FROM Entry__c WHERE Secret__c = null"} {
		if w := q(query); w.Code != 400 || !strings.Contains(w.Body.String(), "INVALID_FIELD") {
			t.Errorf("hidden field in %s: %d", query, w.Code)
		}
	}
	for _, test := range []struct{ method, path, body string }{
		{"GET", "sobjects/Entry__c/recent", ""},
		{"GET", "composite/sobjects/Entry__c?fields=Name&ids=" + string(f.visible), ""},
		{"GET", "/lightning/local/records.json?object=Entry__c", ""},
		{"POST", "/lightning/wire/recordPickerSearch", `{"objectApiName":"Entry__c","fields":["Name","Secret__c"],"pageSize":1}`},
	} {
		w := f.request(test.method, test.path, test.body)
		raw := w.Body.String()
		if w.Code != 200 || !strings.Contains(raw, "Visible") || strings.Contains(raw, "Invisible") || strings.Contains(raw, "Hidden") {
			t.Errorf("%s: %d %.150s", test.path, w.Code, raw)
		}
	}
	if w := f.request("GET", "limits/recordCount?sObjects=Entry__c", ""); !strings.Contains(w.Body.String(), `"count":1`) {
		t.Errorf("count %s", w.Body)
	}
	for _, test := range []struct{ method, path, body string }{
		{"PATCH", "sobjects/Entry__c/" + string(f.visible), `{"Secret__c":null}`},
		{"POST", "ui-api/records", `{"apiName":"Entry__c","fields":{"Name":"Added"}}`},
		{"POST", "/lightning/wire/createRecord", `{"apiName":"Entry__c","fields":{"Name":"Added"}}`},
		{"POST", "/lightning/wire/deleteRecord", fmt.Sprintf(`{"recordId":%q}`, f.visible)},
		{"POST", "composite/sobjects", `{"records":[{"attributes":{"type":"Entry__c"},"Name":"Added"}]}`},
	} {
		w := f.request(test.method, test.path, test.body)
		rows := f.s.Org.Objects["Entry__c"].Records
		if len(rows) != 2 || rows[f.visible].System.IsDeleted || rows[f.visible].Fields["Secret__c"].String != "Hidden" {
			t.Fatalf("%s changed records (HTTP %d)", test.path, w.Code)
		}
	}
}

func TestSignedInUnrestrictedFallbacks(t *testing.T) {
	f := signedInServer(t, "Standard User", "67.0", 1)
	projectFiles := f.s.Source.Project
	actor := f.actor
	for _, mode := range []string{"admin", "no files", "unknown profile"} {
		f.actor = actor
		f.s.Source.Project = projectFiles
		switch mode {
		case "admin":
			f.actor = defaultLocalUserID
		case "no files":
			f.s.Source.Project = project.Project{}
		case "unknown profile":
			delete(f.s.Org.Objects["User"].Records[actor].Fields, "ProfileId")
		}
		w := f.request("GET", "query?q="+url.QueryEscape("SELECT Secret__c FROM Entry__c"), "")
		if w.Code != 200 || strings.Count(w.Body.String(), "Hidden") != 2 {
			t.Errorf("%s: %d %s", mode, w.Code, w.Body)
		}
	}
}

func TestSignedInCompositeAccess(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	body := fmt.Sprintf(`{"compositeRequest":[{"method":"GET","referenceId":"count","url":"%squery?q=SELECT+COUNT()+FROM+Entry__c","httpHeaders":{"X-GLADE-User-Id":%q}}]}`, f.base, defaultLocalUserID)
	w := f.request("POST", "composite", body)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"totalSize":1`) {
		t.Errorf("wrong composite actor: %d %.180s", w.Code, w.Body)
	}
	for _, atomic := range []bool{true, false} {
		body = fmt.Sprintf(`{"allOrNone":%t,"records":[{"attributes":{"type":"Entry__c"},"Id":%q,"Name":"Other"},{"attributes":{"type":"Entry__c"},"Id":%q,"Name":"Mine"}]}`, atomic, f.hidden, f.visible)
		w = f.request("PATCH", "composite/sobjects", body)
		var results []struct{ Success bool }
		if err := json.Unmarshal(w.Body.Bytes(), &results); err != nil || len(results) != 2 || results[0].Success || results[1].Success == atomic {
			t.Errorf("allOrNone=%v: %d %.180s", atomic, w.Code, w.Body)
		}
		rows := f.s.Org.Objects["Entry__c"].Records
		if rows[f.hidden].Fields["Name"].String != "Invisible" || (rows[f.visible].Fields["Name"].String == "Mine") == atomic {
			t.Errorf("wrong commit for allOrNone=%v", atomic)
		}
	}
}

func TestSignedInSearchAndProjection(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	for _, q := range []string{"SELECT FIELDS(ALL) FROM Entry__c LIMIT 10", "SELECT Name FROM Entry__c WITH SYSTEM_MODE LIMIT 1"} {
		w := f.request("GET", "query?q="+url.QueryEscape(q), "")
		if w.Code != 200 || !strings.Contains(w.Body.String(), "Visible") || strings.Contains(w.Body.String(), "Invisible") || strings.Contains(w.Body.String(), "Secret__c") {
			t.Errorf("query %s: %d %.180s", q, w.Code, w.Body)
		}
	}
	w := f.request("GET", "search?q="+url.QueryEscape("FIND {Visible} RETURNING Entry__c(Id,Name LIMIT 1)"), "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Visible") || strings.Contains(w.Body.String(), "Secret__c") {
		t.Errorf("search: %d %.180s", w.Code, w.Body)
	}
}

func TestSignedInLocalData(t *testing.T) {
	f := signedInServer(t, "RestrictedReader", "68.0", 1)
	path := "glade/db-manager/objects/Entry__c/records"
	w := f.request("GET", path, "")
	if w.Code != 200 || strings.Contains(w.Body.String(), "Invisible") || strings.Contains(w.Body.String(), "Hidden") || !strings.Contains(w.Body.String(), "Visible") {
		t.Errorf("record list: %d %.150s", w.Code, w.Body)
	}
	w = f.request("DELETE", path+"/"+string(f.visible), "")
	if w.Code < 400 || f.s.Org.Objects["Entry__c"].Records[f.visible].System.IsDeleted {
		t.Error("database manager allowed delete")
	}
	for _, path := range []string{"glade/fixture", "glade/reset"} {
		method := "GET"
		if path == "glade/reset" {
			method = "POST"
		}
		// The local org tools serve every signed-in user, as in v0.5.4.
		if w := f.request(method, path, ""); w.Code != 200 {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
}

func TestSignedInExternalKeyAndSharing(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	org := f.s.Org
	object := org.Objects["Entry__c"]
	field := object.Definition.Fields["Visible__c"]
	field.ExternalID = true
	object.Definition.Fields["Visible__c"] = field
	object.Records[f.hidden].Fields["Visible__c"] = storage.StringValue("Other")
	org.Objects["Entry__c"] = object
	path := "sobjects/Entry__c/Visible__c/Other"
	for _, method := range []string{"GET", "PATCH", "DELETE"} {
		body := ""
		if method == "PATCH" {
			body = `{"Name":"Changed"}`
		}
		w := f.request(method, path, body)
		if w.Code < 400 {
			t.Errorf("%s by external ID: %d", method, w.Code)
		}
	}
	if r := org.Objects["Entry__c"].Records[f.hidden]; r.System.IsDeleted || r.Fields["Name"].String != "Invisible" {
		t.Fatal("external-key write changed hidden row")
	}
	share := org.Objects["Entry__Share"]
	gen := storage.NewStandardIDGenerator()
	id, err := gen.Next("AccountShare")
	if err != nil {
		t.Fatal(err)
	}
	share.PutRecord(id, storage.Record{Object: "Entry__Share", ID: id, Fields: map[string]storage.Value{
		"UserOrGroupId": storage.IDValue(f.actor), "ParentId": storage.IDValue(f.hidden), "AccessLevel": storage.StringValue("Read"), "RowCause": storage.StringValue("Manual"),
	}})
	org.Objects["Entry__Share"] = share
	if w := f.request("GET", path, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "Invisible") || strings.Contains(w.Body.String(), "Hidden") {
		t.Errorf("read share: %d %.140s", w.Code, w.Body)
	}
	if w := f.request("PATCH", path, `{"Name":"Changed"}`); w.Code != 400 {
		t.Errorf("read share allowed write: %d", w.Code)
	}
	share.Records[id].Fields["AccessLevel"] = storage.StringValue("Edit")
	if w := f.request("PATCH", path, `{"Name":"Changed"}`); w.Code >= 300 {
		t.Errorf("edit share: %d %.140s", w.Code, w.Body)
	}
}

func (f signedInFixture) observe(t *testing.T, name string) (int, any) {
	t.Helper()
	entry := "sobjects/Entry__c/"
	hidden, visible := entry+string(f.hidden), entry+string(f.visible)
	queries := map[string]string{
		"field": "SELECT Secret__c FROM Entry__c", "object": "SELECT Id FROM Vault__c", "count": "SELECT COUNT() FROM Entry__c",
		"filter": "SELECT Id FROM Entry__c WHERE Secret__c = 'Hidden'", "limit": "SELECT Name FROM Entry__c ORDER BY Name LIMIT 1", "all": "SELECT Name FROM Entry__c",
	}
	method, path, body := "GET", map[string]string{"global": "sobjects/", "describe": entry + "describe", "noDescribe": "sobjects/Vault__c/describe", "read": visible, "get": hidden, "getField": visible + "?fields=Secret__c"}[name], ""
	if q := queries[name]; q != "" {
		path = "query?q=" + url.QueryEscape(q)
		if name == "all" {
			path = "queryAll?q=" + url.QueryEscape(q)
		}
	}
	switch name {
	case "writeField":
		method, path, body = "PATCH", visible, `{"Secret__c":"Edited"}`
	case "patch":
		method, path, body = "PATCH", hidden, `{"Name":"Changed"}`
	case "delete":
		method, path = "DELETE", hidden
	case "allowedPatch":
		method, path, body = "PATCH", visible, `{"Visible__c":"Sample"}`
	case "search", "searchField", "searchObject":
		spec := map[string]string{"search": "Entry__c(Id)", "searchField": "Entry__c(Secret__c)", "searchObject": "Vault__c(Id)"}[name]
		path = "search?q=" + url.QueryEscape("FIND {Invisible} RETURNING "+spec)
	case "composite":
		method, path = "POST", "composite"
		body = fmt.Sprintf(`{"compositeRequest":[{"method":"GET","referenceId":"ref0","url":"%s%s"},{"method":"GET","referenceId":"ref1","url":"%squery?q=SELECT+Secret__c+FROM+Entry__c"},{"method":"GET","referenceId":"ref2","url":"%squery?q=SELECT+Id+FROM+Entry__c"}]}`, f.base, hidden, f.base, f.base)
	}
	if path == "" {
		t.Fatal("unknown observation", name)
	}
	w := f.request(method, path, body)
	if w.Code >= 400 {
		var faults []map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &faults); err != nil {
			t.Fatal(err)
		}
		var out []any
		for _, fault := range faults {
			out = append(out, []any{fault["errorCode"], fault["message"], fault["fields"]})
		}
		return w.Code, out
	}
	if w.Code == 204 {
		return w.Code, nil
	}
	var data map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	switch name {
	case "global", "read":
		var names []string
		if name == "global" {
			for _, item := range data["sobjects"].([]any) {
				n := item.(map[string]any)["name"].(string)
				if n == "Entry__c" || n == "Vault__c" {
					names = append(names, n)
				}
			}
		} else {
			for _, field := range []string{"Name", "Secret__c", "Visible__c"} {
				if _, ok := data[field]; ok {
					names = append(names, field)
				}
			}
		}
		slices.Sort(names)
		return w.Code, names
	case "describe":
		fields := map[string]any{}
		for _, item := range data["fields"].([]any) {
			field := item.(map[string]any)
			n := field["name"].(string)
			if n == "Name" || n == "Visible__c" || n == "Secret__c" {
				fields[n] = []any{field["createable"], field["updateable"]}
			}
		}
		return w.Code, []any{data["createable"], data["updateable"], data["deletable"], fields}
	case "composite":
		var out []any
		for _, item := range data["compositeResponse"].([]any) {
			x := item.(map[string]any)
			var value any
			switch b := x["body"].(type) {
			case []any:
				value = b[0].(map[string]any)["errorCode"]
			case map[string]any:
				value = b["totalSize"]
			}
			out = append(out, []any{x["httpStatusCode"], value})
		}
		return w.Code, out
	case "search", "searchField", "searchObject":
		return w.Code, len(data["searchRecords"].([]any))
	case "limit", "all":
		if rows, ok := data["records"].([]any); ok && len(rows) == 1 && rows[0].(map[string]any)["Name"] != "Visible" {
			t.Error("hidden row in query window")
		}
	}
	return w.Code, data["totalSize"]
}

// NATIVE testdata/conformance/rest_as_user/org.tsv REST 62.0 68.0
func TestRESTSignedInUser(t *testing.T) {
	raw, err := os.ReadFile(userEvidence + "/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")[1:]
	if len(rows) != 80 {
		t.Fatalf("observations = %d", len(rows))
	}
	fixtures := map[string]signedInFixture{}
	for _, line := range rows {
		fields := strings.Split(line, "\t")
		profile, api, name := fields[0], fields[1], fields[2]
		key := profile + "/" + api
		if _, ok := fixtures[key]; !ok {
			fixtures[key] = signedInServer(t, profile, api, 1)
		}
		t.Run(key+"/"+name, func(t *testing.T) {
			f := fixtures[key]
			status, out := f.observe(t, name)
			got, err := json.Marshal(out)
			if err != nil {
				t.Fatal(err)
			}
			if strconv.Itoa(status) != fields[3] || string(got) != fields[4] {
				t.Errorf("got %d %s, want %s %s", status, got, fields[3], fields[4])
			}
			if f.s.Org.Objects["Entry__c"].Records[f.hidden].System.IsDeleted || f.s.Org.Objects["Entry__c"].Records[f.hidden].Fields["Name"].String != "Invisible" {
				t.Error("hidden record changed")
			}
		})
	}
}

func TestSignedInBulkIngest(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	admin := f
	admin.actor = ""
	w := f.request("POST", "jobs/ingest", `{"operation":"update","object":"Entry__c"}`)
	var job struct{ ID string }
	if json.Unmarshal(w.Body.Bytes(), &job) != nil || job.ID == "" {
		t.Fatalf("create job: %d", w.Code)
	}
	path := "jobs/ingest/" + job.ID
	// Jobs stay open to other users: no captured row shows a refusal.
	if w := admin.request("GET", "jobs/ingest", ""); !strings.Contains(w.Body.String(), job.ID) {
		t.Error("another user's job not listed")
	}
	if w := admin.request("GET", path, ""); w.Code != 200 {
		t.Errorf("another user's job: %d", w.Code)
	}
	r := httptest.NewRequest("PUT", f.base+path+"/batches", strings.NewReader(fmt.Sprintf("Id,Name\n%s,TheirRow\n%s,MyRow\n", f.hidden, f.visible)))
	r.Header.Set("Content-Type", "text/csv")
	r.Header.Set("X-GLADE-User-Id", string(f.actor))
	w = httptest.NewRecorder()
	f.s.ServeHTTP(w, r)
	if w.Code != 201 {
		t.Fatalf("upload: %d %.160s", w.Code, w.Body)
	}
	if w := f.request("PATCH", path, `{"state":"UploadComplete"}`); w.Code != 200 {
		t.Fatalf("complete: %d", w.Code)
	}
	rows := f.s.Org.Objects["Entry__c"].Records
	if rows[f.hidden].Fields["Name"].String != "Invisible" || rows[f.visible].Fields["Name"].String != "MyRow" {
		t.Error("wrong row saved")
	}
	if w := f.request("GET", path+"/failedResults", ""); !strings.Contains(w.Body.String(), "INSUFFICIENT_ACCESS_OR_READONLY") {
		t.Errorf("failure: %d %.160s", w.Code, w.Body)
	}
	if w := admin.request("GET", path+"/successfulResults", ""); w.Code != 200 {
		t.Errorf("another user's results: %d", w.Code)
	}
}

func TestSignedInPartnerAndLightning(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	body := partnerSOAPEnvelope(fmt.Sprintf(`<urn:upsert><urn:externalIDFieldName>Id</urn:externalIDFieldName><urn:sObjects xsi:type="sf:Entry__c"><sf:Id>%s</sf:Id><sf:Name>Other</sf:Name></urn:sObjects></urn:upsert>`, f.hidden))
	w := f.request("POST", "/services/Soap/u/68.0", body)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "INSUFFICIENT_ACCESS_OR_READONLY") {
		t.Errorf("SOAP update: %d %.180s", w.Code, w.Body)
	}
	w = f.request("POST", "/lightning/wire/updateRecord", fmt.Sprintf(`{"fields":{"Id":%q,"Name":"Other"}}`, f.hidden))
	if w.Code < 400 && !strings.Contains(w.Body.String(), "error") {
		t.Error("wire allowed hidden row update")
	}
	w = f.request("POST", "/lightning/wire/updateRecord", fmt.Sprintf(`{"fields":{"Id":%q,"Name":"Mine"}}`, f.visible))
	if w.Code != 200 || strings.Contains(w.Body.String(), "Secret__c") {
		t.Errorf("own update: %d %.160s", w.Code, w.Body)
	}
	rows := f.s.Org.Objects["Entry__c"].Records
	if rows[f.hidden].Fields["Name"].String != "Invisible" || rows[f.visible].Fields["Name"].String != "Mine" || rows[f.visible].Fields["Secret__c"].String != "Hidden" {
		t.Error("incorrect or destructive write")
	}
}

func TestSignedInNestedProjections(t *testing.T) {
	f := signedInServer(t, "Standard User", "67.0", 1)
	for _, source := range []string{
		"SELECT Id FROM Entry__c WHERE OwnerId IN (SELECT OwnerId FROM Vault__c)",
		"SELECT Id FROM User WHERE Id IN (SELECT OwnerId FROM Entry__c WHERE Secret__c != null)",
		"SELECT e.Secret__c FROM Entry__c e",
		"SELECT Id FROM Entry__c WHERE sEcReT__c != null",
	} {
		w := f.request("GET", "query?q="+url.QueryEscape(source), "")
		if w.Code != 400 || (!strings.Contains(w.Body.String(), "INVALID_FIELD") && !strings.Contains(w.Body.String(), "INVALID_TYPE")) {
			t.Errorf("%s: %d %.160s", source, w.Code, w.Body)
		}
	}
	selfJoin := "SELECT Id FROM Entry__c WHERE OwnerId IN (SELECT OwnerId FROM Entry__c WHERE Secret__c != null)"
	if w := f.request("GET", "query?q="+url.QueryEscape(selfJoin), ""); w.Code != 400 || !strings.Contains(w.Body.String(), "MALFORMED_QUERY") {
		t.Error("self join must fail during parsing")
	}
	for _, q := range []string{"SELECT Id FROM Entry__c OFFSET 1", "SELECT COUNT(Id) n FROM Entry__c GROUP BY Name HAVING COUNT(Id)>1"} {
		w := f.request("GET", "query?q="+url.QueryEscape(q), "")
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"totalSize":0`) {
			t.Errorf("%s: %d %.160s", q, w.Code, w.Body)
		}
	}
}

func TestSignedInRelationships(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	org := f.s.Org
	obj := org.Objects["Entry__c"]
	obj.Definition = obj.Definition.Clone()
	field := obj.Definition.Fields["Visible__c"]
	field.Type = storage.FieldReference
	field.ReferenceTo = []string{"Entry__c"}
	field.RelationshipName = "Visible__r"
	obj.Definition.Fields["Visible__c"] = field
	obj.Definition.Relations = append(obj.Definition.Relations, storage.Relationship{Field: "Visible__c", ParentObjects: field.ReferenceTo, ParentRelationship: "Visible__r", ChildRelationship: "Links__r"})
	obj.Records[f.visible].Fields["Visible__c"] = storage.IDValue(f.hidden)
	obj.Records[f.hidden].Fields["Visible__c"] = storage.IDValue(f.visible)
	org.Objects["Entry__c"] = obj
	storage.RebuildObjectIndexes(org, "Entry__c")
	body := fmt.Sprintf(`{"Name":"Ref","Visible__c":%q}`, f.hidden)
	w := f.request("POST", "sobjects/Entry__c", body)
	if w.Code != 400 || !strings.Contains(w.Body.String(), "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY") || len(org.Objects["Entry__c"].Records) != 2 {
		t.Errorf("hidden lookup insert: %d %.150s", w.Code, w.Body)
	}
	// The name of a hidden parent shows, a hidden child does not
	// (../apextest/testdata/conformance/hidden_parent_access/rest.tsv).
	if w := f.request("GET", "query?q="+url.QueryEscape("SELECT Name,Visible__r.Name,Visible__r.OwnerId FROM Entry__c"), ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"Visible__r":{"Name":"Invisible","OwnerId":null`) {
		t.Errorf("hidden parent: %d %.300s", w.Code, w.Body)
	}
	for _, q := range []string{
		"SELECT Name,(SELECT Name FROM Links__r) FROM Entry__c",
	} {
		w := f.request("GET", "query?q="+url.QueryEscape(q), "")
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"Name":"Visible"`) || strings.Contains(w.Body.String(), "Invisible") {
			t.Errorf("%s: %d %.190s", q, w.Code, w.Body)
		}
	}
	for _, q := range []string{
		"SELECT Visible__r.Secret__c FROM Entry__c",
		"SELECT Name,(SELECT Secret__c FROM Links__r) FROM Entry__c",
		"SELECT Name,(SELECT Name FROM Links__r WHERE Secret__c!=null) FROM Entry__c",
	} {
		w := f.request("GET", "query?q="+url.QueryEscape(q), "")
		if w.Code != 400 || !strings.Contains(w.Body.String(), "INVALID_FIELD") {
			t.Errorf("%s: %d %.190s", q, w.Code, w.Body)
		}
	}
}

func TestSignedInLiveGrants(t *testing.T) {
	f := signedInServer(t, "RestrictedReader", "68.0", 1)
	admin := f
	admin.actor = ""
	q := "query?q=" + url.QueryEscape("SELECT Secret__c FROM Entry__c")
	if w := f.request("GET", q, ""); w.Code != 400 {
		t.Fatal("field readable before grant")
	}
	var set storage.ID
	for id, row := range f.s.Org.Objects["PermissionSet"].Records {
		if row.Fields["Name"].String == "EntryAdmin" {
			set = id
			break
		}
	}
	if set == "" {
		t.Fatal("missing permission set")
	}
	w := admin.request("POST", "sobjects/PermissionSetAssignment", fmt.Sprintf(`{"PermissionSetId":%q,"AssigneeId":%q}`, set, f.actor))
	var assignment struct{ ID string }
	if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &assignment) != nil || assignment.ID == "" {
		t.Fatalf("assign: %d %.160s", w.Code, w.Body)
	}
	if w := f.request("GET", q, ""); w.Code != 200 || strings.Count(w.Body.String(), "Hidden") != 1 {
		t.Errorf("effective grant: %d %.140s", w.Code, w.Body)
	}
	if w := admin.request("DELETE", "sobjects/PermissionSetAssignment/"+assignment.ID, ""); w.Code != 204 {
		t.Fatalf("revoke: %d", w.Code)
	}
	if w := f.request("GET", q, ""); w.Code != 400 {
		t.Error("stale field permission")
	}
}

func TestSignedInMetadataGrants(t *testing.T) {
	f := signedInServer(t, "RestrictedReader", "68.0", 1)
	for _, endpoint := range []struct{ method, path, body string }{
		{"POST", "/lightning/wire/getObjectInfo", `{"objectApiName":"Entry__c"}`},
		{"GET", "glade/db-manager/objects/Entry__c", ""},
	} {
		w := f.request(endpoint.method, endpoint.path, endpoint.body)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "Visible__c") || strings.Contains(w.Body.String(), "Secret__c") {
			t.Fatalf("%s: %d %.180s", endpoint.path, w.Code, w.Body)
		}
		var response map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"data", "capabilities"} {
			if payload, ok := response[key].(map[string]any); ok {
				response = payload
			}
		}
		for _, key := range []string{"createable", "updateable", "deletable"} {
			if response[key] != false {
				t.Errorf("%s: %s = %v", endpoint.path, key, response[key])
			}
		}
	}
}
