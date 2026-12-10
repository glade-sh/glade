package lsp

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// Serve reads LSP messages from r and writes responses and notifications to w
// until EOF or an exit notification.
//
// The read loop never runs index-dependent work. initialize and document sync
// are handled in order as they arrive. Other requests run in their own
// goroutines, wait for the project index if it is still loading, and end early
// with a RequestCancelled error when the client sends $/cancelRequest.
// Diagnostics are published off the read loop; didChange diagnostics are
// debounced and always reflect the latest document text.
// After exit without shutdown or a shutdown write timeout, the caller can
// close w to release a blocked write.
func Serve(r io.Reader, w io.Writer, handler *Handler) error {
	return ServeContext(context.Background(), r, w, handler)
}

// ServeContext also stops on cancellation. A transport that can block should
// support read and write deadlines so cancellation can wake its I/O.
func ServeContext(ctx context.Context, r io.Reader, w io.Writer, handler *Handler) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	outputCtx, stopOutput := context.WithCancel(context.Background())
	defer stopOutput()
	s := &server{
		h:        handler,
		output:   startMessageWriter(outputCtx, w),
		inflight: make(map[string]*activeRequest),
		pending:  make(map[DocumentURI]*diagJob),
	}
	s.ctx, s.cancel = context.WithCancel(ctx)
	defer s.cancel()
	defer handler.closeParser()
	if ctx.Done() != nil {
		setDeadlines := func(deadline time.Time) {
			if r, ok := r.(interface{ SetReadDeadline(time.Time) error }); ok {
				_ = r.SetReadDeadline(deadline)
			}
			if w, ok := w.(interface{ SetWriteDeadline(time.Time) error }); ok {
				_ = w.SetWriteDeadline(deadline)
			}
		}
		done := make(chan struct{})
		stop := context.AfterFunc(ctx, func() {
			defer close(done)
			setDeadlines(time.Now())
		})
		defer func() {
			if !stop() {
				<-done
				setDeadlines(time.Time{})
			}
		}()
	}
	// Cancellation can interrupt a final reply by expiring its write deadline.
	finish := func() error {
		err := s.output.finish()
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
		return err
	}
	reader := NewProtocolReader(r)
	for {
		data, err := reader.Read()
		if ctx.Err() != nil {
			stopOutput()
			s.shutdownNow()
			return ctx.Err()
		}
		if err != nil {
			if err == io.EOF {
				if !handler.Shutdown() {
					s.drain()
				}
				return finish()
			}
			stopOutput()
			s.shutdownNow()
			return err
		}
		if s.dispatch(data) {
			if !handler.Shutdown() {
				stopOutput()
				s.shutdownNow()
				return errors.New("LSP exit received before shutdown")
			}
			return finish()
		}
		// A client with a failed shutdown reply may never send exit.
		if s.controlWriteErr != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
			return s.controlWriteErr
		}
	}
}

type diagJob struct {
	timer *time.Timer
}

const maxActiveRequests = 64
const errorCodeServerBusy = -32000

type activeRequest struct {
	cancel context.CancelFunc
}

type server struct {
	h               *Handler
	output          *messageWriter
	ctx             context.Context
	cancel          context.CancelFunc
	controlWriteErr error // set by the read loop

	reqWG sync.WaitGroup
	mu    sync.Mutex // guards inflight and pending
	// inflight maps a request ID's JSON text to the request it can cancel.
	inflight       map[string]*activeRequest
	activeRequests int

	// Diagnostics and refreshes can enqueue each other while draining.
	backgroundWG sync.WaitGroup
	pubMu        sync.Mutex // orders diagnostic publishes against pending checks
	pending      map[DocumentURI]*diagJob
	dirty        map[string]int // path to LSP FileChangeType
	refreshing   bool

	// Overlay sync state, guarded by mu. overlayCancel stops an overlay
	// sync in flight; lastChange and overlayCost drive the adaptive wait.
	overlayPending bool
	overlayCancel  context.CancelFunc
	lastChange     time.Time
	overlayCost    time.Duration

	// Watched-file events waiting to settle, guarded by mu.
	watchPending map[string]int
	watchFirst   time.Time
	watchTimer   *time.Timer
	closed       bool // no new background work after drain or shutdown
}

