package playground

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type case339BlockingBody struct {
	started chan<- struct{}
	release <-chan struct{}
	once    sync.Once
}

func (body *case339BlockingBody) Read([]byte) (int, error) {
	body.once.Do(func() { body.started <- struct{}{} })
	<-body.release
	return 0, io.EOF
}
func (body *case339BlockingBody) Close() error { return nil }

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
			req := httptest.NewRequest(http.MethodPut, "/playground/api/files", nil)
			req.Body = &case339BlockingBody{started: started, release: release}
			req.AddCookie(cookie)
			rec := httptest.NewRecorder()
			s.ServeHTTP(case339ResponseWriter{rec}, req)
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
			t.Fatal("requests did not reach body reads")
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

func TestPublicRunnerAdmissionChecksSessionBeforeSharedCapacity(t *testing.T) {
	now := time.Now()
	busy := &publicSession{lastUsed: now, runnerBusy: true, active: 1}
	idle := &publicSession{lastUsed: now, server: &Server{}}
	s := &Server{
		public:   true,
		sessions: &publicSessions{items: map[string]*publicSession{"busy": busy, "idle": idle}},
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
	if len(s.requests) != 0 || idle.runnerBusy || idle.active != 0 {
		t.Fatal("completed request still occupies a session or shared slot")
	}
}
