package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

type stalledDownload struct {
	*httptest.ResponseRecorder
	started, resume chan struct{}
}

func (d *stalledDownload) Write(b []byte) (int, error) {
	if d.Body.Len() == 0 {
		close(d.started)
		<-d.resume
	}
	return d.ResponseRecorder.Write(b)
}

func TestRestartLeavesDownloadOnOldServer(t *testing.T) {
	h := newRestartTest(t)
	old := h.current
	token, err := issueTokenFor(old, string(storage.DefaultUserID))
	if err != nil {
		t.Fatal(err)
	}
	d := &stalledDownload{httptest.NewRecorder(), make(chan struct{}), make(chan struct{})}
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.ServeHTTP(d, httptest.NewRequest("GET", "/services/data/", nil))
	}()
	<-d.started
	h.addByPeer("001000000000774", "Peer")
	result := make(chan *httptest.ResponseRecorder, 1)
	go func() { result <- h.insert(strings.NewReader(`{"Name":"Later"}`)) }()
	select {
	case resp := <-result:
		if resp.Code != http.StatusCreated {
			t.Errorf("insert during download = HTTP %d", resp.Code)
		}
		if _, _, err := old.Store.(*storage.SQLiteStore).ChangedSinceLoad(); err == nil {
			t.Error("a download keeps the replaced server open")
		}
		if _, valid := issuedTokenUser(token); valid {
			t.Error("old credential still accepted while the response drains")
		}
	case <-time.After(2 * time.Second):
		t.Error("a stalled download blocked the next request")
		close(d.resume)
		<-done
		<-result
		return
	}
	close(d.resume)
	<-done
	h.wantSaved("Peer", "Later")
}

func TestRestartBoundsWaitForWrite(t *testing.T) {
	h := newRestartTest(t)
	body, send := io.Pipe()
	running := make(chan *httptest.ResponseRecorder, 1)
	go func() { running <- h.insert(body) }()
	if _, err := io.WriteString(send, `{"Name":`); err != nil {
		t.Fatal(err)
	}
	h.addByPeer("001000000000775", "Peer")
	result := make(chan *httptest.ResponseRecorder, 1)
	go func() { result <- h.insert(strings.NewReader(`{"Name":"Rejected"}`)) }()
	select {
	case resp := <-result:
		if resp.Code != http.StatusInternalServerError || !strings.Contains(resp.Body.String(), "another process changed") {
			t.Errorf("expected stale save refusal, got %d", resp.Code)
		}
	case <-time.After(2 * time.Second):
		t.Error("a stalled writer blocked the next request")
		_ = send.Close()
		<-running
		<-result
		return
	}
	_, _ = io.WriteString(send, `"Rejected"}`)
	_ = send.Close()
	if resp := <-running; resp.Code != http.StatusInternalServerError {
		t.Errorf("running write = HTTP %d", resp.Code)
	}
	if resp := h.insert(strings.NewReader(`{"Name":"Later"}`)); resp.Code != http.StatusCreated {
		t.Fatalf("retry = HTTP %d", resp.Code)
	}
	h.wantSaved("Peer", "Later")
}

