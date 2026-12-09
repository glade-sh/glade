package playground

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type case339BlockingResponse struct {
	case339ResponseWriter
	started chan<- struct{}
	release <-chan struct{}
}

func (w case339BlockingResponse) WriteHeader(status int) {
	w.case339ResponseWriter.WriteHeader(status)
	if status == http.StatusOK {
		w.started <- struct{}{}
		<-w.release
	}
}

func TestCase339PublicBoundsConcurrentRequests(t *testing.T) {
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(ws, ServerOptions{Public: true, RatePerMinute: 100})
	defer s.Close()
	const limit = 16
	cookies := make([]*http.Cookie, limit+1)
	for i := range cookies {
		initial := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/playground/api/workspace", nil)
		req.RemoteAddr = fmt.Sprintf("192.0.2.%d:12345", i+1)
		s.ServeHTTP(case339ResponseWriter{initial}, req)
		sessionCookies := initial.Result().Cookies()
		if initial.Code != http.StatusOK || len(sessionCookies) != 1 {
			t.Fatalf("session %d setup = %d %s", i, initial.Code, initial.Body)
		}
		cookies[i] = sessionCookies[0]
	}
	started := make(chan struct{}, limit+1)
	release := make(chan struct{})
	var group sync.WaitGroup
	launch := func(cookie *http.Cookie) <-chan int {
		result := make(chan int, 1)
		group.Add(1)
		go func() {
			defer group.Done()
			req := httptest.NewRequest(http.MethodGet, "/playground/api/workspace", nil)
			req.AddCookie(cookie)
			rec := httptest.NewRecorder()
			s.ServeHTTP(case339BlockingResponse{case339ResponseWriter{rec}, started, release}, req)
			result <- rec.Code
		}()
		return result
	}
	for i := 0; i < limit; i++ {
		launch(cookies[i])
	}
	for i := 0; i < limit; i++ {
		select {
		case <-started:
		case <-time.After(10 * time.Second):
			close(release)
			group.Wait()
			t.Fatal("requests did not reach response writes")
		}
	}
	extra := launch(cookies[limit])
	var status int
	select {
	case status = <-extra:
	case <-time.After(2 * time.Second):
	}
	close(release)
	group.Wait()
	if status != http.StatusServiceUnavailable {
		t.Fatalf("extra request status = %d, want admission rejection", status)
	}
}

func TestPublicSessionAdmissionDuringExampleRun(t *testing.T) {
	for _, tc := range []struct{ action, method, path, body string }{
		{"restore", "POST", "examples/load", `{"id":"trigger-contact-task"}`},
		{"save", "PUT", "files", `{"path":"editor.apex","content":"System.debug(2);","version":1}`},
		{"new class", "PUT", "files", `{"path":"force-app/main/default/classes/Editor.cls","content":"public class Editor {}"}`},
		{"delete", "DELETE", "files?path=editor.apex", ""},
	} {
		t.Run(tc.action, func(t *testing.T) { checkPublicEditorActionDuringRun(t, tc.method, tc.path, tc.body) })
	}
}