type queuedMessage struct {
	body    any
	written chan struct{} // set when a caller waits for this message
}

// The read loop can queue messages while a single goroutine writes them in
// order. Background workers can wait for their writes to keep backpressure.
type messageWriter struct {
	ctx     context.Context
	ready   chan struct{}
	stopped chan struct{}

	mu      sync.Mutex
	pending []queuedMessage
	closing bool

	err error // set by the writer before it closes stopped
}

func startMessageWriter(ctx context.Context, w io.Writer) *messageWriter {
	o := &messageWriter{
		ctx: ctx, ready: make(chan struct{}, 1), stopped: make(chan struct{}),
	}
	go o.run(w)
	return o
}

func (o *messageWriter) run(w io.Writer) {
	defer close(o.stopped)
	for o.ctx.Err() == nil {
		o.mu.Lock()
		if len(o.pending) == 0 {
			closing := o.closing
			o.mu.Unlock()
			if closing {
				return
			}
			select {
			case <-o.ready:
				continue
			case <-o.ctx.Done():
				return
			}
		}
		message := o.pending[0]
		o.pending[0] = queuedMessage{}
		o.pending = o.pending[1:]
		o.mu.Unlock()

		if err := WriteMessage(w, message.body); err != nil {
			o.err = err
			return
		}
		if message.written != nil {
			close(message.written)
		}
	}
}

func (o *messageWriter) wake() {
	select {
	case o.ready <- struct{}{}:
	default:
	}
}

func (o *messageWriter) enqueue(body any, written chan struct{}) {
	o.mu.Lock()
	defer o.mu.Unlock()
	select {
	case <-o.ctx.Done():
		return
	case <-o.stopped:
		return
	default:
	}
	o.pending = append(o.pending, queuedMessage{body: body, written: written})
	o.wake()
}

func (o *messageWriter) write(ctx context.Context, body any) error {
	return o.waitWritten(ctx, o.enqueueWrite(body))
}

func (o *messageWriter) enqueueWrite(body any) <-chan struct{} {
	written := make(chan struct{})
	o.enqueue(body, written)
	return written
}

func (o *messageWriter) waitWritten(ctx context.Context, written <-chan struct{}) error {
	select {
	case <-written:
		return nil
	case <-o.stopped:
		return o.err
	case <-o.ctx.Done():
		return o.ctx.Err()
	case <-ctx.Done():
		return ctx.Err()
	}
}

// finish waits for queued messages after the server stops producing them.
func (o *messageWriter) finish() error {
	o.mu.Lock()
	o.closing = true
	o.mu.Unlock()
	o.wake()
	<-o.stopped
	return o.err
}

func (s *server) writeControl(response Response) {
	if s.h.Shutdown() {
		// Give a reading client time to receive its reply before waiting for exit.
		ctx, cancel := context.WithTimeout(s.output.ctx, 500*time.Millisecond)
		defer cancel()
		s.controlWriteErr = s.output.write(ctx, response)
		return
	}
	s.output.enqueue(response, nil)
}

