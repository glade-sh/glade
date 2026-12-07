package lsp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestClosedAliasFollowsDiskDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		firstParse, secondParse   bool
		finalSource, finalMessage string
	}{
		{"semantic recovery", false, false, "class First {}", ""},
		{"consecutive parse errors", true, true, "class First { (", "second disk error"},
		{"watched alias parse error to canonical semantic error", true, false, "class First { Unknown field; }", "unknown field type"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, uris := overlayServeProject(t, map[string]string{"First": "class First {}"})
			canonical := uris["First"]
			path := pathFromURI(canonical)
			alias := DocumentURI(strings.TrimSuffix(string(canonical), "First.cls") + "%2E/First.cls")
			h := NewHandler(typesys.Index{})
			t.Cleanup(h.Close)
			ctx := context.Background()
			var out bytes.Buffer
			s := &server{ctx: ctx, h: h, output: testMessageWriter(t, ctx, &out), pending: make(map[DocumentURI]*diagJob)}
			refresh := func(source, message string, parseFailure bool, notify func()) {
				t.Helper()
				if err := os.WriteFile(path, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
				h.SetRefresher(func(ctx context.Context, request RefreshRequest) (Base, error) {
					file := request.Changed[0]
					var diagnostics []diagnostic.Diagnostic
					if message != "" {
						diagnostics = []diagnostic.Diagnostic{{File: file, Severity: diagnostic.Error, Message: message}}
					}
					if parseFailure {
						return Base{}, &ParseDiagnosticsError{Path: file, Digest: sha256.Sum256([]byte(source)), Diagnostics: diagnostics}
					}
					b, err := (&recordingRefresher{root: p.Root}).refresh(ctx, request)
					b.Analyze = func(typesys.Index) sema.Result { return sema.Result{Diagnostics: diagnostics} }
					return b, err
				})
				notify()
				s.backgroundWG.Wait()
			}
			h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: alias, Text: "class First {}"}})
			firstSource := "class First { Unknown field; }"
			if tc.firstParse {
				firstSource = "class First {"
			}
			refresh(firstSource, "first disk error", tc.firstParse, func() {
				watched := canonical
				if tc.firstParse && !tc.secondParse {
					watched = alias
				}
				s.refreshDisk(h.watchedFileEvents(DidChangeWatchedFilesParams{Changes: []FileEvent{{URI: watched, Type: fileChanged}}}))
			})
			notes := h.DidClose(DidCloseTextDocumentParams{TextDocument: TextDocumentIdentifier{URI: alias}})
			if got := notes[0].Params.(PublishDiagnosticsParams); got.URI != alias || len(got.Diagnostics) != 1 || got.Diagnostics[0].Message != "first disk error" {
				t.Fatalf("closed alias diagnostics = %+v", got)
			}
			out.Reset()
			want := tc.finalMessage
			refresh(tc.finalSource, want, tc.secondParse, func() {
				s.enqueueRefresh(pathFromURI(canonical))
			})
			reader := NewProtocolReader(&out)
			last := make(map[DocumentURI][]Diagnostic)
			for {
				data, err := reader.Read()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				var msg struct{ Params PublishDiagnosticsParams }
				if err := json.Unmarshal(data, &msg); err != nil {
					t.Fatal(err)
				}
				last[msg.Params.URI] = msg.Params.Diagnostics
			}
			for _, uri := range []DocumentURI{canonical, alias} {
				ds, ok := last[uri]
				if !ok || (want == "" && len(ds) != 0) || (want != "" && (len(ds) != 1 || ds[0].Message != want)) {
					t.Errorf("diagnostics for %s = %+v (published %v), want %q", uri, ds, ok, want)
				}
			}
		})
	}
}

func TestMissingOpenURIPreservesDiskDefinition(t *testing.T) {
	p, uris := overlayServeProject(t, map[string]string{"Real": "class Real {}", "Decoy": "class Decoy {}"})
	h := overlayServeHandler(t, p, plainOverlayAnalysis)
	t.Cleanup(h.Close)
	h.DidOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{Text: "class Decoy {}"}})
	got := h.Definition(DefinitionParams{TextDocument: TextDocumentIdentifier{URI: uris["Real"]}, Position: Position{Character: 6}})
	if len(got) != 1 || got[0].URI != uris["Real"] {
		t.Fatalf("definition of Real = %+v, want %s", got, uris["Real"])
	}
}

func TestPublishChangedCostWithUnrelatedOpenDocuments(t *testing.T) {
	h := NewHandler(typesys.Index{})
	t.Cleanup(h.Close)
	ctx := context.Background()
	s := &server{ctx: ctx, h: h, output: testMessageWriter(t, ctx, io.Discard)}
	changes := make(map[string][]diagnostic.Diagnostic)
	const n = 100
	root := t.TempDir()
	for i := range n {
		changes[filepath.Join(root, fmt.Sprintf("Closed%d.cls", i))] = nil
	}
	allocs := func() float64 {
		return testing.AllocsPerRun(3, func() { s.publishChanged(changes, changes, h.gen.Load(), false) })
	}
	baseline := allocs()
	// Untitled documents have valid URIs and no absolute filesystem path
	// to memoize. Looking up closed files should never normalize their URIs.
	for i := range n {
		uri := DocumentURI(fmt.Sprintf("untitled:Open%d.cls", i))
		h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri}})
	}
	if extra := allocs() - baseline; extra > 2*n {
		t.Fatalf("publishing %d closed paths with %d unrelated open documents allocated %.0f extra times", n, n, extra)
	}
}

func TestRefreshClearsOnlyRequestedVirtualDocument(t *testing.T) {
	const cleared DocumentURI = "scratch://workspace/A.cls"
	const retained DocumentURI = "scratch:/workspace/A.cls"
	diagnostics := []diagnostic.Diagnostic{
		{File: string(cleared), Message: "resolved"},
		{File: string(retained), Message: "still present"},
	}
	h := NewPendingHandler()
	t.Cleanup(h.Close)
	h.SetBase(Base{Analyze: func(typesys.Index) sema.Result {
		return sema.Result{Diagnostics: diagnostics}
	}})
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: retained}})
	notes := h.DidClose(DidCloseTextDocumentParams{TextDocument: TextDocumentIdentifier{URI: retained}})
	if got := notes[0].Params.(PublishDiagnosticsParams); got.URI != retained || len(got.Diagnostics) == 0 {
		t.Fatalf("expected diagnostics on close for %s, got %+v", retained, got)
	}
	h.SetRefresher(func(context.Context, RefreshRequest) (Base, error) {
		return Base{Analyze: func(typesys.Index) sema.Result {
			return sema.Result{Diagnostics: diagnostics[1:]}
		}}, nil
	})
	var out bytes.Buffer
	ctx := context.Background()
	s := &server{ctx: ctx, h: h, output: testMessageWriter(t, ctx, &out)}
	s.refreshDisk(RefreshRequest{Changed: []string{string(cleared)}})
	reader := NewProtocolReader(&out)
	data, err := reader.Read()
	if err != nil {
		t.Fatal(err)
	}
	var note struct{ Params PublishDiagnosticsParams }
	if err := json.Unmarshal(data, &note); err != nil {
		t.Fatal(err)
	}
	if note.Params.URI != cleared || len(note.Params.Diagnostics) != 0 {
		t.Fatalf("expected clear for %s, got %+v", cleared, note.Params)
	}
	if data, err := reader.Read(); err != io.EOF {
		t.Fatalf("unexpected additional diagnostic publication %s (%v)", data, err)
	}
}
