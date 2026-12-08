package lsp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestDiskParseFailureRespectsBufferAndDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "First.cls")
	broken := []byte("public class First {")
	if err := os.WriteFile(path, broken, 0600); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(typesys.Index{})
	var output bytes.Buffer
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &server{
		h:      h,
		output: testMessageWriter(t, ctx, &output),
		ctx:    ctx,
	}
	line := 7
	failure := &ParseDiagnosticsError{Path: path, Digest: sha256.Sum256(broken), Diagnostics: []diagnostic.Diagnostic{{File: path, Severity: diagnostic.Error, Message: "parse error", Range: &diagnostic.Range{}, NativeLine: &line}}}
	uri := uriFromPath(path)
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Text: "public class First {}"}})
	s.publishDiskParseFailure(failure, h.gen.Load())
	if output.Len() != 0 {
		t.Fatal("disk error published over open buffer")
	}
	h.applyClose(uri)
	if got := h.diagnosticsForDocument(uri); len(got) != 1 || got[0].Message != "parse error" {
		t.Fatalf("closed diagnostics = %#v", got)
	}
	returned := h.diagnosticsForDocument(uri)
	returned[0].Message = "modified"
	returned[0].Range.Start.Line = 99
	*returned[0].NativeLine = 99
	again := h.diagnosticsForDocument(uri)
	if again[0].Message != "parse error" || again[0].Range.Start.Line != 0 || *again[0].NativeLine != 7 {
		t.Fatalf("returned diagnostic changed stored data: %#v", again)
	}
	if err := os.WriteFile(path, []byte("public class First {}"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := h.diagnosticsForDocument(uri); len(got) != 0 {
		t.Fatalf("stale diagnostics = %#v", got)
	}
	output.Reset()
	s.publishDiskParseFailure(failure, h.gen.Load())
	if output.Len() != 0 {
		t.Fatal("published diagnostics for superseded disk contents")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if got := h.diagnosticsForDocument(uri); len(got) != 0 {
		t.Fatalf("deleted file diagnostics = %#v", got)
	}
	if err := os.WriteFile(path, broken, 0600); err != nil {
		t.Fatal(err)
	}
	oldGeneration := h.gen.Load()
	h.gen.Store(newGeneration(typesys.Index{}, 2, nil))
	s.publishDiskParseFailure(failure, oldGeneration)
	if output.Len() != 0 {
		t.Fatal("published diagnostics from a superseded generation")
	}
}

func TestReplacingDiagnosticsKeepsGenerationImmutable(t *testing.T) {
	original := []diagnostic.Diagnostic{{File: "first.cls", Message: "old"}, {File: "second.cls", Message: "keep"}}
	updated := replaceFileDiagnostics(original, "first.cls", []diagnostic.Diagnostic{{File: "first.cls", Message: "parse"}})
	if original[0].Message != "old" || original[1].Message != "keep" {
		t.Fatalf("mutated generation: %#v", original)
	}
	updated[0].Message = "changed"
	if original[1].Message != "keep" {
		t.Fatalf("replacement shares generation slice: %#v", original)
	}
}

func TestDiskParseFailurePublishesClosedCanonicalURIWithOpenAlias(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "App.cls")
	broken := []byte("public class App {")
	if err := os.WriteFile(path, broken, 0600); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(typesys.Index{})
	var output bytes.Buffer
	s := &server{h: h, output: testMessageWriter(t, context.Background(), &output), ctx: context.Background()}
	failure := &ParseDiagnosticsError{Path: path, Digest: sha256.Sum256(broken), Diagnostics: []diagnostic.Diagnostic{{File: path, Severity: diagnostic.Error, Message: "parse error", Range: &diagnostic.Range{}}}}
	uri := uriFromPath(path)
	alias := DocumentURI(strings.TrimSuffix(string(uri), "App.cls") + "%41pp.cls")
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: alias, Text: "public class App {}"}})
	s.publishDiskParseFailure(failure, h.gen.Load())
	if !strings.Contains(output.String(), strconv.Quote(string(uri))) || !strings.Contains(output.String(), "parse error") {
		t.Fatalf("closed canonical URI did not receive the disk error: %s", output.String())
	}
	if strings.Contains(output.String(), string(alias)) {
		t.Fatalf("disk error published over the open alias: %s", output.String())
	}
}

func TestDiskParseFailureRechecksRepairAfterPublicationWait(t *testing.T) {
	const clean = "public class First {}"
	project, uris := overlayServeProject(t, map[string]string{"First": clean})
	h := overlayServeHandler(t, project, plainOverlayAnalysis)
	uri := uris["First"]
	path := pathFromURI(uri)
	broken := []byte("public class First {")
	if err := os.WriteFile(path, broken, 0600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	s := &server{h: h, output: testMessageWriter(t, t.Context(), &output), ctx: context.Background()}
	failure := &ParseDiagnosticsError{Path: path, Digest: sha256.Sum256(broken), Diagnostics: []diagnostic.Diagnostic{{File: path, Message: "parse error"}}}

	// Hold the previous publication open until the failed parse is waiting
	// for its turn. A mutex wait does not count as blocked in synctest.
	s.pubMu.Lock()
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.publishDiskParseFailure(failure, h.gen.Load())
	}()
	func() {
		defer s.pubMu.Unlock()
		deadline := time.Now().Add(5 * time.Second)
		for {
			var stacks bytes.Buffer
			if err := pprof.Lookup("goroutine").WriteTo(&stacks, 2); err != nil {
				t.Fatal(err)
			}
			waiting := false
			for stack := range strings.SplitSeq(stacks.String(), "\n\n") {
				if strings.Contains(stack, "[sync.Mutex.Lock") && strings.Contains(stack, "(*server).publishDiskParseFailure(") {
					waiting = true
					break
				}
			}
			if waiting {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("parse failure did not reach the publication lock")
			}
			time.Sleep(time.Millisecond)
		}

		if err := os.WriteFile(path, []byte(clean), 0600); err != nil {
			t.Fatal(err)
		}
		request := h.watchedFileEvents(DidChangeWatchedFilesParams{Changes: []FileEvent{{URI: uri, Type: fileChanged}}})
		if !request.empty() {
			t.Fatalf("restoring indexed bytes scheduled a refresh: %#v", request)
		}
	}()
	<-done
	if len(h.diskParse) != 0 || output.Len() != 0 {
		t.Fatal("stored or published a parse failure after the file was repaired")
	}
}