// dispatch reports whether the client sent the exit notification.
func (s *server) dispatch(data []byte) bool {
	req, clientReply, invalid := decodeRequest(data)
	if clientReply {
		return false
	}
	if invalid != nil {
		s.writeControl(*invalid)
		return false
	}
	if invalid := validateRequestVersion(req); invalid != nil {
		s.writeControl(*invalid)
		return false
	}
	if len(req.ID) == 0 {
		if req.Method == "exit" {
			return true
		}
		if !s.h.Shutdown() && req.Method != "shutdown" {
			s.notification(req)
		}
		return false
	}
	if s.h.Shutdown() {
		s.writeControl(Response{ID: req.ID, Error: &ResponseError{Code: errorCodeInvalidRequest, Message: "server has shut down"}})
		return false
	}
	switch req.Method {
	case "initialize":
		s.writeControl(s.h.HandleRequest(req))
		return false
	case "shutdown":
		// Stop in-flight diagnostics and requests before the handler closes
		// the native parser.
		s.shutdownNow()
		s.writeControl(s.h.HandleRequest(req))
		return false
	}
	key := string(req.ID)
	s.mu.Lock()
	if s.activeRequests == maxActiveRequests {
		s.mu.Unlock()
		s.writeControl(Response{ID: req.ID, Error: &ResponseError{Code: errorCodeServerBusy, Message: "server busy"}})
		return false
	}
	s.activeRequests++
	ctx, cancel := context.WithCancel(s.ctx)
	request := &activeRequest{cancel: cancel}
	s.inflight[key] = request
	s.mu.Unlock()
	s.reqWG.Add(1)
	go func() {
		var indexedWork sync.WaitGroup
		result, rpcErr := s.h.handleContext(ctx, req.Method, req.Params, &indexedWork)
		if rpcErr == nil && ctx.Err() != nil {
			rpcErr = indexError(ctx.Err())
			result = nil
		}
		s.output.write(s.ctx, Response{JSONRPC: jsonRPCVersion, ID: req.ID, Result: result, Error: rpcErr})
		cancel()
		s.mu.Lock()
		if s.inflight[key] == request {
			delete(s.inflight, key)
		}
		s.mu.Unlock()
		// Shutdown waits for replies. Admission also accounts for indexed
		// work that is still running after a cancellation reply.
		s.reqWG.Done()
		indexedWork.Wait()
		s.mu.Lock()
		s.activeRequests--
		s.mu.Unlock()
	}()
	return false
}

func (s *server) notification(req Request) {
	switch req.Method {
	case "$/cancelRequest":
		var p struct {
			ID json.RawMessage `json:"id"`
		}
		if decodeParams(req.Params, &p) != nil {
			return
		}
		s.mu.Lock()
		request := s.inflight[string(p.ID)]
		s.mu.Unlock()
		if request != nil {
			request.cancel()
		}
	case "textDocument/didOpen":
		var p DidOpenTextDocumentParams
		if decodeParams(req.Params, &p) != nil {
			return
		}
		if doc := s.h.applyOpen(p); doc.URI == "" {
			return
		}
		s.schedule(p.TextDocument.URI, 0)
		s.enqueueOverlay()
	case "textDocument/didChange":
		var p DidChangeTextDocumentParams
		if decodeParams(req.Params, &p) != nil {
			return
		}
		if _, err := s.h.applyChange(p); err != nil {
			return
		}
		s.noteChange()
		s.schedule(p.TextDocument.URI, s.h.debounce)
	case "textDocument/didSave":
		var p DidSaveTextDocumentParams
		if decodeParams(req.Params, &p) != nil {
			return
		}
		s.enqueueRefresh(pathFromURI(p.TextDocument.URI))
	case "initialized":
		if s.h.watchFiles.Load() {
			s.output.enqueue(registerWatchersRequest(), nil)
		}
	case "workspace/didChangeWatchedFiles":
		var p DidChangeWatchedFilesParams
		if decodeParams(req.Params, &p) != nil {
			return
		}
		s.enqueueWatched(s.h.watchedFileEvents(p))
	case "textDocument/didClose":
		var p DidCloseTextDocumentParams
		if decodeParams(req.Params, &p) != nil {
			return
		}
		s.h.applyClose(p.TextDocument.URI)
		s.schedule(p.TextDocument.URI, 0)
		s.enqueueOverlay()
	default:
		_, _ = s.h.handleContext(s.ctx, req.Method, req.Params, nil)
	}
}

// schedule queues a diagnostics publish for uri after delay. A later call for
// the same uri replaces an earlier pending one, so a burst of edits publishes
// once, from the document text as it stands when the timer fires.
func (s *server) schedule(uri DocumentURI, delay time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.ctx.Err() != nil {
		return
	}
	job := s.queueDiagnosticsLocked(uri)
	job.timer = time.AfterFunc(delay, func() { s.runDiagnostics(uri, job) })
}

func (s *server) queueDiagnosticsLocked(uri DocumentURI) *diagJob {
	if old := s.pending[uri]; old != nil && old.timer != nil && old.timer.Stop() {
		s.backgroundWG.Done()
	}
	job := &diagJob{}
	s.pending[uri] = job
	s.backgroundWG.Add(1)
	return job
}

