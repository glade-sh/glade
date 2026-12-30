package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func (h *restartTest) call(method, target, contentType, body string) *httptest.ResponseRecorder {
	h.t.Helper()
	request := httptest.NewRequest(method, "/services/data/v65.0/"+target, strings.NewReader(body))
	request.Header.Set("Content-Type", contentType)
	recorder := httptest.NewRecorder()
	h.ServeHTTP(recorder, request)
	return recorder
}

func (h *restartTest) newJob(kind, body string) string {
	h.t.Helper()
	response := h.call(http.MethodPost, "jobs/"+kind, "application/json", body)
	var job struct{ ID string }
	if err := json.Unmarshal(response.Body.Bytes(), &job); err != nil || job.ID == "" {
		h.t.Fatalf("create %s job = HTTP %d: %s", kind, response.Code, response.Body)
	}
	return job.ID
}

// After a reset the ID in an old upload can name a new record, and old results
// belong to the org that is gone.
func TestRestartEndsJobsOfAReplacedOrg(t *testing.T) {
	const target storage.ID = "001000000000790"
	for name, tc := range map[string]struct {
		replace func(*storage.OrgState)
		lasts   bool
	}{
		"an ordinary save": {func(org *storage.OrgState) {}, true},
		"reset":            {storage.ResetNonPlatformData, false},
		"full reset":       {storage.ResetData, false},
		"replace fixture":  {storage.ClearAllRecords, false},
		"another org":      {func(org *storage.OrgState) { org.OrgID = "00D000000000BBB" }, false},
		// v0.5.5 and older do not count a reset, but start the IDs again.
		"reset by an older Glade": {func(org *storage.OrgState) {
			accounts := org.Objects["Account"]
			accounts.SetRecords(make(map[storage.ID]storage.Record))
			org.Objects["Account"] = accounts
			delete(org.IDSequences, "Account")
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			h := newRestartTest(t)
			if response := h.insert(strings.NewReader(`{"Name":"Uses an ID"}`)); response.Code != http.StatusCreated {
				t.Fatalf("insert = HTTP %d: %s", response.Code, response.Body)
			}
			h.addByPeer(target, "Before")
			ingest := h.newJob("ingest", `{"object":"Account","operation":"update","contentType":"CSV","lineEnding":"LF"}`)
			if response := h.call(http.MethodPut, "jobs/ingest/"+ingest+"/batches", "text/csv", "Id,Name\n"+string(target)+",Uploaded\n"); response.Code != http.StatusCreated {
				t.Fatalf("upload = HTTP %d: %s", response.Code, response.Body)
			}
			query := h.newJob("query", `{"operation":"query","query":"SELECT Id, Name FROM Account"}`)
			locator := h.current.storeQueryLocator(queryLocatorState{nextPath: "query", batchSize: 1, records: []storage.Record{
				{ID: target, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Before")}},
				{ID: target, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Before")}},
			}})
			deploy := h.current.createMetadataJob("deploy", true).ID

			org, err := h.peer.Load()
			if err != nil {
				t.Fatal(err)
			}
			tc.replace(&org)
			accounts := org.Objects["Account"]
			accounts.PutRecord(target, storage.Record{ID: target, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("After")}})
			org.Objects["Account"] = accounts
			if err := h.peer.Save(org); err != nil {
				t.Fatal(err)
			}

			closed := h.call(http.MethodPatch, "jobs/ingest/"+ingest, "application/json", `{"state":"UploadComplete"}`)
			results := h.call(http.MethodGet, "jobs/query/"+query+"/results", "", "")
			page := h.call(http.MethodGet, "query/"+locator+"-1", "", "")
			_, deployLasts := h.current.lookupMetadataJob(deploy, "deploy")
			if h.starts < 3 {
				t.Fatalf("the server did not start again, starts = %d", h.starts)
			}
			if tc.lasts {
				if closed.Code != http.StatusOK || results.Code != http.StatusOK || page.Code != http.StatusOK || !deployLasts {
					t.Fatalf("after an ordinary save: upload HTTP %d, results HTTP %d, page HTTP %d, deploy %t", closed.Code, results.Code, page.Code, deployLasts)
				}
				h.wantSaved("Uploaded")
				return
			}
			if closed.Code != http.StatusNotFound || deployLasts {
				t.Errorf("upload for the earlier org = HTTP %d: %s, deploy result kept %t", closed.Code, closed.Body, deployLasts)
			}
			for what, response := range map[string]*httptest.ResponseRecorder{"results": results, "page": page} {
				if response.Code < 400 || strings.Contains(response.Body.String(), "Before") {
					t.Errorf("%s of the earlier org = HTTP %d: %s", what, response.Code, response.Body)
				}
			}
			if !strings.Contains(page.Body.String(), "QUERY_LOCATOR_EXPIRED") {
				t.Errorf("page of the earlier org: %s", page.Body)
			}
			h.wantSaved("After")
		})
	}
}

func TestRestartKeepsABoundedNumberOfResults(t *testing.T) {
	h := newRestartTest(t)
	start := time.Now()
	var newest string
	restarts := 0
	fill := func(rows int) {
		h.current.bulkQueryJobs = make(map[string]bulkQueryJob)
		for i := range 2 * maxCarriedJobs {
			newest = fmt.Sprintf("query-%d-%d", restarts, i)
			h.current.bulkQueryJobs[newest] = bulkQueryJob{id: newest, created: start.Add(time.Duration(i) * time.Second), records: make([]storage.Record, rows)}
		}
	}
	for _, tc := range []struct{ rows, want int }{
		{1, maxCarriedJobs}, {maxCarriedJobRows / 4, 4}, {maxCarriedJobRows + 1, 1},
	} {
		fill(tc.rows)
		h.addByPeer(storage.ID(fmt.Sprintf("0010000000008%02d", restarts)), "Peer")
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/services/data/", nil))
		restarts++
		if h.starts != restarts+1 {
			t.Fatal("the server did not start again")
		}
		if _, ok := h.current.bulkQueryJobs[newest]; !ok || len(h.current.bulkQueryJobs) != tc.want {
			t.Errorf("results of %d rows each: %d kept, want %d with the newest %t", tc.rows, len(h.current.bulkQueryJobs), tc.want, ok)
		}
	}
}

func TestRestartReportsAnExpiredCarriedCursor(t *testing.T) {
	h := newRestartTest(t)
	locator := h.current.storeQueryLocator(queryLocatorState{nextPath: "query", batchSize: 1, records: make([]storage.Record, 2)})
	for i := range 2 {
		h.addByPeer(storage.ID(fmt.Sprintf("00100000000079%d", i)), "Peer")
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/services/data/", nil))
	}
	if h.starts != 3 {
		t.Fatalf("starts = %d, want 3", h.starts)
	}
	if _, ok := h.current.queryLocators[locator]; !ok {
		t.Fatal("the cursor was not carried")
	}
	h.current.deleteQueryLocator(locator)
	response := h.call(http.MethodGet, "query/"+locator+"-1", "", "")
	if !strings.Contains(response.Body.String(), "QUERY_LOCATOR_EXPIRED") {
		t.Errorf("expired cursor = HTTP %d: %s", response.Code, response.Body)
	}
	response = h.call(http.MethodGet, "query/"+locator[:len(locator)-6]+"000099-1", "", "")
	if strings.Contains(response.Body.String(), "QUERY_LOCATOR_EXPIRED") {
		t.Errorf("a cursor that was never issued = HTTP %d: %s", response.Code, response.Body)
	}
}

// A form of the database manager stays usable when another process saves, but
// never replaces what that process saved without saying so.
func TestDBManagerFormOutlivesAnotherSave(t *testing.T) {
	h := newRestartTest(t)
	const id = "001000000000771"
	const records = "/services/data/v65.0/glade/db-manager/objects/Account/records"
	var generation, version string
	request := func(method, path, name string) *httptest.ResponseRecorder {
		t.Helper()
		var body io.Reader
		if name != "" {
			body = bytes.NewBufferString(`{"fields":{"Name":{"state":"value","value":"` + name + `"}}}`)
		}
		r := httptest.NewRequest(method, path, body)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Sec-Fetch-Mode", "same-origin")
		r.Header.Set("X-Glade-DB-Generation", generation)
		if version != "" {
			r.Header.Set("X-Glade-Record-Version", version)
		}
		recorder := httptest.NewRecorder()
		h.ServeHTTP(recorder, r)
		return recorder
	}
	open := func() {
		t.Helper()
		var record struct{ Version string }
		response := request(http.MethodGet, records+"/"+id, "")
		if err := json.Unmarshal(response.Body.Bytes(), &record); err != nil || record.Version == "" {
			t.Fatalf("open record = HTTP %d: %s", response.Code, response.Body)
		}
		version = record.Version
	}
	refused := func(method, name string) {
		t.Helper()
		if response := request(method, records+"/"+id, name); response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "RECORD_CHANGED") {
			t.Fatalf("%s over a later save = HTTP %d: %s", method, response.Code, response.Body)
		}
	}
	saved := func(method, path, name string) {
		t.Helper()
		if response := request(method, path, name); response.Code != http.StatusOK {
			t.Fatalf("%s = HTTP %d: %s", method, response.Code, response.Body)
		}
	}
	h.addByPeer(id, "First")
	_, after, _ := strings.Cut(request(http.MethodGet, "/db", "").Body.String(), `data-generation="`)
	generation, _, _ = strings.Cut(after, `"`)
	open()

	h.addByPeer("001000000000772", "Another record")
	saved(http.MethodPatch, records+"/"+id, "Over my own state")
	refused(http.MethodPatch, "Rejected") // The form still shows the state before that save.

	open()
	h.addByPeer(id, "Changed by the peer")
	refused(http.MethodPatch, "Rejected")
	refused(http.MethodDelete, "")
	h.wantSaved("Changed by the peer")
	saved(http.MethodPost, records, "New record")
	open()
	saved(http.MethodPatch, records+"/"+id, "Replaced knowingly")
	h.wantSaved("Replaced knowingly", "New record", "Another record")
	open()
	saved(http.MethodDelete, records+"/"+id, "")
}

