package lsp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestRefreshPublishesChangedDiagnosticsInPathOrder(t *testing.T) {
	root := t.TempDir()
	added := filepath.Join(root, "Added.cls")
	cleared := filepath.Join(root, "Cleared.cls")
	updated := filepath.Join(root, "Updated.cls")
	unchanged := filepath.Join(root, "Unchanged.cls")
	old := []diagnostic.Diagnostic{
		{File: updated, Severity: diagnostic.Error, Message: "old error"},
		{File: cleared, Severity: diagnostic.Error, Message: "resolved error"},
		{File: unchanged, Severity: diagnostic.Error, Message: "same error"},
	}
	next := []diagnostic.Diagnostic{
		{File: unchanged, Severity: diagnostic.Error, Message: "same error"},
		{File: updated, Severity: diagnostic.Error, Message: "first error"},
		{File: updated, Severity: diagnostic.Error, Message: "second error"},
		{File: added, Severity: diagnostic.Error, Message: "added error"},
	}
	want := []struct {
		path     string
		messages []string
	}{
		{added, []string{"added error"}},
		{cleared, nil},
		{updated, []string{"first error", "second error"}},
	}

	h := NewHandler(typesys.Index{})
	t.Cleanup(h.parser.Close)
	var out bytes.Buffer
	s := &server{h: h, output: testMessageWriter(t, context.Background(), &out), ctx: context.Background()}
	for run := range 20 {
		changes := changedDiagnostics(old, next)
		s.publishChanged(changes, changes, h.gen.Load(), false)
		reader := NewProtocolReader(&out)
		for _, expected := range want {
			data, err := reader.Read()
			if err != nil {
				t.Fatalf("run %d: read notification for %s: %v", run, filepath.Base(expected.path), err)
			}
			var notification struct {
				Method string                   `json:"method"`
				Params PublishDiagnosticsParams `json:"params"`
			}
			if err := json.Unmarshal(data, &notification); err != nil {
				t.Fatal(err)
			}
			var messages []string
			for _, diag := range notification.Params.Diagnostics {
				messages = append(messages, diag.Message)
			}
			if notification.Method != "textDocument/publishDiagnostics" ||
				notification.Params.URI != uriFromPath(expected.path) ||
				!slices.Equal(messages, expected.messages) {
				t.Fatalf("run %d: unexpected publication %+v for %s", run, notification, filepath.Base(expected.path))
			}
		}
		if _, err := reader.Read(); err != io.EOF {
			t.Fatalf("run %d: expected end of notifications, got %v", run, err)
		}
	}
}

func TestDiskRefreshClearsCanonicalDiagnosticsWithOpenURIAlias(t *testing.T) {
	path := filepath.Join(t.TempDir(), "App.cls")
	uri := uriFromPath(path)
	alias := DocumentURI(strings.TrimSuffix(string(uri), "App.cls") + "%41pp.cls")
	h := NewHandler(typesys.Index{})
	t.Cleanup(h.parser.Close)
	var out bytes.Buffer
	s := &server{h: h, output: testMessageWriter(t, context.Background(), &out), ctx: context.Background(), pending: make(map[DocumentURI]*diagJob)}

	// Keep the latest publish for each URI, as an LSP client does.
	counts := map[DocumentURI]int{}
	refresh := func(diagnostics []diagnostic.Diagnostic) {
		t.Helper()
		h.SetRefresher(func(context.Context, RefreshRequest) (Base, error) {
			return Base{Analyze: func(typesys.Index) sema.Result {
				return sema.Result{Diagnostics: diagnostics}
			}}, nil
		})
		s.refreshDisk(RefreshRequest{Changed: []string{path}})
		reader := NewProtocolReader(&out)
		for {
			data, err := reader.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			var notification struct {
				Params PublishDiagnosticsParams `json:"params"`
			}
			if err := json.Unmarshal(data, &notification); err != nil {
				t.Fatal(err)
			}
			counts[notification.Params.URI] = len(notification.Params.Diagnostics)
		}
	}
	refresh([]diagnostic.Diagnostic{{File: path, Severity: diagnostic.Error, Message: "disk error"}})
	if counts[uri] != 1 {
		t.Fatal("expected an initial diagnostic on the canonical URI")
	}
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{
		URI: alias, Version: 1, Text: "public class App {",
	}})
	refresh(nil)
	if counts[uri] != 0 {
		t.Fatal("resolved disk diagnostic remained on the canonical URI")
	}
}