func checkPublicEditorActionDuringRun(t *testing.T, method, path, actionBody string) {
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(ws, ServerOptions{Public: true, ShowExamples: true, RunTimeout: time.Minute})
	defer s.Close()
	request := func(cookie *http.Cookie, method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/playground/api/"+path, strings.NewReader(body))
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		s.ServeHTTP(case339ResponseWriter{rec}, req)
		return rec
	}
	loaded := request(nil, http.MethodPost, "examples/load", `{"id":"trigger-contact-task"}`)
	var meta WorkspaceMetadata
	if loaded.Code != http.StatusOK || json.Unmarshal(loaded.Body.Bytes(), &meta) != nil || meta.AnonymousBody == "" {
		t.Fatalf("load example: %d", loaded.Code)
	}
	cookie := loaded.Result().Cookies()[0]
	session := s.sessions.items[cookie.Value]
	if rec := request(cookie, http.MethodPut, "files", `{"path":"editor.apex","content":"System.debug(1);"}`); rec.Code != http.StatusOK {
		t.Fatalf("create editor fixture: %d", rec.Code)
	}
	body, err := json.Marshal(RunRequest{AnonymousBody: meta.AnonymousBody})
	if err != nil {
		t.Fatal(err)
	}
	// The browser can send both database refreshes and Run together.
	session.server.runner.mu.Lock()
	var group sync.WaitGroup
	results := make(chan *httptest.ResponseRecorder, 6)
	launch := func(method, path, body string) {
		group.Go(func() { results <- request(cookie, method, path, body) })
	}
	launch(http.MethodGet, "database", "")
	launch(http.MethodGet, "database", "")
	launch(http.MethodPost, "run", string(body))
	unlock := sync.OnceFunc(session.server.runner.mu.Unlock)
	defer func() { unlock(); group.Wait() }()
	waitForActive := func(want int) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for {
			s.sessions.mu.Lock()
			active := session.active
			s.sessions.mu.Unlock()
			if active == want && len(s.requests) > 0 {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("active browser operations = %d, want %d", active, want)
			}
			time.Sleep(time.Millisecond)
		}
	}
	waitForActive(3)
	if slots := len(s.requests); slots != 1 {
		t.Errorf("one session occupied %d execution slots", slots)
	}
	if rec := request(cookie, http.MethodGet, "runs/latest", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"found":false`) {
		t.Fatalf("same-session latest run: %d %s", rec.Code, rec.Body)
	}
	if rec := request(cookie, http.MethodGet, "workspace", ""); rec.Code != http.StatusOK {
		t.Fatalf("same-session workspace: %d", rec.Code)
	}
	if rec := request(nil, http.MethodGet, "workspace", ""); rec.Code != http.StatusOK {
		t.Fatalf("other session: %d", rec.Code)
	}
	launch(http.MethodGet, "database", "")
	select {
	case rec := <-results:
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("extra session request: %d", rec.Code)
		}
	case <-time.After(time.Second):
		t.Fatal("extra session request queued")
	}
	launch(method, path, actionBody)
	waitForActive(4)
	if path != "examples/load" {
		launch(http.MethodPost, "examples/load", `{"id":"trigger-contact-task"}`)
		waitForActive(5)
	}
	launch(http.MethodPost, "reset", "")
	if path == "examples/load" {
		waitForActive(5)
	} else {
		waitForActive(6)
	}
	unlock()
	group.Wait()
	close(results)
	passed := false
	for rec := range results {
		if rec.Code != http.StatusOK {
			t.Fatalf("browser operation: %d %s", rec.Code, rec.Body)
		}
		passed = passed || strings.Contains(rec.Body.String(), `"status":"pass"`)
	}
	if !passed {
		t.Fatal("example run did not pass")
	}
}

func TestPublicRequestsBoundBeforeSessionLookup(t *testing.T) {
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(ws, ServerOptions{Public: true})
	defer s.Close()
	s.sessions.mu.Lock()
	results := make(chan int, 17)
	var group sync.WaitGroup
	for range cap(results) {
		group.Go(func() {
			rec := httptest.NewRecorder()
			s.ServeHTTP(case339ResponseWriter{rec}, httptest.NewRequest(http.MethodGet, "/playground/api/workspace", nil))
			results <- rec.Code
		})
	}
	defer func() { s.sessions.mu.Unlock(); group.Wait() }()
	select {
	case status := <-results:
		if status != http.StatusServiceUnavailable {
			t.Fatalf("pending requests: %d", status)
		}
	case <-time.After(time.Second):
		t.Fatal("17th request queued for lookup")
	}
	if slots := len(s.requests); slots != 0 {
		t.Fatalf("blocked session lookups occupied %d execution slots", slots)
	}
}

func TestPublicQueuedSaveReadsBodyBeforeSessionTurn(t *testing.T) {
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(ws, ServerOptions{Public: true})
	defer s.Close()
	synctest.Test(t, func(t *testing.T) {
		cookie, unblock := holdPublicSession(t, s)
		defer unblock()

		body := strings.NewReader(`{"path":"queued.apex","content":"System.debug(1);"}`)
		req := httptest.NewRequest(http.MethodPut, "/playground/api/files", body)
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		go s.ServeHTTP(case339ResponseWriter{rec}, req)
		synctest.Wait()
		if body.Len() != 0 {
			t.Fatal("save body was not read while reset held the session turn")
		}
		root := s.sessions.items[cookie.Value].server.workspace.Root
		if _, err := os.Stat(filepath.Join(root, "queued.apex")); !os.IsNotExist(err) {
			t.Fatalf("queued file before reset finished: stat error = %v", err)
		}
		unblock()
		synctest.Wait()
		var saved FileSaveResponse
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &saved) != nil || saved.File.Path != "queued.apex" {
			t.Fatalf("queued save: status %d, path %q", rec.Code, saved.File.Path)
		}
	})

	server := httptest.NewServer(s)
	defer server.Close()

	cookie, unblock := holdPublicSession(t, s)
	defer unblock()

	req, err := http.NewRequest(http.MethodPut, server.URL+"/playground/api/files", strings.NewReader(`{"path":"queued.apex","content":"System.debug(1);"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(cookie)
	// The HTTP server sends 100 Continue when it starts reading this save.
	req.Header.Set("Expect", "100-continue")
	req = req.WithContext(httptrace.WithClientTrace(t.Context(), &httptrace.ClientTrace{Got100Continue: unblock}))
	server.Client().Timeout = defaultPublicBodyTimeout + time.Second
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var saved FileSaveResponse
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&saved) != nil || saved.File.Path != "queued.apex" {
		t.Fatalf("queued save: status %d, path %q", resp.StatusCode, saved.File.Path)
	}
}