func (s *server) runDiagnostics(uri DocumentURI, job *diagJob) {
	defer s.backgroundWG.Done()
	s.mu.Lock()
	superseded := s.pending[uri] != job
	s.mu.Unlock()
	if superseded {
		return
	}
	generation := s.h.gen.Load()
	key := canonicalDocumentPath(pathFromURI(uri))
	s.h.docMu.RLock()
	failure := s.h.diskParse[key]
	doc := s.h.documents[uri]
	s.h.docMu.RUnlock()
	notifications := s.h.currentDiagnostics(s.ctx, uri)
	s.pubMu.Lock()
	defer s.pubMu.Unlock()
	s.mu.Lock()
	current := s.pending[uri] == job
	if current {
		delete(s.pending, uri)
	}
	s.mu.Unlock()
	if !current || s.ctx.Err() != nil {
		return
	}
	if generation != nil && generation != s.h.gen.Load() {
		s.schedule(uri, 0)
		return
	}
	if notifications == nil {
		// A clean buffer the current generation does not reflect: publish
		// nothing stale and let the worker build its overlay.
		s.enqueueOverlay()
		return
	}
	for _, n := range notifications {
		s.h.docMu.Lock()
		if s.h.documents[uri] != doc || !reflect.DeepEqual(failure, s.h.diskParse[key]) {
			s.h.docMu.Unlock()
			s.schedule(uri, 0)
			return
		}
		if params, ok := n.Params.(PublishDiagnosticsParams); ok {
			s.h.trackDiagnosticAliasLocked(params)
		}
		written := s.output.enqueueWrite(n)
		s.h.docMu.Unlock()
		s.output.waitWritten(s.ctx, written)
	}
}

type flushJob struct {
	uri DocumentURI
	job *diagJob
}

// drain runs at EOF. It fires pending debounce timers in lexical URI order
// to publish the final document state, then waits for requests and diagnostics.
func (s *server) drain() {
	s.mu.Lock()
	var jobs []flushJob
	for uri, job := range s.pending {
		if job.timer != nil && job.timer.Stop() {
			jobs = append(jobs, flushJob{uri, job})
		}
	}
	s.mu.Unlock()
	slices.SortFunc(jobs, func(a, b flushJob) int { return cmp.Compare(a.uri, b.uri) })
	for _, j := range jobs {
		s.runDiagnostics(j.uri, j.job)
	}
	s.mu.Lock()
	if s.watchTimer != nil {
		s.watchTimer.Stop()
	}
	s.flushWatchedLocked()
	s.mu.Unlock()
	s.reqWG.Wait()
	// Diagnostics and the worker can start each other; wait until both rest.
	for {
		s.backgroundWG.Wait()
		if s.ctx.Err() != nil {
			s.shutdownNow()
			return
		}
		s.mu.Lock()
		idle := len(s.pending) == 0 && !s.refreshing
		if idle {
			s.closed = true
		}
		s.mu.Unlock()
		if idle {
			return
		}
	}
}

// shutdownNow cancels outstanding work and waits for it to stop.
func (s *server) shutdownNow() {
	s.cancel()
	s.mu.Lock()
	s.closed = true
	if s.watchTimer != nil {
		s.watchTimer.Stop()
	}
	for _, job := range s.pending {
		if job.timer != nil && job.timer.Stop() {
			s.backgroundWG.Done()
		}
	}
	s.mu.Unlock()
	s.reqWG.Wait()
	s.backgroundWG.Wait()
}

func (s *server) enqueueRefresh(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx.Err() != nil {
		return
	}
	if s.dirty == nil {
		s.dirty = make(map[string]int)
	}
	mergeKind(s.dirty, path, fileChanged)
	s.startWorkerLocked()
}

// enqueueOverlay asks the worker to bring the overlay up to date with the
// open buffers. Disk refreshes queued at the same time run first.
func (s *server) enqueueOverlay() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx.Err() != nil || s.closed {
		return
	}
	s.overlayPending = true
	s.startWorkerLocked()
}

func (s *server) startWorkerLocked() {
	if !s.refreshing {
		s.refreshing = true
		s.backgroundWG.Add(1)
		go s.refreshWorker()
	}
}

