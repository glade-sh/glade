package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

type restartTest struct {
	*RestartingServer
	t      *testing.T
	peer   *storage.SQLiteStore
	starts int
}

func newRestartTest(t *testing.T) *restartTest {
	t.Helper()
	path := filepath.Join(t.TempDir(), "glade.db")
	peer, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = peer.Close() })
	if err := peer.Save(testOrg()); err != nil {
		t.Fatal(err)
	}
	h := &restartTest{t: t, peer: peer}
	h.RestartingServer, err = NewRestartingServer(func() (*Server, error) {
		h.starts++
		store, err := storage.OpenSQLite(path)
		if err != nil {
			return nil, err
		}
		org, _, _, err := store.LoadWithProjectBinding()
		if err != nil {
			return nil, err
		}
		srv := NewWithStore(&org, store)
		srv.OnClose = store.Close
		return srv, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

func (h *restartTest) insert(body io.Reader) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/services/data/v61.0/sobjects/Account", body)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	h.ServeHTTP(recorder, request)
	return recorder
}

// addByPeer commits an Account as another process.
func (h *restartTest) addByPeer(id storage.ID, name string) {
	h.t.Helper()
	before, err := h.peer.Load()
	if err != nil {
		h.t.Fatal(err)
	}
	after := before.Clone()
	accounts := after.Objects["Account"]
	accounts.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(name)}})
	after.Objects["Account"] = accounts
	if err := h.peer.SaveDelta(before, after); err != nil {
		h.t.Fatal(err)
	}
}

// resetByPeer deletes the records as another process.
func (h *restartTest) resetByPeer() {
	h.t.Helper()
	org, err := h.peer.Load()
	if err != nil {
		h.t.Fatal(err)
	}
	storage.ResetNonPlatformData(&org)
	if err := h.peer.Save(org); err != nil {
		h.t.Fatal(err)
	}
}

func (h *restartTest) wantSaved(names ...string) {
	h.t.Helper()
	org, err := h.peer.Load()
	if err != nil {
		h.t.Fatal(err)
	}
	found := map[string]bool{}
	for _, record := range org.Objects["Account"].Records {
		found[record.Fields["Name"].String] = true
	}
	for _, name := range names {
		if !found[name] {
			h.t.Errorf("Account %s is not saved", name)
		}
	}
	if found["Rejected"] {
		h.t.Error("a refused Account is saved")
	}
}

func TestRestartKeepsOnlyWhatClientsHold(t *testing.T) {
	h := newRestartTest(t)
	old := h.current
	if _, err := old.visualforceViewStateSecretBytes(); err != nil {
		t.Fatal(err)
	}
	old.bulkIngestJobs = map[string]bulkIngestJob{"job": {id: "job", state: "Open"}}
	cursor := old.storeQueryLocator(queryLocatorState{records: []storage.Record{{ID: "001000000000001"}}})
	token, err := issueTokenFor(old, string(storage.DefaultUserID))
	if err != nil {
		t.Fatal(err)
	}
	h.addByPeer("001000000000771", "Peer")
	if response := h.insert(strings.NewReader(`{"Name":"Later"}`)); response.Code != http.StatusCreated {
		t.Fatalf("insert = HTTP %d: %s", response.Code, response.Body)
	}
	now := h.current
	if now == old || h.starts != 2 {
		t.Fatalf("the server was not started again, starts = %d", h.starts)
	}
	if len(now.visualforceViewStateSecret) != 0 {
		t.Error("the new server accepts the forms of the old one")
	}
	if _, ok := now.queryLocators[cursor]; !ok || now.bulkIngestJobs["job"].state != "Open" {
		t.Error("the restart ended a query cursor or a Bulk job")
	}
	if _, valid := issuedTokenUserFor(token, now); valid {
		t.Error("a token of the old server is valid")
	}
	if _, _, err := old.Store.(*storage.SQLiteStore).ChangedSinceLoad(); err == nil {
		t.Error("the database of the old server is still open")
	}
	h.wantSaved("Peer", "Later")
}

