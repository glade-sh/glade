package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func importedServer(t *testing.T, objects ...storage.FixtureObject) (*Server, *storage.SQLiteStore) {
	t.Helper()
	org := testOrg()
	fixture := storage.NewFixture()
	fixture.Objects = objects
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "imports.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := NewWithStore(&loaded, store)
	t.Cleanup(func() { _ = s.Close() })
	return s, store
}

func postImportedRows(t *testing.T, h http.Handler, mode string, objects ...storage.FixtureObject) {
	t.Helper()
	fixture := storage.NewFixture()
	fixture.Objects = objects
	body, err := json.Marshal(fixture)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", serverTestDataPath+"/glade/fixture?mode="+mode, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("fixture %s HTTP %d", mode, rec.Code)
	}
}

func runAfterImport(t *testing.T, h http.Handler, source string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/services/data/v67.0/tooling/executeAnonymous?anonymousBody="+url.QueryEscape(source), nil))
	var result struct{ Success, Compiled bool }
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil || !result.Success {
		t.Fatalf("Tooling HTTP %d, compiled %v, success %v", rec.Code, result.Compiled, result.Success)
	}
}

func approvalDefinitionFixture() storage.FixtureObject {
	return storage.FixtureObject{Name: "ProcessDefinition", Records: []storage.FixtureRecord{{
		ID: "04a000000000001", Fields: map[string]storage.Value{"TableEnumOrId": storage.StringValue("Account"), "State": storage.StringValue("Active")},
	}}}
}

const submitAfterImport = `
Account a = new Account(Name='New');
insert a;
Approval.ProcessSubmitRequest r = new Approval.ProcessSubmitRequest();
r.setObjectId(a.Id);
System.assert(Approval.process(r).isSuccess());`

func TestImportedApprovalsSurviveFixtureMerge(t *testing.T) {
	instances := func(id storage.ID) storage.FixtureObject {
		return storage.FixtureObject{Name: "ProcessInstance", Records: []storage.FixtureRecord{{ID: id, Fields: map[string]storage.Value{"Status": storage.StringValue("Approved")}}}}
	}
	s, store := importedServer(t, approvalDefinitionFixture(), instances("04g100000000002"))
	postImportedRows(t, s, "merge", instances("04g100000000003"))
	runAfterImport(t, s, submitAfterImport)
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	rows := saved.Objects["ProcessInstance"].Records
	if len(rows) != 3 || rows["04g100000000002"].Fields["Status"].String != "Approved" || rows["04g100000000003"].Fields["Status"].String != "Approved" {
		t.Fatalf("approval changed an imported instance, %d rows remain", len(rows))
	}
}

func TestImportedEndOfRange(t *testing.T) {
	t.Run("accounts", func(t *testing.T) {
		s, store := importedServer(t, storage.FixtureObject{Name: "Account", Records: []storage.FixtureRecord{{ID: "001ZZZZZZZZZZZZ"}}})
		runAfterImport(t, s, `insert new Account(Name='New');`)
		saved, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		rows := saved.Objects["Account"].Records
		if len(rows) != 2 || rows["001100000000001"].Fields["Name"].String != "New" {
			t.Fatal("missing low account ID")
		}
	})
	t.Run("jobs", func(t *testing.T) {
		s, store := importedServer(t, storage.FixtureObject{Name: "AsyncApexJob", Records: []storage.FixtureRecord{{ID: "707999999999999"}, {ID: "707000000000001"}}})
		host := newAsyncDrainHost(t, "67.0")
		s.SetProjectRuntime(*host.handler.Index, host.handler.runtime, host.handler.runtimeErr)
		runAfterImport(t, s, `
			Id a=System.enqueueJob(new AsyncCtrl.Q('one',false,false));
			Id b=System.enqueueJob(new AsyncCtrl.Q('two',false,false));
			System.assertNotEquals(a,b);`)
		saved, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		rows := saved.Objects["AsyncApexJob"].Records
		if len(rows) != 4 || rows["707000000000002"].ID == "" || rows["707000000000003"].ID == "" {
			t.Fatal("missing distinct free job IDs")
		}
		for id := range rows {
			if len(id) != 15 || storage.ValidateID(id) != nil {
				t.Fatal("invalid stored job ID")
			}
		}
	})
}

func TestImportedApprovalsSkipOccupiedIDs(t *testing.T) {
	// Recovery stops at EKE7. The next slots can still be occupied.
	owners := map[string]string{
		"ProcessInstance":         "04g",
		"ProcessInstanceStep":     "04h",
		"ProcessInstanceWorkitem": "04i",
	}
	objects := []storage.FixtureObject{approvalDefinitionFixture()}
	history := storage.FixtureObject{Name: "ProcessInstanceHistory"}
	for name, prefix := range owners {
		objects = append(objects, storage.FixtureObject{Name: name, Records: []storage.FixtureRecord{
			{ID: storage.ID(prefix + "ZZZZZZZZEKE7")},
			{ID: storage.ID(prefix + "ZZZZZZZZEKE8")},
			{ID: storage.ID(storage.ID18(prefix + "ZZZZZZZZEKE9"))},
		}})
		if name != "ProcessInstance" {
			history.Records = append(history.Records,
				storage.FixtureRecord{ID: storage.ID(prefix + "ZZZZZZZZEKEA")},
				storage.FixtureRecord{ID: storage.ID(storage.ID18(prefix + "ZZZZZZZZEKEB"))})
		}
	}
	objects = append(objects, history)
	s, store := importedServer(t, objects...)
	runAfterImport(t, s, submitAfterImport)
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	for name, prefix := range owners {
		want := storage.ID(prefix + "ZZZZZZZZEKEC")
		if name == "ProcessInstance" {
			want = storage.ID(prefix + "ZZZZZZZZEKEA")
		} else if saved.Objects[history.Name].Records[want].ID != want {
			t.Errorf("%s missing its new history row", name)
		}
		rows := saved.Objects[name].Records
		if len(rows) != 4 || rows[want].ID != want {
			t.Errorf("%s has %d rows, expected three imports and the first free ID", name, len(rows))
		}
	}
	if got := len(saved.Objects[history.Name].Records); got != 6 {
		t.Errorf("history has %d rows, want four imports and two mirrors", got)
	}
}

func TestRestartFixturePrefersExactKey(t *testing.T) {
	short := storage.ID("00110000000000A")
	long := storage.ID(storage.ID18(string(short)))
	h := newRestartTest(t)
	h.addByPeer(short, "Short")
	h.addByPeer(long, "Long")
	postImportedRows(t, h, "merge", storage.FixtureObject{Name: "Account", Records: []storage.FixtureRecord{
		{ID: short, Fields: map[string]storage.Value{"Name": storage.StringValue("First")}},
		{ID: long, Fields: map[string]storage.Value{"Name": storage.StringValue("Second")}},
	}})
	saved, err := h.peer.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, org := range []*storage.OrgState{h.current.Org, &saved} {
		rows := org.Objects["Account"].Records
		if len(rows) != 2 || rows[short].Fields["Name"].String != "First" || rows[long].Fields["Name"].String != "Second" {
			t.Fatal("merge did not update each exact key")
		}
	}
}