// noteChange records an edit and cancels the overlay sync in flight, which
// stores nothing once cancelled.
func (s *server) noteChange() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastChange = time.Now()
	if s.overlayCancel != nil {
		s.overlayCancel()
	}
}

// Overlay passes wait for quiet: the last pass's analysis time, clamped to
// the debounce floor and maxOverlayQuiet.
const maxOverlayQuiet = 2 * time.Second

func overlayQuiet(cost, floor time.Duration) time.Duration {
	if floor <= 0 {
		return 0
	}
	return min(max(cost, floor), maxOverlayQuiet)
}

func (s *server) refreshWorker() {
	defer s.backgroundWG.Done()
	for {
		s.mu.Lock()
		if s.ctx.Err() != nil || (len(s.dirty) == 0 && !s.overlayPending) {
			s.refreshing = false
			s.mu.Unlock()
			return
		}
		if len(s.dirty) > 0 {
			request := refreshRequestFromKinds(s.dirty)
			s.dirty = make(map[string]int)
			s.mu.Unlock()
			if !s.refreshDisk(request) {
				return
			}
			continue
		}
		s.overlayPending = false
		ctx, cancel := context.WithCancel(s.ctx)
		s.overlayCancel = cancel
		s.mu.Unlock()
		s.overlayPass(ctx)
		cancel()
		s.mu.Lock()
		s.overlayCancel = nil
		s.mu.Unlock()
	}
}

// refreshDisk runs one disk refresh. It returns false when the server stops.
func (s *server) refreshDisk(request RefreshRequest) bool {
	if s.h.waitReady(s.ctx) != nil {
		return false
	}
	before := s.h.gen.Load()
	beforeDisk := s.h.baseGen.Load()
	old, ok := readRefreshDiagnostics(s.ctx, before, beforeDisk)
	if !ok {
		return false
	}
	for attempt := 0; attempt < 2; attempt++ {
		// The first generation a refresh publishes is the disk base; an
		// overlay may follow. Only the base is checked against disk.
		var disk *generation
		err := s.h.refreshRequestValidated(s.ctx, request, func(g *generation) {
			s.pubMu.Lock()
			if s.ctx.Err() == nil {
				s.h.gen.Store(g)
			}
			s.pubMu.Unlock()
			if disk == nil {
				disk = g
			}
		}, s.h.validateGeneration)
		after := s.h.gen.Load()
		if err != nil {
			if errors.Is(err, errStaleGeneration) {
				continue
			}
			var failure *ParseDiagnosticsError
			if errors.As(err, &failure) {
				s.publishDiskParseFailure(failure, before)
			}
			break
		}
		if after == before {
			break
		}
		if disk == nil {
			disk = after
		}
		next, ok := readRefreshDiagnostics(s.ctx, after, disk)
		if !ok {
			return false
		}
		// Disk checks can block. Snapshot the failures, then revalidate each
		// entry under the lock before clearing it.
		s.h.docMu.RLock()
		failures := maps.Clone(s.h.diskParse)
		s.h.docMu.RUnlock()
		for key, failure := range failures {
			path := failure.Path
			digest, indexed := disk.index.SourceDigest(path)
			matches := diskSourceMatches(s.ctx, path, digest, indexed)
			if s.ctx.Err() != nil {
				return false
			}
			if !matches {
				continue
			}
			s.h.docMu.Lock()
			current, found := s.h.diskParse[key]
			recovered := found && reflect.DeepEqual(current, failure) && s.h.gen.Load() == after
			if recovered {
				delete(s.h.diskParse, key)
			}
			s.h.docMu.Unlock()
			if recovered {
				old.visible = replaceFileDiagnostics(old.visible, path, failure.Diagnostics)
				old.disk = replaceFileDiagnostics(old.disk, path, failure.Diagnostics)
			}
		}
		s.publishRefresh(old, next, before, after, false)
		break
	}
	return true
}

type refreshDiagnostics struct {
	visible, disk []diagnostic.Diagnostic
}

func readRefreshDiagnostics(ctx context.Context, visible, disk *generation) (refreshDiagnostics, bool) {
	result := make(chan refreshDiagnostics, 1)
	go func() {
		result <- refreshDiagnostics{visible.analysisResult().Diagnostics, disk.analysisResult().Diagnostics}
	}()
	select {
	case diagnostics := <-result:
		return diagnostics, true
	case <-ctx.Done():
		return refreshDiagnostics{}, false
	}
}

