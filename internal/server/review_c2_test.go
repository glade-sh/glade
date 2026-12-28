package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// An upsert by external id changes the owner only for a user who may transfer
// the record, as a PATCH by id does.
func TestSignedInExternalIDUpsertChecksTransfer(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	org := f.s.Org
	object := org.Objects["Entry__c"]
	field := object.Definition.Fields["Visible__c"]
	field.ExternalID = true
	object.Definition.Fields["Visible__c"] = field
	object.Records[f.hidden].Fields["Visible__c"] = storage.StringValue("Other")
	org.Objects["Entry__c"] = object
	gen := storage.NewStandardIDGenerator()
	id, err := gen.Next("AccountShare")
	if err != nil {
		t.Fatal(err)
	}
	share := org.Objects["Entry__Share"]
	share.PutRecord(id, storage.Record{Object: "Entry__Share", ID: id, Fields: map[string]storage.Value{
		"UserOrGroupId": storage.IDValue(f.actor), "ParentId": storage.IDValue(f.hidden), "AccessLevel": storage.StringValue("Edit"), "RowCause": storage.StringValue("Manual"),
	}})
	org.Objects["Entry__Share"] = share
	body := `{"OwnerId":"` + string(f.actor) + `"}`
	for _, path := range []string{"sobjects/Entry__c/" + string(f.hidden), "sobjects/Entry__c/Visible__c/Other"} {
		if w := f.request("PATCH", path, body); w.Code < 400 {
			t.Errorf("%s: transfer by an editor answered %d", path, w.Code)
		}
		if owner := f.s.Org.Objects["Entry__c"].Records[f.hidden].System.OwnerID; owner != defaultLocalUserID {
			t.Fatalf("%s moved the owner to %s", path, owner)
		}
	}
	// The same edit without the owner still goes through.
	if w := f.request("PATCH", "sobjects/Entry__c/Visible__c/Other", `{"Name":"Changed"}`); w.Code >= 300 {
		t.Errorf("edit by external id: %d %.140s", w.Code, w.Body)
	}
}

// v0.5.4 refused a Contact Id on an Account upsert. A trigger on the object
// must not turn it into an insert.
func TestBulkUpsertWrongPrefixIDWithTrigger(t *testing.T) {
	root := deployProject(t, map[string]string{"classes/Anchor.cls": "public class Anchor {}"})
	org := testOrg()
	s := deployServer(t, root, &org, nil)
	deployTriggers(t, s, "67.0", `{"testLevel":"NoTestRun"}`, map[string]string{"KeepRow": "trigger KeepRow on Account (before insert) {}"})
	before := len(org.Objects["Account"].Records)
	job := createBulkV1TestJob(t, s.server, "upsert", "Account", "Id")
	w := httptest.NewRecorder()
	s.server.ServeHTTP(w, httptest.NewRequest(http.MethodPost, bulkV1TestPath+"/job/"+job+"/batch", strings.NewReader("Id,Name\n003000000000001,wrong\n")))
	if got := len(s.server.Org.Objects["Account"].Records); got != before {
		t.Fatalf("upload HTTP %d inserted %d accounts", w.Code, got-before)
	}
}

// A class that a deployment saved is as runnable by the worker of a server
// without a project as one created through the Tooling API.
func TestStandaloneDeployedSchedule(t *testing.T) {
	store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "state.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	org := testOrg()
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	h, err := NewRestartingServer(func() (*Server, error) {
		loaded, err := store.Load()
		if err != nil {
			return nil, err
		}
		return NewWithStoreAndSource(&loaded, store, SourceMetadata{}), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(); store.Close() })
	send := func(method, path string, body []byte, contentType string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(string(body)))
		if contentType != "" {
			r.Header.Set("Content-Type", contentType)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	tick := "public class Tick implements Schedulable { public void execute(SchedulableContext c){insert new Account(Name='tick');} }"
	body := deployPackageBody(t, "67.0", `{"testLevel":"NoTestRun"}`, map[string]string{"Tick": tick}, nil, nil)
	if w := send(http.MethodPost, gateBase("67")+"metadata/deployRequest", body, "multipart/form-data; boundary=B"); w.Code != http.StatusCreated {
		t.Fatalf("deploy: HTTP %d %s", w.Code, w.Body)
	}
	submit := "System.schedule('tick','0 0 * * * ?',new Tick());"
	if w := send(http.MethodGet, gateBase("67")+"tooling/executeAnonymous/?anonymousBody="+url.QueryEscape(submit), nil, ""); !strings.Contains(w.Body.String(), `"success":true`) {
		t.Fatalf("schedule: HTTP %d %s", w.Code, w.Body)
	}
	waiting, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	job := waiting.LocalJob(waiting.DueLocalJob(time.Now().Add(4 * time.Hour)))
	if job.Due.IsZero() {
		t.Fatal("no scheduled job")
	}
	if ran, err := h.RunDueJob(job.Due); !ran || err != nil {
		t.Fatalf("the deployed class did not run: ran=%t err=%v", ran, err)
	}
}

// A reset removes the records, and with them the pages cut from them.
func TestResetClearsQueryPages(t *testing.T) {
	org := testOrg()
	for _, id := range []storage.ID{"001000000000001", "001000000000002"} {
		org.Objects["Account"].Records[id] = storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Kept")}}
	}
	s := &gatePageState{server: New(&org)}
	page := s.send("GET", gateBase("68")+"query?batchSize=1&q="+url.QueryEscape("SELECT Name FROM Account"), nil, nil)
	next, _ := gateObject(page.data)["nextRecordsUrl"].(string)
	if next == "" {
		t.Fatalf("no second page: HTTP %d %s", page.code, page.raw)
	}
	if r := s.send("POST", gateBase("68")+"glade/reset/data", nil, nil); r.code != 200 {
		t.Fatalf("reset: HTTP %d %s", r.code, r.raw)
	}
	if r := s.send("GET", next, nil, nil); r.code == 200 {
		t.Errorf("a removed row is still served: %s", r.raw)
	}
}
