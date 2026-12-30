package server

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

type blockedConnection struct {
	*httptest.ResponseRecorder
	conn     net.Conn
	started  chan struct{}
	deadline time.Time
	window   time.Duration
}

func (w *blockedConnection) SetWriteDeadline(d time.Time) error {
	w.deadline = d
	// Exercise a real blocked write without waiting for the production timeout.
	return w.conn.SetWriteDeadline(time.Now().Add(w.window))
}

func (w *blockedConnection) Write(b []byte) (int, error) {
	if w.started != nil {
		close(w.started)
		w.started = nil
	}
	return w.conn.Write(b)
}

func TestRestartExpiresUnreadResponse(t *testing.T) {
	h := newRestartTest(t)
	old := h.current
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	started := make(chan struct{})
	w := &blockedConnection{ResponseRecorder: httptest.NewRecorder(), conn: a, started: started, window: 250 * time.Millisecond}
	done := make(chan struct{})
	go func() { defer close(done); h.ServeHTTP(w, httptest.NewRequest("GET", "/services/data/", nil)) }()
	<-started
	h.addByPeer("001000000000771", "Peer")
	if rec := h.insert(strings.NewReader(`{"Name":"New"}`)); rec.Code != http.StatusCreated {
		t.Fatalf("insert HTTP %d", rec.Code)
	}
	select {
	case <-done:
		if w.deadline.IsZero() || time.Until(w.deadline) > time.Minute {
			t.Fatal("missing bounded deadline")
		}
		if _, _, err := old.Store.(*storage.SQLiteStore).ChangedSinceLoad(); err == nil {
			t.Fatal("expired download retained its server")
		}
	case <-time.After(2 * time.Second):
		_ = b.Close()
		<-done
		t.Fatal("unread download did not expire")
	}
}

// Requests that still run keep their server. Three of them in a row would
// leave more replaced servers open than the limit allows.
func TestRestartLimitsRetiredServers(t *testing.T) {
	h := newRestartTest(t)
	var running []*Server
	defer func() {
		for _, s := range running {
			h.release(s)
		}
	}()
	for i := range 3 {
		running = append(running, h.hold())
		h.addByPeer(storage.ID(fmt.Sprintf("001%012d", 790+i)), "Peer")
		rec := h.insert(strings.NewReader(`{"Name":"Later"}`))
		if i < 2 && rec.Code != http.StatusCreated {
			t.Fatalf("early refusal %d", rec.Code)
		}
		if i == 2 && rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("expected bounded backpressure, got HTTP %d", rec.Code)
		}
	}
	if h.starts != 3 {
		t.Fatalf("started %d servers while requests ran", h.starts)
	}
	for _, s := range running {
		h.release(s)
	}
	running = nil
	if rec := h.insert(strings.NewReader(`{"Name":"Resumed"}`)); rec.Code != http.StatusCreated {
		t.Fatalf("retry HTTP %d", rec.Code)
	}
	h.wantSaved("Resumed")
}

// Downloads hold only their bytes, so any number of them can be unfinished.
func TestRestartNotBlockedByUnfinishedDownloads(t *testing.T) {
	h := newRestartTest(t)
	resume := make(chan struct{})
	var done []chan struct{}
	defer func() {
		close(resume)
		for _, ch := range done {
			<-ch
		}
	}()
	for i := range 4 {
		d := &stalledDownload{httptest.NewRecorder(), make(chan struct{}), resume}
		ch := make(chan struct{})
		done = append(done, ch)
		go func() { defer close(ch); h.ServeHTTP(d, httptest.NewRequest("GET", "/services/data/", nil)) }()
		<-d.started
		h.addByPeer(storage.ID(fmt.Sprintf("001%012d", 795+i)), "Peer")
		if rec := h.insert(strings.NewReader(`{"Name":"Later"}`)); rec.Code != http.StatusCreated {
			t.Fatalf("insert beside %d downloads = HTTP %d", i+1, rec.Code)
		}
	}
}