// A closed URI follows the project analysis unless it used unsaved text for
// that file. In that case only the disk analysis describes its contents.
func (d refreshDiagnostics) forClosed(g *generation) []diagnostic.Diagnostic {
	if g.overlay == nil {
		return d.visible
	}
	var closed []diagnostic.Diagnostic
	for _, diag := range d.visible {
		if !g.overlay.Has(diag.File) {
			closed = append(closed, diag)
		}
	}
	for _, diag := range d.disk {
		if g.overlay.Has(diag.File) {
			closed = append(closed, diag)
		}
	}
	return closed
}

// copyDiagnostics keeps callers from mutating the stored diagnostic pointers.
func copyDiagnostics(input []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	out := append([]diagnostic.Diagnostic(nil), input...)
	for i := range out {
		if out[i].Range != nil {
			r := *out[i].Range
			out[i].Range = &r
		}
		if out[i].NativeLine != nil {
			line := *out[i].NativeLine
			out[i].NativeLine = &line
		}
	}
	return out
}

// replaceFileDiagnostics never writes into a generation's shared result.
func replaceFileDiagnostics(old []diagnostic.Diagnostic, path string, replacement []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	result := make([]diagnostic.Diagnostic, 0, len(old)+len(replacement))
	for _, d := range old {
		if !sameDocument(d.File, path) {
			result = append(result, d)
		}
	}
	return append(result, replacement...)
}

// publishDiskParseFailure retains the semantic generation and publishes the
// error under each closed URI that displays diagnostics for this file.
func (s *server) publishDiskParseFailure(failure *ParseDiagnosticsError, before *generation) {
	s.pubMu.Lock()
	defer s.pubMu.Unlock()
	// The file may have been repaired while an earlier publish held pubMu.
	if !diskSourceMatches(s.ctx, failure.Path, failure.Digest, true) || s.ctx.Err() != nil || s.h.gen.Load() != before {
		return
	}
	key := canonicalDocumentPath(failure.Path)
	s.h.docMu.Lock()
	if s.h.diskParse == nil {
		s.h.diskParse = make(map[string]ParseDiagnosticsError)
	}
	stored := *failure
	stored.Diagnostics = copyDiagnostics(failure.Diagnostics)
	s.h.diskParse[key] = stored
	s.h.docMu.Unlock()
	s.publishClosedDiagnostics(failure.Path, failure.Diagnostics)
}

// The caller holds pubMu. Recheck each URI because a buffer can reopen while
// a previous write is in progress.
func (s *server) publishClosedDiagnostics(file string, diagnostics []diagnostic.Diagnostic) {
	path := canonicalDocumentPath(file)
	uri := uriFromPath(file)
	s.h.docMu.RLock()
	aliases := slices.Sorted(maps.Keys(s.h.diagnosticAliases[path]))
	s.h.docMu.RUnlock()
	for _, target := range append([]DocumentURI{uri}, aliases...) {
		params := BuildPublishDiagnostics(target, diagnostics)
		s.h.docMu.Lock()
		_, open := s.h.documents[target]
		if open || (target != uri && !s.h.diagnosticAliases[path][target]) || s.ctx.Err() != nil {
			s.h.docMu.Unlock()
			continue
		}
		if target != uri {
			s.h.trackDiagnosticAliasLocked(params)
		}
		written := s.output.enqueueWrite(params.notification())
		s.h.docMu.Unlock()
		s.output.waitWritten(s.ctx, written)
	}
}

