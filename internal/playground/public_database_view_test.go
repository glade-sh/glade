package playground

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// publicViewStockObjects are the objects whose stock rows stay in the public
// database view.
var publicViewStockObjects = []string{
	"LeadStatus", "OpportunityStage", "Organization", "Pricebook2", "TaskPriority", "TaskStatus", "User",
}

type publicViewSession struct {
	t      *testing.T
	server *Server
	cookie *http.Cookie
}

func openPublicViewSession(t *testing.T) publicViewSession {
	t.Helper()
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	opts := ServerOptions{Public: true, RatePerMinute: 1000}
	// These tests are about the data. The 5s of the product are too short for the
	// first run on a slow machine.
	opts.RunTimeout = 30 * time.Second
	s := NewServer(ws, opts)
	t.Cleanup(s.Close)
	rec := httptest.NewRecorder()
	s.ServeHTTP(case339ResponseWriter{rec}, httptest.NewRequest(http.MethodGet, "/playground/", nil))
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("missing visitor session")
	}
	return publicViewSession{t: t, server: s, cookie: cookies[0]}
}

func (v publicViewSession) request(method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.AddCookie(v.cookie)
	rec := httptest.NewRecorder()
	v.server.ServeHTTP(case339ResponseWriter{rec}, req)
	return rec
}

func (v publicViewSession) run(code string) {
	v.t.Helper()
	body, err := json.Marshal(RunRequest{AnonymousBody: code})
	if err != nil {
		v.t.Fatal(err)
	}
	rec := v.request(http.MethodPost, "/playground/api/run", string(body))
	var result RunResult
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || result.Status != RunStatusPass {
		v.t.Fatalf("run: %d %.2000s", rec.Code, rec.Body.String())
	}
}

// database returns the public view's objects that have records, and the size of
// the response body.
func (v publicViewSession) database() (map[string]DatabaseObject, int) {
	v.t.Helper()
	rec := v.request(http.MethodGet, "/playground/api/database", "")
	if rec.Code != http.StatusOK {
		v.t.Fatalf("database: %d %.200s", rec.Code, rec.Body.String())
	}
	return databaseObjectsWithRecords(v.t, rec.Body.Bytes()), rec.Body.Len()
}

func databaseObjectsWithRecords(t *testing.T, body []byte) map[string]DatabaseObject {
	t.Helper()
	var snapshot DatabaseSnapshot
	if err := json.Unmarshal(body, &snapshot); err != nil {
		t.Fatal(err)
	}
	objects := map[string]DatabaseObject{}
	for _, object := range snapshot.Objects {
		if object.RecordCount > 0 {
			objects[object.Name] = object
		}
	}
	return objects
}

func (v publicViewSession) org() storage.OrgState {
	return currentOrg(v.t, v.server.sessions.items[v.cookie.Value].server.runner)
}

func databaseRowNames(object DatabaseObject, field string) []string {
	var names []string
	for _, row := range object.Rows {
		names = append(names, fmt.Sprint(row.Fields[field]))
	}
	slices.Sort(names)
	return names
}

func assertOnlyStockKeepObjects(t *testing.T, objects map[string]DatabaseObject) {
	t.Helper()
	var names []string
	for name := range objects {
		names = append(names, name)
	}
	slices.Sort(names)
	if !slices.Equal(names, publicViewStockObjects) {
		t.Fatalf("objects with records = %v, want %v", names, publicViewStockObjects)
	}
}

// This is the guard against stock growth: the seeded org may gain any amount of
// setup inventory and this must stay green, because the public view shows the
// visitor's records and not the stock.
func TestPublicDatabaseViewOfFreshSessionShowsOnlyStockKeepObjects(t *testing.T) {
	v := openPublicViewSession(t)
	objects, size := v.database()
	t.Logf("fresh public database body: %d bytes", size)
	assertOnlyStockKeepObjects(t, objects)
	if size >= 64*1024 {
		t.Fatalf("fresh public database body is %d bytes", size)
	}
}

// A run adds setup records for the workspace's own classes. Those stay
// visible; no record the session started with does.
func TestPublicDatabaseViewShowsNoStockInventoryAfterRunWithoutDML(t *testing.T) {
	v := openPublicViewSession(t)
	v.run("Integer x = 1;")
	objects, size := v.database()
	t.Logf("public database body after a run without DML: %d bytes", size)
	stock := baselineOrg()
	for name, object := range objects {
		if slices.Contains(publicViewStockObjects, name) {
			continue
		}
		for _, row := range object.Rows {
			if _, ok := stock.Objects[name].Records[storage.ID(row.ID)]; ok {
				t.Errorf("%s shows untouched stock record %s", name, row.ID)
			}
		}
	}
	for _, name := range []string{"FieldPermissions", "ObjectPermissions", "PermissionSet", "PermissionSetLicense", "Profile", "UserLicense", "UserRole"} {
		if object, ok := objects[name]; ok {
			t.Errorf("%s listed with %d records", name, object.RecordCount)
		}
	}
	if size >= 64*1024 {
		t.Fatalf("public database body is %d bytes", size)
	}
}