type chunkRecorder struct {
	*httptest.ResponseRecorder
	deadline, last time.Time
	writes         int
}

func (r *chunkRecorder) SetWriteDeadline(d time.Time) error {
	r.deadline = d
	return nil
}

func (r *chunkRecorder) Write(b []byte) (int, error) {
	if len(b) > 4096 || time.Until(r.deadline) < 59*time.Second || time.Until(r.deadline) > time.Minute || r.deadline.Before(r.last) {
		return 0, io.ErrShortWrite
	}
	r.last, r.deadline = r.deadline, time.Time{}
	r.writes++
	return r.ResponseRecorder.Write(b)
}

func TestRestartRefreshesDeadlineForEachChunk(t *testing.T) {
	w := &chunkRecorder{ResponseRecorder: httptest.NewRecorder()}
	body := strings.Repeat("a", 192<<10)
	n, err := (downloadWriter{w}).Write([]byte(body))
	if err != nil || n != len(body) || w.Body.String() != body || w.writes != 48 || w.Flushed {
		t.Fatalf("%d bytes in %d writes, flushed %v, error %v", n, w.writes, w.Flushed, err)
	}
}

func TestRestartSlowDownloadFinishes(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	body := strings.Repeat("abcd", 16<<10)
	received := make(chan string, 1)
	go func() {
		var out strings.Builder
		buf := make([]byte, 128)
		for {
			n, err := b.Read(buf)
			out.Write(buf[:n])
			if err != nil {
				break
			}
			// The whole body takes longer than one 2 s deadline.
			time.Sleep(20 * time.Millisecond)
		}
		received <- out.String()
	}()
	w := &blockedConnection{ResponseRecorder: httptest.NewRecorder(), conn: a, window: 2 * time.Second}
	n, err := (downloadWriter{w}).Write([]byte(body))
	_ = a.Close()
	if got := <-received; err != nil || n != len(body) || got != body {
		t.Fatalf("sent %d, received %d of %d bytes: %v", n, len(got), len(body), err)
	}
}

// HTTP can buffer several handler writes before sending them to the socket.
type bufferedDownload struct {
	*httptest.ResponseRecorder
	pending  int
	deadline time.Time
}

func (w *bufferedDownload) SetWriteDeadline(d time.Time) error {
	w.deadline = d
	return nil
}

func (w *bufferedDownload) Write(p []byte) (int, error) {
	w.pending += len(p)
	// A full HTTP buffer drains at 128 bytes per second.
	if time.Until(w.deadline) < time.Duration(w.pending)*time.Second/128 {
		return 0, io.ErrShortWrite
	}
	w.pending %= 4096
	return w.ResponseRecorder.Write(p)
}

func (w *bufferedDownload) Flush() {
	w.pending = 0
	w.ResponseRecorder.Flush()
}

func TestRestartBufferedDownload(t *testing.T) {
	s, _ := importedServer(t, storage.FixtureObject{Name: "Account", Records: []storage.FixtureRecord{{
		ID: "001100000000001", Fields: map[string]storage.Value{"Name": storage.StringValue(strings.Repeat("a", 8192))},
	}}})
	h, err := NewRestartingServer(func() (*Server, error) { return s, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	request := func(w http.ResponseWriter, handler http.Handler) {
		handler.ServeHTTP(w, httptest.NewRequest("GET", serverTestDataPath+"/glade/fixture", nil))
	}
	want := httptest.NewRecorder()
	request(want, s)
	got := &bufferedDownload{ResponseRecorder: httptest.NewRecorder()}
	request(got, h)
	if got.Code != http.StatusOK || want.Body.Len() < 8192 || got.Body.String() != want.Body.String() {
		t.Fatalf("download HTTP %d, got %d of %d bytes", got.Code, got.Body.Len(), want.Body.Len())
	}
}