// overlayPass syncs the overlay, waits for its analysis, and republishes.
// A cancelled pass stores nothing; the next debounce enqueues another.
func (s *server) overlayPass(ctx context.Context) {
	if s.h.waitReady(ctx) != nil {
		return
	}
	for {
		s.mu.Lock()
		wait := overlayQuiet(s.overlayCost, s.h.debounce) - time.Since(s.lastChange)
		s.mu.Unlock()
		if wait <= 0 {
			break
		}
		timer := time.NewTimer(wait)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return
		}
	}
	before := s.h.gen.Load()
	beforeFallback := s.h.fallback.Load()
	err := s.h.syncOverlay(ctx, func(g *generation) {
		s.pubMu.Lock()
		s.h.gen.Store(g)
		s.pubMu.Unlock()
	})
	after := s.h.gen.Load()
	if err != nil {
		return
	}
	if after == before {
		// Documents the overlay could not represent may now publish their
		// fallback diagnostics.
		if s.h.fallback.Load() != beforeFallback {
			s.publishChanged(nil, nil, after, true)
		}
		return
	}
	started := time.Now()
	next, ok := readRefreshDiagnostics(ctx, after, s.h.baseGen.Load())
	if !ok {
		return
	}
	if after.abandoned.Load() {
		return
	}
	s.mu.Lock()
	s.overlayCost = time.Since(started)
	s.mu.Unlock()
	old := refreshDiagnostics{disk: next.disk}
	if previous, ok := before.analysisIfReady(); ok && !before.abandoned.Load() {
		old.visible = previous.Diagnostics
	}
	s.publishRefresh(old, next, before, after, true)
}

func (s *server) publishRefresh(old, next refreshDiagnostics, before, after *generation, includeUnchangedOpen bool) {
	changes := changedDiagnostics(old.visible, next.visible)
	closed := changes
	if before.overlay != nil || after.overlay != nil {
		closed = changedDiagnostics(old.forClosed(before), next.forClosed(after))
	}
	s.publishChanged(changes, closed, after, includeUnchangedOpen)
}

// publishChanged publishes changed diagnostics in lexical file path order, with
// open URIs for the same file in URI order. Overlay refreshes also publish
// open documents whose semantics stayed the same.
func (s *server) publishChanged(changes, closedChanges map[string][]diagnostic.Diagnostic, after *generation, includeUnchangedOpen bool) {
	files := make(map[string]bool)
	for file := range changes {
		files[file] = true
	}
	for file := range closedChanges {
		files[file] = true
	}
	if includeUnchangedOpen {
		for _, path := range s.h.openDocumentPaths() {
			files[path] = true
		}
	}
	publishedOpen := make(map[DocumentURI]bool)
	for _, file := range slices.Sorted(maps.Keys(files)) {
		// A buffer may open while an earlier diagnostic is being written.
		// Resolve its live aliases when this file reaches publication.
		path := canonicalDocumentPath(file)
		s.pubMu.Lock()
		s.h.docMu.RLock()
		var openURIs []DocumentURI
		if group := s.h.documentPaths[path]; group != nil {
			openURIs = slices.Sorted(maps.Keys(group.uris))
		}
		_, failedParse := s.h.diskParse[path]
		s.h.docMu.RUnlock()
		if diagnostics, changed := closedChanges[file]; changed && !failedParse && s.h.gen.Load() == after {
			s.publishClosedDiagnostics(file, diagnostics)
		}
		s.pubMu.Unlock()

		if _, changed := changes[file]; !changed && !includeUnchangedOpen {
			continue
		}
		for _, uri := range openURIs {
			if publishedOpen[uri] {
				continue
			}
			publishedOpen[uri] = true
			s.mu.Lock()
			job := s.queueDiagnosticsLocked(uri)
			s.mu.Unlock()
			s.runDiagnostics(uri, job)
		}
	}
}

// A present key with a nil slice clears the file's previous diagnostics.
func changedDiagnostics(old, next []diagnostic.Diagnostic) map[string][]diagnostic.Diagnostic {
	changes := diagnosticsByFile(next)
	for file, previous := range diagnosticsByFile(old) {
		current := changes[file]
		if reflect.DeepEqual(previous, current) {
			delete(changes, file)
		} else {
			changes[file] = current
		}
	}
	return changes
}

func diagnosticsByFile(diags []diagnostic.Diagnostic) map[string][]diagnostic.Diagnostic {
	result := make(map[string][]diagnostic.Diagnostic)
	for _, d := range diags {
		if d.File == "" {
			continue
		}
		// Compare disk diagnostics by document identity even when a watcher
		// and the index spell the path differently. Preserve virtual URIs.
		d.File = canonicalDocumentPath(d.File)
		result[d.File] = append(result[d.File], d)
	}
	return result
}