func TestRefreshPublishesMixedDiagnosticsInPathOrder(t *testing.T) {
	root := t.TempDir()
	openPath := filepath.Join(root, "A.cls")
	closedPath := filepath.Join(root, "B.cls")
	openURI := uriFromPath(openPath)
	h := NewHandler(typesys.Index{})
	t.Cleanup(h.parser.Close)
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{
		URI: openURI, Text: "public class A {",
	}})
	next := []diagnostic.Diagnostic{
		{File: closedPath, Severity: diagnostic.Error, Message: "closed error"},
		{File: openPath, Severity: diagnostic.Error, Message: "disk error"},
	}
	var out bytes.Buffer
	s := &server{h: h, output: testMessageWriter(t, context.Background(), &out), ctx: context.Background(), pending: make(map[DocumentURI]*diagJob)}
	changes := changedDiagnostics(nil, next)
	s.publishChanged(changes, changes, h.gen.Load(), false)
	s.backgroundWG.Wait()

	reader := NewProtocolReader(&out)
	for _, want := range []DocumentURI{openURI, uriFromPath(closedPath)} {
		data, err := reader.Read()
		if err != nil {
			t.Fatalf("read diagnostics for %s: %v", want, err)
		}
		var notification struct {
			Method string                   `json:"method"`
			Params PublishDiagnosticsParams `json:"params"`
		}
		if err := json.Unmarshal(data, &notification); err != nil {
			t.Fatal(err)
		}
		params := notification.Params
		if notification.Method != "textDocument/publishDiagnostics" || params.URI != want || len(params.Diagnostics) == 0 {
			t.Fatalf("publication = %+v, want diagnostics for %s", notification, want)
		}
		message := params.Diagnostics[0].Message
		if params.URI == openURI && message == "disk error" {
			t.Fatalf("open document received disk diagnostics: %+v", params.Diagnostics)
		}
		if params.URI != openURI && message != "closed error" {
			t.Fatalf("closed document received unexpected diagnostics: %+v", params.Diagnostics)
		}
	}
	if _, err := reader.Read(); err != io.EOF {
		t.Fatalf("expected end of notifications, got %v", err)
	}
}

func TestRefreshUsesBufferOpenedDuringEarlierDiagnosticWrite(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "A.cls")
	later := filepath.Join(root, "B.cls")
	laterURI := uriFromPath(later)
	h := NewHandler(typesys.Index{})
	t.Cleanup(h.parser.Close)
	out := &firstDiagnosticWriter{beforeWrite: func() {
		h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{
			URI: laterURI, Version: 1, Text: "public class B {",
		}})
	}}
	s := &server{h: h, output: testMessageWriter(t, context.Background(), out), ctx: context.Background(), pending: make(map[DocumentURI]*diagJob)}
	diags := []diagnostic.Diagnostic{
		{File: first, Severity: diagnostic.Error, Message: "first disk diagnostic"},
		{File: later, Severity: diagnostic.Error, Message: "stale disk diagnostic"},
	}
	changes := changedDiagnostics(nil, diags)
	s.publishChanged(changes, changes, h.gen.Load(), false)

	reader := NewProtocolReader(out)
	for _, uri := range []DocumentURI{uriFromPath(first), laterURI} {
		data, err := reader.Read()
		if err != nil {
			t.Fatalf("read diagnostics for %s: %v", uri, err)
		}
		var notification struct {
			Params PublishDiagnosticsParams `json:"params"`
		}
		if err := json.Unmarshal(data, &notification); err != nil {
			t.Fatal(err)
		}
		params := notification.Params
		if params.URI != uri || len(params.Diagnostics) == 0 {
			t.Fatalf("publication = %+v, want diagnostics for %s", params, uri)
		}
		for _, d := range params.Diagnostics {
			if d.Message == "stale disk diagnostic" {
				t.Fatalf("newly opened buffer received disk diagnostics: %+v", params.Diagnostics)
			}
		}
	}
	if _, err := reader.Read(); err != io.EOF {
		t.Fatalf("expected end of notifications, got %v", err)
	}
}

type firstDiagnosticWriter struct {
	bytes.Buffer
	beforeWrite func()
}

func (w *firstDiagnosticWriter) Write(data []byte) (int, error) {
	if before := w.beforeWrite; before != nil {
		w.beforeWrite = nil
		before()
	}
	return w.Buffer.Write(data)
}