// Setup and other records cannot be written in one run, and each public run
// starts from the session's seed, so each kind of write is viewed on its own.
func TestPublicDatabaseViewShowsVisitorChanges(t *testing.T) {
	v := openPublicViewSession(t)
	assertOnly := func(objects map[string]DatabaseObject, name, want string) {
		t.Helper()
		object := objects[name]
		if got := databaseRowNames(object, "Name"); !slices.Equal(got, []string{want}) || object.RecordCount != 1 {
			t.Errorf("%s rows = %v (recordCount %d), want only %q", name, got, object.RecordCount, want)
		}
	}
	v.run("insert new Account(Name='ViewAccount');")
	objects, _ := v.database()
	assertOnly(objects, "Account", "ViewAccount")

	v.run("insert new PermissionSet(Name='ViewSet', Label='View Set'); " +
		"UserRole role = [SELECT Id, Name FROM UserRole ORDER BY Name LIMIT 1]; " +
		"role.Name = 'ViewRenamedRole'; update role;")
	objects, size := v.database()
	t.Logf("public database body after a run with DML: %d bytes", size)
	assertOnly(objects, "PermissionSet", "ViewSet")
	assertOnly(objects, "UserRole", "ViewRenamedRole")
}

func TestPublicDatabaseViewLeavesSessionOrgUnchanged(t *testing.T) {
	v := openPublicViewSession(t)
	v.run("Integer x = 1;")
	counts := func() map[string]int {
		out := map[string]int{}
		for name, object := range v.org().Objects {
			out[name] = len(object.Records)
		}
		return out
	}
	before := counts()
	v.database()
	after := counts()
	for name, count := range before {
		if after[name] != count {
			t.Fatalf("%s records changed by viewing: %d to %d", name, count, after[name])
		}
	}
	profiles := len(baselineOrg().Objects["Profile"].Records)
	v.run(fmt.Sprintf("System.assertEquals(%d, [SELECT COUNT() FROM Profile]);", profiles))
}

func TestLocalDatabaseViewKeepsStockInventory(t *testing.T) {
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(ws, ServerOptions{})
	defer s.Close()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/playground/api/database", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("local database: %d %.200s", rec.Code, rec.Body.String())
	}
	objects := databaseObjectsWithRecords(t, rec.Body.Bytes())
	org := currentOrg(t, s.runner)
	for _, name := range []string{"Profile", "FieldPermissions", "ObjectPermissions", "PermissionSetLicense"} {
		want := len(org.Objects[name].Records)
		if want == 0 || objects[name].RecordCount != want {
			t.Errorf("%s recordCount = %d, want %d", name, objects[name].RecordCount, want)
		}
	}
}

func TestPublicDatabaseViewKeepsEveryKindOfStockChange(t *testing.T) {
	stock := baselineOrg()
	var id storage.ID
	for candidate, record := range stock.Objects["UserRole"].Records {
		if name, ok := record.Fields["Name"]; ok && strings.ToUpper(name.String) != name.String && (id == "" || candidate < id) {
			id = candidate
		}
	}
	if id == "" {
		t.Fatal("no stock UserRole with a name")
	}
	for _, tc := range []struct {
		name   string
		change func(*storage.Record)
	}{
		{"letter case", func(r *storage.Record) {
			r.Fields["Name"] = storage.StringValue(strings.ToUpper(r.Fields["Name"].String))
		}},
		{"owner", func(r *storage.Record) { r.System.OwnerID = "005000000000099" }},
		{"deleted", func(r *storage.Record) { r.System.IsDeleted = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := baselineOrg()
			object := org.Objects["UserRole"]
			record := object.Records[id].Clone()
			tc.change(&record)
			object.PutRecord(id, record)
			org.Objects["UserRole"] = object
			total := len(object.Records)
			view := publicDatabaseOrg(org)
			records := view.Objects["UserRole"].Records
			if _, ok := records[id]; !ok || len(records) != 1 {
				t.Fatalf("view holds %d UserRole records, changed one present=%v", len(records), ok)
			}
			if len(org.Objects["UserRole"].Records) != total {
				t.Fatalf("filtering changed the input org: %d records, want %d", len(org.Objects["UserRole"].Records), total)
			}
		})
	}
}
