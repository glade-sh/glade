package server

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// RestartingServer owns the current server. A request keeps a reference until
// its response is built: a download holds only the bytes. Only writers hold up
// replacement.
type RestartingServer struct {
	start func() (*Server, error)

	// Never hold mu over startup, SQLite, a server lock or client I/O.
	mu             sync.Mutex
	current        *Server
	building       chan struct{}
	writers        int
	retired        int
	idle           chan struct{}
	timedOut       bool
	refused        storage.SQLiteRevision
	failure        string
	projectVersion uint64
}

const (
	restartWriteWait  = 350 * time.Millisecond
	maxRetiredServers = 2
	downloadChunk     = 4 << 10
	downloadWriteWait = time.Minute
)

// NewRestartingServer starts the first server. Each start reads the project
// and opens a fresh database connection. Server.OnClose releases it.
func NewRestartingServer(start func() (*Server, error)) (*RestartingServer, error) {
	first, err := start()
	if err != nil {
		return nil, err
	}
	h := &RestartingServer{start: start}
	h.install(first)
	return h, nil
}

func (h *RestartingServer) install(s *Server) {
	s.owner = h
	s.generation = newGeneration()
	h.current = s
	h.refused = storage.SQLiteRevision{}
	h.failure = ""
}

// A GET can run Apex, including a page action that writes into the live org.
// Queries can allocate cursors but cannot change the database.
func requestCanWrite(r *http.Request) bool {
	parts := splitPath(r.URL.EscapedPath())
	if canServeWithReadLock(r, parts) {
		return false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return true
	}
	if len(parts) >= 2 && parts[0] == "services" && parts[1] == "data" {
		return len(parts) >= 5 && parts[3] == "tooling" && parts[4] == "executeAnonymous"
	}
	return len(parts) > 0 && (parts[0] == "apex" || parts[0] == "lightning" || parts[0] == "slack" || parts[0] == "services")
}

func (h *RestartingServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w = downloadWriter{w}
	write := requestCanWrite(r)
	s, busy := h.acquire(write)
	if s == nil && busy {
		http.Error(w, "waiting for earlier requests to finish. Try again shortly", http.StatusServiceUnavailable)
		return
	}
	if s == nil {
		http.Error(w, "server closed", http.StatusServiceUnavailable)
		return
	}
	reply := &pendingResponse{ResponseWriter: w}
	func() {
		// A slow client must not keep a replaced server open.
		defer h.release(s)
		if busy && write {
			writeSalesforceError(reply, errStoreFailure, foreignCommitMessage)
			return
		}
		if write {
			defer h.endWrite()
		}
		s.serveHTTP(reply, r, busy)
	}()
	reply.send()
}

// Bound each write, including headers and deferred PDF responses.
type downloadWriter struct{ http.ResponseWriter }

func (w downloadWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w downloadWriter) deadline() {
	_ = http.NewResponseController(w.ResponseWriter).SetWriteDeadline(time.Now().Add(downloadWriteWait))
}
func (w downloadWriter) WriteHeader(status int) {
	w.deadline()
	w.ResponseWriter.WriteHeader(status)
}
func (w downloadWriter) Write(data []byte) (int, error) {
	written := 0
	for len(data) > 0 {
		w.deadline()
		size := min(len(data), downloadChunk)
		n, err := w.ResponseWriter.Write(data[:size])
		written += n
		if err != nil {
			return written, err
		}
		if n != size {
			return written, io.ErrShortWrite
		}
		data = data[size:]
	}
	return written, nil
}

// Do not hold the org lock while a client downloads a response or a PDF
// renderer converts the finished page. Keep transport controls available.
type pendingResponse struct {
	http.ResponseWriter
	body   bytes.Buffer
	status int
	render func(http.ResponseWriter)
}

func (p *pendingResponse) Unwrap() http.ResponseWriter { return p.ResponseWriter }

func (p *pendingResponse) WriteHeader(status int) {
	if p.status == 0 {
		p.status = status
	}
}

func (p *pendingResponse) Write(b []byte) (int, error) {
	p.WriteHeader(http.StatusOK)
	return p.body.Write(b)
}

func (p *pendingResponse) send() {
	if p.render != nil {
		p.render(p.ResponseWriter)
		return
	}
	if p.status != 0 {
		p.ResponseWriter.WriteHeader(p.status)
	}
	if p.body.Len() != 0 {
		_, _ = p.ResponseWriter.Write(p.body.Bytes())
	}
}