func TestOverlayRefreshPublishesCappedBuffersInPathOrder(t *testing.T) {
	sources := map[string]string{"A": "public class A {}", "B": "public class B {}"}
	p, uris := overlayServeProject(t, sources)
	padding := "\n//" + strings.Repeat("x", maxOverlayDocumentBytes)
	for round := range 8 {
		h := overlayServeHandler(t, p, plainOverlayAnalysis)
		t.Cleanup(h.parser.Close)
		for _, name := range []string{"B", "A"} {
			h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{
				URI: uris[name], Version: 1, Text: sources[name] + padding,
			}})
		}
		var out bytes.Buffer
		s := &server{h: h, output: testMessageWriter(t, context.Background(), &out), ctx: context.Background(), pending: make(map[DocumentURI]*diagJob)}
		before := h.gen.Load()
		s.overlayPass(s.ctx)
		s.backgroundWG.Wait()
		if h.gen.Load() != before {
			t.Fatal("capped overlay changed the semantic generation")
		}
		reader := NewProtocolReader(&out)
		for _, name := range []string{"A", "B"} {
			if !h.fallback.Load().parserOnlyDocument(h.documents[uris[name]]) {
				t.Fatalf("%s did not enter parser-only fallback", name)
			}
			data, err := reader.Read()
			if err != nil {
				t.Fatal(err)
			}
			var notification struct {
				Method string                   `json:"method"`
				Params PublishDiagnosticsParams `json:"params"`
			}
			if err := json.Unmarshal(data, &notification); err != nil {
				t.Fatal(err)
			}
			if notification.Method != "textDocument/publishDiagnostics" || len(notification.Params.Diagnostics) != 0 {
				t.Fatalf("unexpected notification for clean capped buffer: %+v", notification)
			}
			if got := notification.Params.URI; got != uris[name] {
				t.Fatalf("round %d: published %s, want %s.cls", round, filepath.Base(pathFromURI(got)), name)
			}
		}
		if _, err := reader.Read(); err != io.EOF {
			t.Fatalf("expected end of notifications, got %v", err)
		}
	}
}

func TestOverlayRefreshPublishesDiagnosticsForEveryOpenURIAlias(t *testing.T) {
	const appSource = "public class App { void run() { Dependency.target(); } }"
	const dependencySource = "public class Dependency { public static void target() {} }"
	p, uris := overlayServeProject(t, map[string]string{"App": appSource, "Dependency": dependencySource})
	h := overlayServeHandler(t, p, plainOverlayAnalysis)
	t.Cleanup(h.parser.Close)
	app, dependency := uris["App"], uris["Dependency"]
	alias := DocumentURI(strings.TrimSuffix(string(app), "App.cls") + "%41pp.cls")
	for _, uri := range []DocumentURI{app, alias} {
		h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{
			URI: uri, Version: 1, Text: appSource,
		}})
	}
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{
		URI: dependency, Version: 1, Text: dependencySource,
	}})
	for _, uri := range []DocumentURI{app, alias} {
		initial := h.currentDiagnostics(context.Background(), uri)
		if len(initial) != 1 || len(initial[0].Params.(PublishDiagnosticsParams).Diagnostics) != 0 {
			t.Fatalf("expected clean initial diagnostics for %s, got %+v", uri, initial)
		}
	}
	if _, err := h.applyChange(DidChangeTextDocumentParams{
		TextDocument:   VersionedTextDocumentIdentifier{URI: dependency, Version: 2},
		ContentChanges: []TextDocumentContentChangeEvent{{Text: "public class Dependency {}"}},
	}); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	ctx := context.Background()
	s := &server{h: h, output: testMessageWriter(t, ctx, &out), ctx: ctx, pending: make(map[DocumentURI]*diagJob)}
	s.overlayPass(ctx)
	reader := NewProtocolReader(&out)
	for _, want := range []DocumentURI{alias, app, dependency} {
		data, err := reader.Read()
		if err != nil {
			t.Fatalf("read diagnostics for %s: %v", want, err)
		}
		var notification struct {
			Method string                   `json:"method"`
			Params PublishDiagnosticsParams `json:"params"`
		}
		if err := json.Unmarshal(data, &notification); err != nil {
			t.Fatal(err)
		}
		params := notification.Params
		if notification.Method != "textDocument/publishDiagnostics" || params.URI != want {
			t.Fatalf("publication = %+v, want diagnostics for %s", notification, want)
		}
		if want == dependency {
			if len(params.Diagnostics) != 0 {
				t.Fatalf("dependency diagnostics = %+v, want none", params.Diagnostics)
			}
		} else if len(params.Diagnostics) != 1 || !strings.Contains(params.Diagnostics[0].Message, "target") {
			t.Fatalf("diagnostics for %s = %+v, want missing target method", want, params.Diagnostics)
		}
	}
	if _, err := reader.Read(); err != io.EOF {
		t.Fatalf("expected end of notifications, got %v", err)
	}
}

