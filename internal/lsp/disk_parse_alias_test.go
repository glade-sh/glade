package lsp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestDeletedDiskParseFailureClearsClosedAlias(t *testing.T) {
	path := filepath.Join(t.TempDir(), "First.cls")
	broken := []byte("class First {")
	if err := os.WriteFile(path, broken, 0600); err != nil {
		t.Fatal(err)
	}
	canonical := uriFromPath(path)
	alias := DocumentURI(strings.TrimSuffix(string(canonical), "First.cls") + "%2E/First.cls")
	h := NewHandler(typesys.Index{})
	var output bytes.Buffer
	var outputMu sync.Mutex
	s := &server{h: h, output: testMessageWriter(t, context.Background(), lockedWriter{&outputMu, &output}), ctx: context.Background(), pending: make(map[DocumentURI]*diagJob)}
	h.SetRefresher(func(_ context.Context, request RefreshRequest) (Base, error) {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return Base{}, nil
		}
		return Base{}, &ParseDiagnosticsError{
			Path: path, Digest: sha256.Sum256(broken),
			Diagnostics: []diagnostic.Diagnostic{{File: path, Message: "parse error"}},
		}
	})
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: alias, Text: "class First {}"}})
	s.refreshDisk(h.watchedFileEvents(DidChangeWatchedFilesParams{Changes: []FileEvent{{URI: canonical, Type: fileChanged}}}))
	notes := h.DidClose(DidCloseTextDocumentParams{TextDocument: TextDocumentIdentifier{URI: alias}})
	if got := notes[0].Params.(PublishDiagnosticsParams); got.URI != alias || len(got.Diagnostics) != 1 {
		t.Fatalf("alias close diagnostics = %#v", got)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	s.refreshDisk(h.watchedFileEvents(DidChangeWatchedFilesParams{Changes: []FileEvent{{URI: canonical, Type: fileDeleted}}}))
	s.backgroundWG.Wait()
	outputMu.Lock()
	defer outputMu.Unlock()
	last := map[DocumentURI]int{}
	for _, line := range strings.Split(output.String(), "Content-Length") {
		var uri struct {
			Params struct {
				URI         DocumentURI       `json:"uri"`
				Diagnostics []json.RawMessage `json:"diagnostics"`
			} `json:"params"`
		}
		if i := strings.Index(line, "{"); i >= 0 && json.Unmarshal([]byte(line[i:]), &uri) == nil {
			last[uri.Params.URI] = len(uri.Params.Diagnostics)
		}
	}
	if n, ok := last[alias]; !ok || n != 0 {
		t.Fatalf("after deletion alias diagnostics = %d (published %v), want cleared; output %q", n, ok, output.String())
	}
}

type lockedWriter struct {
	mu *sync.Mutex
	w  *bytes.Buffer
}

func (l lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

func TestLastAliasClosePublishesWatchedDiskParseFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "First.cls")
	broken := []byte("class First {")
	if err := os.WriteFile(path, broken, 0600); err != nil {
		t.Fatal(err)
	}
	canonical := uriFromPath(path)
	alias := DocumentURI(strings.TrimSuffix(string(canonical), "First.cls") + "%2E/First.cls")
	for _, tc := range []struct {
		name      string
		watched   DocumentURI
		surviving DocumentURI
		// A closed canonical URI receives the disk error even while an alias
		// is open; a watched alias maps to the open canonical URI instead.
		publishesCanonical bool
	}{
		{"canonical watch and alias close", canonical, alias, true},
		{"alias watch and canonical close", alias, canonical, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler(typesys.Index{})
			var output bytes.Buffer
			s := &server{h: h, output: testMessageWriter(t, context.Background(), &output), ctx: context.Background()}
			h.SetRefresher(func(_ context.Context, request RefreshRequest) (Base, error) {
				if len(request.Changed) != 1 {
					t.Fatalf("watched refresh = %#v", request)
				}
				return Base{}, &ParseDiagnosticsError{
					Path: request.Changed[0], Digest: sha256.Sum256(broken),
					Diagnostics: []diagnostic.Diagnostic{{File: request.Changed[0], Message: "parse error"}},
				}
			})
			// Close the selected URI first so its sibling becomes the path representative.
			for _, uri := range []DocumentURI{tc.surviving, tc.watched} {
				h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Text: "class First {}"}})
			}
			closeDoc := func(uri DocumentURI) []Notification {
				return h.DidClose(DidCloseTextDocumentParams{TextDocument: TextDocumentIdentifier{URI: uri}})
			}
			closeDoc(tc.watched)
			request := h.watchedFileEvents(DidChangeWatchedFilesParams{Changes: []FileEvent{{URI: tc.watched, Type: fileChanged}}})
			s.refreshDisk(request)
			if tc.publishesCanonical {
				if !strings.Contains(output.String(), strconv.Quote(string(canonical))) || strings.Contains(output.String(), string(alias)) {
					t.Fatalf("watcher did not publish only to the closed canonical URI: %s", output.String())
				}
			} else if output.Len() != 0 {
				t.Fatal("watcher published a disk error while the other alias was open")
			}
			notes := closeDoc(tc.surviving)
			if len(notes) != 1 || notes[0].Method != "textDocument/publishDiagnostics" {
				t.Fatalf("last close notifications = %#v", notes)
			}
			got := notes[0].Params.(PublishDiagnosticsParams)
			if got.URI != tc.surviving || len(got.Diagnostics) != 1 || got.Diagnostics[0].Message != "parse error" {
				t.Fatalf("last close diagnostics = %#v", got)
			}
		})
	}
}