func (h *RestartingServer) hold() *Server {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.current != nil {
		h.current.users++
	}
	return h.current
}

func (h *RestartingServer) release(s *Server) {
	h.mu.Lock()
	s.users--
	closeNow := s != h.current && s.users == 0
	h.mu.Unlock()
	if closeNow {
		revokeServerTokens(s)
		closeRetired(s)
		h.mu.Lock()
		h.retired--
		h.mu.Unlock()
	}
}

func closeRetired(s *Server) {
	if err := s.Close(); err != nil {
		log.Printf("close retired server: %v", err)
	}
}

func (h *RestartingServer) beginWrite() {
	if h.writers == 0 {
		h.idle = make(chan struct{})
	}
	h.writers++
}

func (h *RestartingServer) endWrite() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.writers--
	if h.writers == 0 {
		close(h.idle)
		h.timedOut = false
	}
}

// Check the revision without blocking admission. A request that examined an
// old generation retries before reserving a write on the current one.
func (h *RestartingServer) acquire(write bool) (*Server, bool) {
	for attempt := 0; ; attempt++ {
		s := h.hold()
		if s == nil {
			return nil, false
		}
		var changed bool
		var revision storage.SQLiteRevision
		if store, ok := s.Store.(*storage.SQLiteStore); ok {
			changed, revision, _ = store.ChangedSinceLoad()
		}
		h.mu.Lock()
		if s != h.current {
			h.mu.Unlock()
			h.release(s)
			continue
		}
		if h.timedOut {
			h.mu.Unlock()
			return s, true
		}
		if !changed || revision == h.refused || attempt >= 3 || h.writers == 0 && s.unsavedReason() != "" {
			if write {
				h.beginWrite()
			}
			h.mu.Unlock()
			return s, false
		}
		if h.retired >= maxRetiredServers {
			h.mu.Unlock()
			h.release(s)
			return nil, true
		}
		if ready := h.building; ready != nil {
			h.mu.Unlock()
			select {
			case <-ready:
			case <-time.After(restartWriteWait):
				return s, true
			}
		} else {
			h.building = make(chan struct{})
			project := h.projectVersion
			h.mu.Unlock()
			h.restart(s, revision, project)
		}
		h.release(s)
	}
}

// Read under s.mu or under the handle lock while there are no writers.
func (s *Server) unsavedReason() string {
	if len(s.repairedSequences) != 0 {
		return "a repaired record counter has not been saved"
	}
	if s.unsavedWrites {
		return "a page or a Lightning component may have written records that are not saved"
	}
	return ""
}

func (h *RestartingServer) restart(old *Server, revision storage.SQLiteRevision, project uint64) {
	next, err := h.start()
	h.mu.Lock()
	if err == nil && h.writers != 0 {
		idle := h.idle
		h.mu.Unlock()
		select {
		case <-idle:
		case <-time.After(restartWriteWait):
		}
		h.mu.Lock()
	}
	// A server lock comes before h.mu. If the old one is not free in time,
	// the new server starts without what clients still hold.
	writing := h.writers != 0
	h.mu.Unlock()
	locked := !writing && lockWithin(&old.mu, restartWriteWait/4)
	if locked {
		defer old.mu.Unlock()
	}
	h.mu.Lock()
	switch {
	case old != h.current || project != h.projectVersion:
		// A dev reload published newer source while we were reading.
	case h.writers != 0:
		h.timedOut = true
	case old.unsavedReason() != "":
	case err != nil:
		h.refused = revision
		h.failure = fmt.Sprintf("the server could not start again: %v", err)
	default:
		revokeServerTokens(old)
		// Watcher publications hold h.mu. Event publishers are admitted writers.
		next.nextDevRunSeq = old.nextDevRunSeq
		next.localPlatformEvents.latest = old.localPlatformEvents.latest
		h.retired++
		// No request has next yet, so its lock is free.
		next.mu.Lock()
		h.install(next)
		if locked {
			carryState(old, next)
		}
		next.mu.Unlock()
		next = nil
	}
	close(h.building)
	h.building = nil
	h.mu.Unlock()
	if next != nil {
		closeRetired(next)
	}
}

func lockWithin(mu *sync.RWMutex, wait time.Duration) bool {
	for deadline := time.Now().Add(wait); !mu.TryLock(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			return false
		}
	}
	return true
}