func TestDiagnosticsDrainPublishesPendingDocumentsInURIOrder(t *testing.T) {
	root := t.TempDir()
	first := uriFromPath(filepath.Join(root, "First.cls"))
	second := uriFromPath(filepath.Join(root, "Second.cls"))
	third := uriFromPath(filepath.Join(root, "Third.cls"))
	h := NewHandler(typesys.Index{})
	t.Cleanup(h.parser.Close)

	for run := range 20 {
		var out bytes.Buffer
		s := &server{h: h, output: testMessageWriter(t, context.Background(), &out), ctx: context.Background(), pending: make(map[DocumentURI]*diagJob)}
		for _, uri := range []DocumentURI{third, second, first} {
			s.schedule(uri, time.Hour)
		}
		s.drain()

		reader := NewProtocolReader(&out)
		for _, expected := range []DocumentURI{first, second, third} {
			data, err := reader.Read()
			if err != nil {
				t.Fatalf("run %d: read pending diagnostics: %v", run, err)
			}
			var notification struct {
				Method string                   `json:"method"`
				Params PublishDiagnosticsParams `json:"params"`
			}
			if err := json.Unmarshal(data, &notification); err != nil {
				t.Fatal(err)
			}
			if notification.Method != "textDocument/publishDiagnostics" ||
				notification.Params.URI != expected || len(notification.Params.Diagnostics) != 0 {
				t.Fatalf("run %d: unexpected publication %+v for %s", run, notification, expected)
			}
		}
		if _, err := reader.Read(); err != io.EOF {
			t.Fatalf("run %d: expected end of notifications, got %v", run, err)
		}
	}
}

// EOF can arrive between two synchronous diagnostic publishes by the worker.
func TestDiagnosticsDrainWaitsForTwoOpenDocumentsDuringRefresh(t *testing.T) {
	root := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		h := NewHandler(typesys.Index{})
		defer h.parser.Close()
		first, second := filepath.Join(root, "First.cls"), filepath.Join(root, "Second.cls")
		for _, path := range []string{first, second} {
			h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{
				URI: uriFromPath(path), Text: "public class Draft {",
			}})
		}
		h.SetRefresher(func(context.Context, RefreshRequest) (Base, error) {
			return Base{Analyze: func(typesys.Index) sema.Result {
				return sema.Result{Diagnostics: []diagnostic.Diagnostic{
					{File: first, Severity: diagnostic.Error, Message: "first disk error"},
					{File: second, Severity: diagnostic.Error, Message: "second disk error"},
				}}
			}}, nil
		})

		out, writer := io.Pipe()
		defer out.Close()
		defer writer.Close()
		s := &server{h: h, output: testMessageWriter(t, context.Background(), writer), ctx: context.Background(), pending: make(map[DocumentURI]*diagJob)}
		s.enqueueRefresh(first)
		synctest.Wait() // The worker is blocked writing its first notification.

		drained := make(chan struct{})
		go func() {
			s.drain()
			_ = writer.Close()
			close(drained)
		}()
		synctest.Wait() // EOF has entered drain before the first write completes.

		reader := NewProtocolReader(out)
		remaining := map[DocumentURI]bool{uriFromPath(first): true, uriFromPath(second): true}
		for range 2 {
			data, err := reader.Read()
			if err != nil {
				t.Fatalf("read refresh diagnostics: %v", err)
			}
			var notification struct {
				Method string                   `json:"method"`
				Params PublishDiagnosticsParams `json:"params"`
			}
			if err := json.Unmarshal(data, &notification); err != nil {
				t.Fatal(err)
			}
			if notification.Method != "textDocument/publishDiagnostics" || !remaining[notification.Params.URI] {
				t.Fatalf("unexpected refresh publication: %+v", notification)
			}
			delete(remaining, notification.Params.URI)
		}
		<-drained
	})
}

func testMessageWriter(t *testing.T, parent context.Context, w io.Writer) *messageWriter {
	t.Helper()
	ctx, cancel := context.WithCancel(parent)
	t.Cleanup(cancel)
	return startMessageWriter(ctx, w)
}
