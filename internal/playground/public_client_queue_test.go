package playground

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// One client keeps a long operation running in several sessions and queues
// every operation each session admits behind it. Its queued requests must not
// take the shared wait pool from other visitors.
func TestPublicClientQueuedOperationsLeaveWaitPoolForOthers(t *testing.T) {
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(ws, ServerOptions{Public: true})
	defer s.Close()

	const sessions = 4
	var cookies []*http.Cookie
	for range sessions {
		cookie, unblock := holdPublicSession(t, s)
		defer unblock()
		cookies = append(cookies, cookie)
	}

	ctx, cancel := context.WithCancel(t.Context())
	var group sync.WaitGroup
	defer func() { cancel(); group.Wait() }()
	var finished, rejected atomic.Int32
	queued := 0
	// Launch one request at a time and wait until it waits for its turn or
	// returns, so each one meets the steady state its predecessors left.
	settle := func() {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for len(s.sessions.pending)+int(finished.Load()) != queued {
			if time.Now().After(deadline) {
				t.Fatalf("queued requests did not settle: %d waiting, %d finished of %d", len(s.sessions.pending), finished.Load(), queued)
			}
			time.Sleep(time.Millisecond)
		}
	}
	for _, cookie := range cookies {
		// The running Reset is one of four actions; two refreshes may queue too.
		for _, route := range []struct{ method, path string }{
			{http.MethodPost, "/playground/api/reset"},
			{http.MethodPost, "/playground/api/reset"},
			{http.MethodPost, "/playground/api/reset"},
			{http.MethodGet, "/playground/api/database"},
			{http.MethodGet, "/playground/api/database"},
		} {
			req := httptest.NewRequestWithContext(ctx, route.method, route.path, nil)
			req.AddCookie(cookie)
			queued++
			group.Go(func() {
				rec := httptest.NewRecorder()
				s.ServeHTTP(case339ResponseWriter{rec}, req)
				if rec.Code == http.StatusTooManyRequests {
					rejected.Add(1)
				}
				finished.Add(1)
			})
			settle()
		}
	}
	if waiting := len(s.sessions.pending); waiting > publicQueuedPerClient {
		t.Fatalf("one client holds %d of %d wait slots, want at most %d", waiting, cap(s.sessions.pending), publicQueuedPerClient)
	}
	if got, want := int(rejected.Load()), queued-publicQueuedPerClient; got != want {
		t.Fatalf("rejected %d queued operations with 429, want %d", got, want)
	}

	other := httptest.NewRequest(http.MethodGet, "/playground/api/workspace", nil)
	other.RemoteAddr = "198.51.100.7:4321"
	rec := httptest.NewRecorder()
	s.ServeHTTP(case339ResponseWriter{rec}, other)
	if rec.Code != http.StatusOK {
		t.Fatalf("another visitor's new session: %d %s", rec.Code, rec.Body)
	}
}