func (h *RestartingServer) Close() error {
	h.mu.Lock()
	old := h.current
	h.current = nil
	idle := h.idle
	closeNow := old != nil && old.users == 0
	if old != nil && !closeNow {
		h.retired++
	}
	h.mu.Unlock()
	if old != nil {
		revokeServerTokens(old)
	}
	if closeNow {
		return old.Close()
	}
	if idle != nil {
		<-idle
	}
	return nil
}

// A timer or event must still belong to the current generation when it
// changes state. Call with s.mu held. The callback cannot do I/O.
func (s *Server) ifCurrent(apply func()) {
	if h := s.owner; h != nil {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.current != s {
			return
		}
	}
	apply()
}

func (h *RestartingServer) RecordDevRun(event DevRunEvent) DevRunEvent {
	for {
		s := h.hold()
		if s == nil {
			return event
		}
		s.mu.Lock()
		published := false
		s.ifCurrent(func() { event = s.recordDevRunLocked(event); published = true })
		s.mu.Unlock()
		h.release(s)
		if published {
			return event
		}
	}
}

// ProjectGeneration identifies the server on which a watcher began its read.
func (s *Server) ProjectGeneration() uint64 { return s.generation }

func (h *RestartingServer) ProjectGeneration() uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.current == nil {
		return 0
	}
	return h.current.generation
}

// ReloadProjectGeneration reports whether the source still belongs to this
// server. A nil refresh leaves objects, fields and labels as they are.
func (s *Server) ReloadProjectGeneration(generation uint64, source SourceMetadata, index typesys.Index, runtime *vm.VM, runtimeErr error, refresh ProjectOrgRefresh) (bool, error) {
	if generation != s.generation {
		return false, nil
	}
	return true, s.reloadProjectState(source, index, runtime, runtimeErr, refresh)
}

// Pin the generation across publication. A concurrent replacement also
// discards its candidate if it began reading before this installation.
func (h *RestartingServer) ReloadProjectGeneration(generation uint64, source SourceMetadata, index typesys.Index, runtime *vm.VM, runtimeErr error, refresh ProjectOrgRefresh) (bool, error) {
	h.mu.Lock()
	s := h.current
	if s == nil {
		h.mu.Unlock()
		return false, http.ErrServerClosed
	}
	if s.generation != generation {
		h.mu.Unlock()
		return false, nil
	}
	s.users++
	h.beginWrite()
	h.mu.Unlock()
	defer h.release(s)
	defer h.endWrite()
	err := s.reloadProjectState(source, index, runtime, runtimeErr, refresh)
	h.mu.Lock()
	h.projectVersion++
	h.refused = storage.SQLiteRevision{}
	h.failure = ""
	h.mu.Unlock()
	return true, err
}

// trackLiveWrites marks the server while a request works on the live org
// without saving it. The mark stays unless the org proves to be unchanged.
func (s *Server) trackLiveWrites() (done func()) {
	if s.Store == nil || s.Org == nil {
		return func() {}
	}
	mark := s.Org.WriteMark()
	before := storage.SnapshotRuntimeOrg(s.Org)
	dirty := s.unsavedWrites
	s.unsavedWrites = true
	return func() {
		changed := !mark.Unchanged(*s.Org)
		s.unsavedWrites = dirty || changed
		if changed {
			s.unsavedRecords.NoteChanges(before, *s.Org)
		}
	}
}

const foreignCommitMessage = "another process changed the database; this request was not completed; check what was saved before you send it again"

// foreignCommitError replaces the error of a save that another process got
// ahead of. Parts of the request can have been saved before.
func (s *Server) foreignCommitError(err error) error {
	if !errors.Is(err, storage.ErrSQLiteSnapshotStale) {
		return err
	}
	message := foreignCommitMessage
	if h := s.owner; h != nil {
		h.mu.Lock()
		reason := s.unsavedReason()
		if reason == "" {
			reason = h.failure
		}
		h.mu.Unlock()
		if reason != "" {
			message += ". Restart the server to go on: " + reason
		}
	}
	return &foreignCommitError{message, err}
}

type foreignCommitError struct {
	message string
	cause   error
}

func (e *foreignCommitError) Error() string { return e.message }
func (e *foreignCommitError) Unwrap() error { return e.cause }