func TestRestartKeepsRepairedSequence(t *testing.T) {
	h := newRestartTest(t)
	s := h.current
	next := func(name string) storage.OrgState {
		org := s.Org.Clone()
		g := storage.NewRuntimeIDGeneratorForOrg(&org)
		g.Sequences["Account"] = org.IDSequences["Account"]
		id, err := g.Next("Account")
		if err != nil {
			t.Fatal(err)
		}
		org.IDSequences["Account"] = g.Sequences["Account"]
		addAccountForTest(&org, id, name)
		return org
	}
	conflict := next("Rejected")
	for id := range conflict.Objects["Account"].Records {
		h.addByPeer(id, "Peer")
	}
	if err := s.commitApexCall(conflict, s.persistApexCallOrg); !errors.Is(err, storage.ErrSQLiteWriteConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
	if s.Org.IDSequences["Account"] != 1 {
		t.Fatal("missing repair")
	}
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/services/data/", nil))
	if h.current != s {
		t.Fatal("restart lost the repaired counter")
	}
	unrelated := s.Org.Clone()
	addAccountForTest(&unrelated, "001000000000779", "Other")
	if err := s.commitApexCall(unrelated, s.persistApexCallOrg); err != nil {
		t.Fatal(err)
	}
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/services/data/", nil))
	if h.current != s {
		t.Fatal("unrelated delta cleared the repair")
	}
	if err := s.commitApexCall(next("Retry"), s.persistApexCallOrg); err != nil {
		t.Fatal(err)
	}
	h.wantSaved("Peer", "Retry", "Other")
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/services/data/", nil))
	if h.current == s || h.current.Org.IDSequences["Account"] != 2 {
		t.Fatal("stored counter did not allow a restart")
	}
}

func TestRestartScopesContinuations(t *testing.T) {
	h := newRestartTest(t)
	issue := func() []string {
		s := h.current
		deploy := s.createMetadataJob("deploy", true)
		retrieve := s.createMetadataJob("retrieve", false)
		locator := s.storeQueryLocator(queryLocatorState{})
		if !s.wasIssuedQueryLocator(locator) || !validRESTQueryLocatorID(locator) {
			t.Fatal("bad query locator")
		}
		secret, err := s.visualforceViewStateSecretBytes()
		if err != nil {
			t.Fatal(err)
		}
		token, err := issueTokenFor(s, string(storage.DefaultUserID))
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		carried := maps.Clone(s.bulkV1Jobs)
		s.createBulkV1Job(rec, httptest.NewRequest("POST", "/", strings.NewReader("<jobInfo><operation>insert</operation><object>Account</object><contentType>CSV</contentType></jobInfo>")))
		if len(s.bulkV1Jobs) != len(carried)+1 {
			t.Fatalf("v1 job = HTTP %d", rec.Code)
		}
		var bulk string
		for id := range s.bulkV1Jobs {
			if _, old := carried[id]; !old {
				bulk = id
			}
		}
		return []string{deploy.ID, retrieve.ID, locator, string(secret), token, bulk}
	}
	old := issue()
	h.addByPeer("001000000000773", "Peer")
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/services/data/", nil))
	now := issue()
	for i, kind := range []string{"deploy", "retrieve", "cursor", "view state", "access token", "v1 job"} {
		if old[i] == now[i] {
			t.Errorf("reused %s", kind)
		}
	}
	never := strings.TrimSuffix(old[2], "000001") + "000002"
	if !h.current.wasIssuedQueryLocator(old[2]) || h.current.wasIssuedQueryLocator(never) {
		t.Error("the new server does not know which locators the old one issued")
	}
	if _, ok := issuedTokenUser(old[4]); ok {
		t.Error("old access token survived restart")
	}
}

func TestRestartRejectsDelayedBulkCompletion(t *testing.T) {
	h := newRestartTest(t)
	const path = "/services/data/v65.0/jobs/ingest"
	call := func(method, target, contentType string, body io.Reader) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, target, body)
		r.Header.Set("Content-Type", contentType)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec
	}
	create := func(operation string) string {
		rec := call("POST", path, "application/json", strings.NewReader(`{"object":"Account","operation":"`+operation+`","contentType":"CSV","lineEnding":"LF"}`))
		var reply struct{ ID string }
		if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil || reply.ID == "" {
			t.Fatalf("create job = HTTP %d: %s", rec.Code, rec.Body)
		}
		return reply.ID
	}
	old := create("insert")
	rows := strings.NewReader("Name\nUploadedBefore\n")
	if rec := call("PUT", path+"/"+old+"/batches", "text/csv", rows); rec.Code != http.StatusCreated {
		t.Fatalf("upload = HTTP %d: %s", rec.Code, rec.Body)
	}
	h.addByPeer("001000000000776", "Peer")
	body, send := io.Pipe()
	defer send.Close()
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- call("PATCH", path+"/"+old, "application/json", body) }()
	if _, err := io.WriteString(send, `{"state":`); err != nil {
		t.Fatal(err)
	}
	now := create("delete")
	csv := bytes.NewBufferString("Id\n001000000000776\n")
	if rec := call("PUT", path+"/"+now+"/batches", "text/csv", csv); rec.Code != http.StatusCreated {
		t.Fatalf("upload = HTTP %d: %s", rec.Code, rec.Body)
	}
	_, _ = io.WriteString(send, `"UploadComplete"}`)
	_ = send.Close()
	if rec := <-done; rec.Code != http.StatusOK {
		t.Errorf("delayed completion of the open job = HTTP %d, want 200", rec.Code)
	}
	h.wantSaved("UploadedBefore")
	if job := h.current.bulkIngestJobs[now]; job.state != "Open" {
		t.Error("old completion ran the new job")
	}
	org, err := h.peer.Load()
	if err != nil {
		t.Fatal(err)
	}
	if row, ok := org.Objects["Account"].Records["001000000000776"]; !ok || row.System.IsDeleted {
		t.Error("old completion deleted the record")
	}
}
