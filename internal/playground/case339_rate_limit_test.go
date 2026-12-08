package playground

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestPublicFileEditsAfterRunAndRefreshes(t *testing.T) {
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(ws, ServerOptions{Public: true, RatePerMinute: 5})
	t.Cleanup(s.Close)
	var cookie *http.Cookie
	request := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		s.ServeHTTP(case339ResponseWriter{rec}, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s %s: status %d, want 200: %s", method, path, rec.Code, rec.Body)
		}
		return rec
	}
	page := request(http.MethodGet, "/playground/", "")
	if cookies := page.Result().Cookies(); len(cookies) == 1 {
		cookie = cookies[0]
	} else {
		t.Fatal("initial page did not establish a public session")
	}
	workspace := request(http.MethodGet, "/playground/api/workspace", "")
	var meta WorkspaceMetadata
	if err := json.Unmarshal(workspace.Body.Bytes(), &meta); err != nil {
		t.Fatal(err)
	}
	request(http.MethodGet, "/playground/api/database", "")
	run := request(http.MethodPost, "/playground/api/run", `{"anonymousBody":"Integer value = 1;"}`)
	var result RunResult
	if err := json.Unmarshal(run.Body.Bytes(), &result); err != nil || result.Status != RunStatusPass {
		t.Fatalf("run did not pass: %s (%v)", run.Body, err)
	}
	request(http.MethodGet, "/playground/api/database", "")
	for i := 0; i < 2; i++ {
		request(http.MethodGet, "/playground/", "")
		request(http.MethodGet, "/playground/api/workspace", "")
		request(http.MethodGet, "/playground/api/database", "")
	}

	session := s.sessions.items[cookie.Value]
	if session.active != 0 || session.actions != 0 || session.refreshes != 0 || len(session.turn) != 0 ||
		len(s.sessions.pending) != 0 || len(s.sessions.queued) != 0 || len(s.requests) != 0 {
		t.Fatal("completed run and refreshes still occupy a public playground slot")
	}

	version := 0
	for _, file := range meta.Files {
		if file.Path == "anonymous.apex" {
			version = file.Version
			break
		}
	}
	request(http.MethodPut, "/playground/api/files", fmt.Sprintf(`{"path":"anonymous.apex","version":%d,"content":"Integer value = 2;"}`, version))
	request(http.MethodPut, "/playground/api/files", `{"path":"force-app/main/default/classes/Scratch.cls","content":"public class Scratch {}"}`)
	request(http.MethodDelete, "/playground/api/files?path=force-app/main/default/classes/Scratch.cls", "")
}

// A direct peer controls forwarding headers; they must not select its quota.
func TestCase339ClientIPIgnoresUntrustedForwarding(t *testing.T) {
	for _, forwarded := range []string{"192.0.2.1", "198.51.100.7, 203.0.113.4", "not-an-ip"} {
		req := httptest.NewRequest("POST", "/playground/api/run", nil)
		req.RemoteAddr = "203.0.113.10:1234"
		req.Header.Set("X-Forwarded-For", forwarded)
		if got := clientIP(req); got != "203.0.113.10" {
			t.Errorf("forwarded %q: clientIP = %q, want peer", forwarded, got)
		}
	}
}

func TestCase339RotatingForwardedHeadersDoesNotEvadeRateLimit(t *testing.T) {
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(ws, ServerOptions{Public: true, RatePerMinute: 1})
	t.Cleanup(s.Close)
	for i, forwarded := range []string{"192.0.2.1", "198.51.100.2"} {
		req := httptest.NewRequest("POST", "/playground/api/reset", nil)
		req.RemoteAddr = "203.0.113.10:1234"
		req.Header.Set("X-Forwarded-For", forwarded)
		rec := httptest.NewRecorder()
		s.ServeHTTP(case339ResponseWriter{rec}, req)
		want := 200
		if i == 1 {
			want = 429
		}
		if rec.Code != want {
			t.Errorf("request %d: status %d, want %d", i, rec.Code, want)
		}
	}
}

func TestCase339PublicSessionCreationIsRateLimited(t *testing.T) {
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(ws, ServerOptions{Public: true, RatePerMinute: 1})
	defer s.Close()
	for i, want := range []int{200, 429} {
		req := httptest.NewRequest("GET", "/playground/api/workspace", nil)
		req.RemoteAddr = "203.0.113.10:1234"
		rec := httptest.NewRecorder()
		s.ServeHTTP(case339ResponseWriter{rec}, req)
		if rec.Code != want {
			t.Errorf("new session %d: status %d, want %d", i, rec.Code, want)
		}
	}
}

func TestCase339ReviewTrustedProxySessionIsolation(t *testing.T) {
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	opts := ServerOptions{Public: true, RatePerMinute: 1000}
	field := reflect.ValueOf(&opts).Elem().FieldByName("TrustedProxy")
	if field.IsValid() && field.Kind() == reflect.String {
		field.SetString("203.0.113.10")
	}
	s := NewServer(ws, opts)
	defer s.Close()
	create := func(peer, forwarded string) int {
		req := httptest.NewRequest("GET", "/playground/api/workspace", nil)
		req.RemoteAddr = peer + ":1"
		req.Header.Set("X-Forwarded-For", forwarded)
		rec := httptest.NewRecorder()
		s.ServeHTTP(case339ResponseWriter{rec}, req)
		return rec.Code
	}
	for i := 0; i < 8; i++ {
		if code := create("203.0.113.10", "192.0.2.1"); code != 200 {
			t.Fatalf("visitor A %d: %d", i, code)
		}
	}
	if code := create("203.0.113.10", "192.0.2.1"); code != 429 {
		t.Fatalf("visitor A exceeded quota: %d", code)
	}
	if code := create("203.0.113.10", "192.0.2.2"); code != 200 {
		t.Fatalf("visitor B behind proxy rejected: %d", code)
	}
	for i := 0; i < 8; i++ {
		if code := create("203.0.113.11", fmt.Sprintf("192.0.2.%d", i+10)); code != 200 {
			t.Fatalf("untrusted peer %d: %d", i, code)
		}
	}
	if code := create("203.0.113.11", "198.51.100.20"); code != 429 {
		t.Fatalf("untrusted forwarding bypassed quota: %d", code)
	}
}

func TestCase339ReviewProxyRejectsAmbiguousForwarding(t *testing.T) {
	for _, values := range [][]string{{"192.0.2.1, 198.51.100.1"}, {"192.0.2.1", "198.51.100.1"}, {"malformed"}, {}} {
		req := httptest.NewRequest("GET", "/playground/", nil)
		req.RemoteAddr = "203.0.113.10:1"
		for _, value := range values {
			req.Header.Add("X-Forwarded-For", value)
		}
		if got := publicClientIP(req, "203.0.113.10"); got != "203.0.113.10" {
			t.Errorf("values %q selected %q", values, got)
		}
	}
}