func holdPublicSession(t *testing.T, s *Server) (*http.Cookie, func()) {
	t.Helper()
	// Hold the session turn at the first request's response write.
	rec := httptest.NewRecorder()
	started, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release); <-done })
	go func() {
		defer close(done)
		s.ServeHTTP(case339BlockingResponse{case339ResponseWriter{rec}, started, release},
			httptest.NewRequest(http.MethodPost, "/playground/api/reset", nil))
	}()
	select {
	case <-started:
	case <-done:
		t.Fatalf("reset: %d", rec.Code)
	}

	return rec.Result().Cookies()[0], unblock
}

func TestPublicEditorStagesOneJSONValue(t *testing.T) {
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(ws, ServerOptions{Public: true, ShowExamples: true})
	defer s.Close()
	// Initialize the Apex runtime before measuring queued editor requests.
	if result, err := s.runner.Run(t.Context(), RunRequest{AnonymousBody: "System.debug(1);"}); err != nil || result.Status != RunStatusPass {
		t.Fatalf("initial Apex run: %s, %v", result.Status, err)
	}
	synctest.Test(t, func(t *testing.T) {
		cookie, unblock := holdPublicSession(t, s)
		defer unblock()
		reader, writer := io.Pipe()
		defer writer.Close()
		req := httptest.NewRequest(http.MethodPut, "/playground/api/files", reader)
		req.ProtoMajor, req.ContentLength = 2, -1
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		done := make(chan struct{})
		go func() { defer close(done); s.ServeHTTP(case339ResponseWriter{rec}, req) }()
		if _, err := io.WriteString(writer, `{"path":"queued.apex","content":"System.debug(1);"}`); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		select {
		case <-done:
			t.Fatal("editor responded while Reset held the session")
		default:
		}
		session := s.sessions.items[cookie.Value]
		if session.active != 2 {
			t.Fatalf("active requests after the JSON value = %d, want 2", session.active)
		}
		if _, err := os.Stat(filepath.Join(session.server.workspace.Root, "queued.apex")); !os.IsNotExist(err) {
			t.Fatal("editor changed the workspace while Reset held the session")
		}
		unblock()
		<-done
		if rec.Code != http.StatusOK {
			t.Fatalf("queued editor status = %d", rec.Code)
		}
	})
	for _, http2 := range []bool{false, true} {
		for _, tc := range []struct{ method, path, body, want string }{
			{"PUT", "files", `{"path":"saved.apex","content":"System.debug(1);"}`, "saved.apex"},
			{"POST", "examples/load", `{"id":"trigger-contact-task"}`, "trigger-contact-task"},
			{"POST", "run", `{"anonymousBody":"System.debug(1);"}`, `"status":"pass"`},
		} {
			t.Run(fmt.Sprintf("http2=%t/%s", http2, tc.path), func(t *testing.T) {
				observed, record := io.Pipe()
				server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					defer record.Close()
					r.Body = struct {
						io.Reader
						io.Closer
					}{io.TeeReader(r.Body, record), r.Body}
					s.ServeHTTP(w, r)
				}))
				server.EnableHTTP2 = http2
				server.StartTLS()
				defer server.Close()
				defer observed.Close()
				server.Client().Timeout = 2 * defaultPublicBodyTimeout
				body, tail := io.Pipe()
				defer tail.Close()
				req, err := http.NewRequestWithContext(t.Context(), tc.method, server.URL+"/playground/api/"+tc.path, body)
				if err != nil {
					t.Fatal(err)
				}
				// Hold a session operation until HTTP/1 has sent its final chunk.
				// HTTP/2 can send the response with the request stream still open.
				cookie, unblock := holdPublicSession(t, s)
				defer unblock()
				req.AddCookie(cookie)
				if !http2 {
					req = req.WithContext(httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{
						WroteRequest: func(httptrace.WroteRequestInfo) { unblock() },
					}))
				}
				// Closing the writer also releases HTTP/1's pending request write
				// when staging regresses and the held session never reads the body.
				readTimeout := time.AfterFunc(defaultPublicBodyTimeout, func() {
					_ = tail.CloseWithError(fmt.Errorf("server did not read the JSON value while the session turn was held"))
				})
				defer readTimeout.Stop()
				go func() {
					_, _ = io.WriteString(tail, tc.body)
					// Observe the server consuming the value before releasing the
					// session turn or sending the final request chunk.
					if _, err := io.CopyN(io.Discard, observed, int64(len(tc.body))); err != nil {
						return
					}
					readTimeout.Stop()
					if http2 {
						unblock()
					} else {
						_ = tail.Close()
					}
				}()
				resp, err := server.Client().Do(req)
				if err != nil {
					t.Fatal(err)
				}
				defer resp.Body.Close()
				data, err := io.ReadAll(resp.Body)
				if err != nil || (resp.ProtoMajor == 2) != http2 || resp.StatusCode != http.StatusOK || !strings.Contains(string(data), tc.want) {
					t.Fatalf("%s %d: %s (%v)", resp.Proto, resp.StatusCode, data, err)
				}
			})
		}
	}
}