// A request keeps its server until it ends. Its save is refused, and a request
// that waited goes to the new server.
func TestRestartWaitsForRunningRequests(t *testing.T) {
	h := newRestartTest(t)
	body, send := io.Pipe()
	running, waiting := make(chan *httptest.ResponseRecorder, 1), make(chan *httptest.ResponseRecorder, 1)
	go func() { running <- h.insert(body) }()
	if _, err := io.WriteString(send, `{"Name":`); err != nil { // the request is reading its body
		t.Fatal(err)
	}
	h.addByPeer("001000000000772", "Peer")
	go func() { waiting <- h.insert(strings.NewReader(`{"Name":"Waited"}`)) }()
	select {
	case response := <-waiting:
		t.Fatalf("the second insert did not wait: HTTP %d: %s", response.Code, response.Body)
	case <-time.After(200 * time.Millisecond):
	}
	if _, err := io.WriteString(send, `"Rejected"}`); err != nil {
		t.Fatal(err)
	}
	_ = send.Close()
	const message = "another process changed the database; this request was not completed; check what was saved before you send it again"
	if response := <-running; response.Code != http.StatusInternalServerError || !strings.Contains(response.Body.String(), message) || strings.Contains(response.Body.String(), "Restart") {
		t.Fatalf("running insert = HTTP %d: %s", response.Code, response.Body)
	}
	if response := <-waiting; response.Code != http.StatusCreated {
		t.Fatalf("waiting insert = HTTP %d: %s", response.Code, response.Body)
	}
	if h.starts != 2 {
		t.Errorf("starts = %d, want 2", h.starts)
	}
	h.wantSaved("Peer", "Waited")
}

func TestRestartContinuesClientSequences(t *testing.T) {
	h := newRestartTest(t)
	record := storage.Record{Object: "Notice__e"}
	for range 10 {
		h.RecordDevRun(DevRunEvent{})
		h.current.recordLocalPlatformEvent(record)
	}
	h.addByPeer("001000000000778", "Peer")
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/services/data/", nil))
	h.RecordDevRun(DevRunEvent{Reload: true})
	h.current.recordLocalPlatformEvent(record)
	poll := h.current.devRunEventsSinceLocked(10)
	if h.starts != 2 || poll.LatestSequence != 11 || len(poll.Runs) != 1 || !poll.Runs[0].Reload || h.current.localPlatformEvents.latest != 11 {
		t.Fatalf("starts %d, latest run %d, event %d", h.starts, poll.LatestSequence, h.current.localPlatformEvents.latest)
	}
}

func TestRestartCloseDrainsWrite(t *testing.T) {
	h := newRestartTest(t)
	body, send := io.Pipe()
	defer send.Close()
	result := make(chan *httptest.ResponseRecorder, 1)
	go func() { result <- h.insert(body) }()
	if _, err := io.WriteString(send, `{"Name":`); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- h.Close() }()
	select {
	case <-done:
		t.Error("close returned before commit")
	case <-time.After(2300 * time.Millisecond):
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/services/data/", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("admitted request after close: HTTP %d", rec.Code)
	}
	_, _ = io.WriteString(send, `"Admitted"}`)
	_ = send.Close()
	if rec := <-result; rec.Code != http.StatusCreated {
		t.Fatalf("admitted write HTTP %d", rec.Code)
	}
	if !t.Failed() {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	h.wantSaved("Admitted")
}

func TestRestartRefusesDeltaToUnsavedParent(t *testing.T) {
	h := newRestartTest(t)
	s := h.current
	const id storage.ID = "001000000000779"
	done := s.trackLiveWrites()
	storage.EnsureMutableObjectRecords(s.Org, "Account")
	addAccountForTest(s.Org, id, "Page")
	done()
	h.addByPeer(id, "Peer")
	after := s.Org.Clone()
	contacts := storage.NewObjectState(storage.ObjectDefinition{APIName: "Contact", KeyPrefix: "003", Fields: map[string]storage.Field{
		"AccountId": {APIName: "AccountId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
	}})
	const child storage.ID = "003000000000001"
	contacts.PutRecord(child, storage.Record{Object: "Contact", ID: child, Fields: map[string]storage.Value{"AccountId": storage.IDValue(storage.ID(storage.ID18(string(id))))}})
	after.Objects["Contact"] = contacts
	if err := s.commitApexCall(after, s.persistApexCallOrg); err == nil || !strings.Contains(err.Error(), "unsaved") {
		t.Fatalf("expected unsaved parent error, got %v", err)
	}
	disk, err := h.peer.Load()
	if err != nil || len(disk.Objects["Contact"].Records) != 0 || len(s.Org.Objects["Contact"].Records) != 0 {
		t.Fatal("partial save")
	}
	h.wantSaved("Peer")
	other := s.Org.Clone()
	addAccountForTest(&other, "001000000000780", "Unrelated")
	if err := s.commitApexCall(other, s.persistApexCallOrg); err != nil {
		t.Fatal(err)
	}
	h.wantSaved("Unrelated", "Peer")
}