// What was typed into a Visualforce form is on the page that refuses it.
func TestRefusedVisualforceFormShowsTheEntries(t *testing.T) {
	recorder := httptest.NewRecorder()
	writeRefusedVisualforceForm(recorder, errViewStateBeforeRestart, map[string]string{
		"page:form:name": "<b>Typed</b>", "page:form:empty": "", "__vf_csrf": "token", "com.salesforce.visualforce.ViewState": "state",
	})
	body := recorder.Body.String()
	if recorder.Code != http.StatusConflict || !strings.Contains(body, errViewStateBeforeRestart.Error()) ||
		!strings.Contains(body, "&lt;b&gt;Typed&lt;/b&gt;") || strings.Contains(body, "token") || strings.Contains(body, "page:form:empty") {
		t.Fatalf("refusal = HTTP %d: %s", recorder.Code, body)
	}
}

// Apex that began before a reset holds IDs of the earlier org.
func TestApexSaveIsRefusedAfterAReset(t *testing.T) {
	h := newRestartTest(t)
	const id storage.ID = "001000000000791"
	h.addByPeer(id, "Before")
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/services/data/", nil))
	s := h.current
	next := s.Org.Clone()
	accounts := next.Objects["Account"]
	accounts.PutRecord("001000000000792", storage.Record{ID: "001000000000792", Object: "Account", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Rejected"), "ParentId": storage.IDValue(id)}})
	next.Objects["Account"] = accounts
	h.resetByPeer()
	h.addByPeer(id, "After")
	for name, persist := range map[string]func(storage.OrgState) error{"once": s.persistApexCallOrg, "with retry": s.persistApexCallOrgWithRetry} {
		if err := s.commitApexCall(next, persist); err == nil || !strings.Contains(err.Error(), "another process changed the database") {
			t.Errorf("%s: save after the reset = %v, want a refusal", name, err)
		}
	}
	if reason := s.unsavedReason(); reason != "" {
		t.Errorf("the refusal keeps the server from starting again: %s", reason)
	}
	h.wantSaved("After")
}

// A user without administrator rights reads only the results of own jobs,
// before and after a restart.
func TestBulkQueryResultsBelongToTheirCreator(t *testing.T) {
	h := newRestartTest(t)
	setProfile := func(name string) {
		t.Helper()
		org, err := h.peer.Load()
		if err != nil {
			t.Fatal(err)
		}
		profiles := storage.NewObjectState(storage.ObjectDefinition{APIName: "Profile", KeyPrefix: "00e"})
		profiles.PutRecord("00e000000000001", storage.Record{ID: "00e000000000001", Object: "Profile", Fields: map[string]storage.Value{"Name": storage.StringValue(name)}})
		org.Objects["Profile"] = profiles
		users := org.Objects["User"]
		if users.Definition.APIName == "" {
			users = storage.NewObjectState(storage.ObjectDefinition{APIName: "User", KeyPrefix: "005"})
		}
		users.PutRecord(defaultLocalUserID, storage.Record{ID: defaultLocalUserID, Object: "User", Fields: map[string]storage.Value{
			"IsActive": storage.BooleanValue(true), "ProfileId": storage.IDValue("00e000000000001")}})
		org.Objects["User"] = users
		if err := h.peer.Save(org); err != nil {
			t.Fatal(err)
		}
	}
	setProfile("Standard User")
	own := h.newJob("query", `{"operation":"query","query":"SELECT Id, Name FROM Account"}`)
	other := h.current.bulkQueryJobs[own]
	other.id, other.creator = "750000000000002", "005000000000999"
	h.current.bulkQueryJobs[other.id] = other
	check := func(when string, foreign int) {
		t.Helper()
		for _, suffix := range []string{"", "/results", "/results?maxRecords=1"} {
			for id, want := range map[string]int{own: http.StatusOK, other.id: foreign} {
				if response := h.call(http.MethodGet, "jobs/query/"+id+suffix, "", ""); response.Code != want {
					t.Errorf("%s: job %s%s = HTTP %d, want %d: %.200s", when, id, suffix, response.Code, want, response.Body)
				}
			}
		}
	}
	check("standard user", http.StatusNotFound)
	starts := h.starts
	h.addByPeer("001000000000793", "Peer")
	check("standard user after a restart", http.StatusNotFound)
	setProfile("System Administrator")
	check("administrator", http.StatusOK)
	if h.starts != starts+2 {
		t.Errorf("starts = %d, want %d", h.starts, starts+2)
	}
}

func TestRestartKeepsOpenBulkV1Jobs(t *testing.T) {
	h := newRestartTest(t)
	start := time.Now()
	jobs := make(map[string]bulkV1Job)
	for i := range maxCarriedJobs + 5 {
		for _, state := range []string{"Open", "Closed"} {
			id := fmt.Sprintf("%s-%03d", state, i)
			jobs[id] = bulkV1Job{ID: id, State: state, created: start.Add(time.Duration(i) * time.Second), Batches: map[string]bulkV1Batch{}}
		}
	}
	for i := range 6 {
		id := fmt.Sprintf("batch-%d", i)
		jobs["Open-000"].Batches[id] = bulkV1Batch{ID: id, JobID: "Open-000", created: start.Add(time.Duration(i) * time.Second), Results: make([]bulkCSVResult, maxCarriedJobRows/4)}
	}
	h.current.bulkV1Jobs = jobs
	h.addByPeer("001000000000794", "Peer")
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/services/data/", nil))
	counts := map[string]int{}
	for _, job := range h.current.bulkV1Jobs {
		counts[job.State]++
	}
	if counts["Open"] != maxCarriedJobs+5 || counts["Closed"] != maxCarriedJobs {
		t.Errorf("kept %v, want every open job and %d closed ones", counts, maxCarriedJobs)
	}
	kept := h.current.bulkV1Jobs["Open-000"].Batches
	if _, newest := kept["batch-5"]; len(kept) != 4 || !newest {
		t.Errorf("kept %d batches, the newest %t, want the 4 newest", len(kept), newest)
	}
	if len(jobs["Open-000"].Batches) != 6 {
		t.Error("the restart changed the jobs of the server it replaced")
	}
}

// Every server on one database names an org alike, whether it saw the reset or
// started after it.
func TestDatabaseGenerationIsTheSameAfterAProcessRestart(t *testing.T) {
	h := newRestartTest(t)
	restarted := func() uint64 {
		t.Helper()
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/services/data/", nil))
		fresh, err := h.start()
		if err != nil {
			t.Fatal(err)
		}
		defer fresh.Close()
		if fresh.dbGeneration != h.current.dbGeneration {
			t.Errorf("a new process names the org %d, this one %d", fresh.dbGeneration, h.current.dbGeneration)
		}
		return fresh.dbGeneration
	}
	seen := map[uint64]bool{restarted(): true}
	h.resetByPeer()
	seen[restarted()] = true
	if response := h.call(http.MethodPost, "glade/reset/data", "application/json", ""); response.Code != http.StatusOK {
		t.Fatalf("reset = HTTP %d: %s", response.Code, response.Body)
	}
	seen[restarted()] = true
	if len(seen) != 3 {
		t.Errorf("two resets left %d names, want 3", len(seen))
	}
}