func TestPublicRunnerAdmissionChecksSessionBeforeSharedCapacity(t *testing.T) {
	now := time.Now()
	busy := &publicSession{lastUsed: now, actions: 4, refreshes: 2, active: 6}
	idle := &publicSession{lastUsed: now, server: &Server{}, turn: make(chan struct{}, 1)}
	s := &Server{
		public:   true,
		sessions: &publicSessions{pending: make(chan struct{}, 1), items: map[string]*publicSession{"busy": busy, "idle": idle}},
		requests: make(chan struct{}, 1),
	}
	s.requests <- struct{}{}

	request := func(id, method, path string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, nil)
		req.AddCookie(&http.Cookie{Name: publicSessionCookie, Value: id})
		rec := httptest.NewRecorder()
		s.ServeHTTP(case339ResponseWriter{rec}, req)
		return rec
	}
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/playground/api/run"},
		{http.MethodPost, "/playground/api/reset"},
		{http.MethodPost, "/playground/api/examples/load"},
		{http.MethodGet, "/playground/api/database"},
		{http.MethodPut, "/playground/api/files"},
		{http.MethodDelete, "/playground/api/files"},
	} {
		if rec := request("busy", route.method, route.path); rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "session already has an operation in progress") {
			t.Fatalf("busy session %s %s response = %d %s", route.method, route.path, rec.Code, rec.Body)
		}
	}
	if rec := request("idle", http.MethodPost, "/playground/api/run"); rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "public playground is busy") {
		t.Fatalf("full capacity response = %d %s", rec.Code, rec.Body)
	}
	<-s.requests
	if rec := request("idle", http.MethodPost, "/playground/api/run"); rec.Code != http.StatusBadRequest {
		t.Fatalf("admitted empty request response = %d %s", rec.Code, rec.Body)
	}
	if len(s.requests) != 0 || idle.actions != 0 || idle.refreshes != 0 || idle.active != 0 {
		t.Fatal("completed request still occupies a session or shared slot")
	}
}
