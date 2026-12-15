//go:build darwin || linux

package lsp

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/typesys"
)

func TestReferencesAndRenameUseOpenBufferOverFIFO(t *testing.T) {
	for _, state := range []string{"warm", "cold"} {
		t.Run(state, func(t *testing.T) {
			for _, request := range []string{"references", "rename"} {
				t.Run(request, func(t *testing.T) {
					// Isolate the request so a blocking disk open fails this case
					// without leaving a goroutine stuck in the test process.
					if runFIFORequestSubprocess(t) {
						return
					}

					dir := t.TempDir()
					declaration := filepath.Join(dir, "Needle.cls")
					buffer := filepath.Join(dir, "Buffer.cls")
					for path, text := range map[string]string{declaration: "class Needle {}", buffer: "class Buffer {}"} {
						if err := os.WriteFile(path, []byte(text), 0600); err != nil {
							t.Fatal(err)
						}
					}
					h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{
						{Name: "Needle", File: declaration}, {Name: "Buffer", File: buffer},
					}})
					if state == "warm" {
						if got := h.snapshot().referenceCandidates("Needle").files; !reflect.DeepEqual(got, []string{declaration}) {
							t.Fatalf("initial candidates = %v", got)
						}
					}
					bufferURI := uriFromPath(buffer)
					h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: bufferURI, Text: "class Buffer { Needle value; }"}})
					if err := os.Remove(buffer); err != nil {
						t.Fatal(err)
					}
					if err := syscall.Mkfifo(buffer, 0600); err != nil {
						t.Fatal(err)
					}

					doc := TextDocumentIdentifier{URI: uriFromPath(declaration)}
					pos := Position{Character: len("class ")}
					want := []Location{
						{URI: bufferURI, Range: Range{Start: Position{Character: 15}, End: Position{Character: 21}}},
						{URI: doc.URI, Range: Range{Start: pos, End: Position{Character: 12}}},
					}
					if request == "references" {
						params := ReferenceParams{TextDocument: doc, Position: pos, Context: ReferenceContext{IncludeDeclaration: true}}
						if got := h.References(params); !reflect.DeepEqual(got, want) {
							t.Fatalf("references = %#v, want %#v", got, want)
						}
					} else {
						params := RenameParams{TextDocument: doc, Position: pos, NewName: "Replacement"}
						edit := &WorkspaceEdit{Changes: make(map[DocumentURI][]TextEdit)}
						for _, loc := range want {
							edit.Changes[loc.URI] = []TextEdit{{Range: loc.Range, NewText: params.NewName}}
						}
						if got := h.Rename(params); !reflect.DeepEqual(got, edit) {
							t.Fatalf("rename = %#v, want %#v", got, edit)
						}
					}
				})
			}
		})
	}
}

func runFIFORequestSubprocess(t *testing.T) bool {
	t.Helper()
	const child = "GLADE_TEST_LSP_FIFO"
	if os.Getenv(child) == "1" {
		return false
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	pattern := "^" + strings.ReplaceAll(t.Name(), "/", "$/^") + "$"
	command := exec.CommandContext(ctx, os.Args[0], "-test.run="+pattern, "-test.timeout=3s")
	command.Env = append(os.Environ(), child+"=1", "TMPDIR="+t.TempDir())
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("FIFO request: %v\n%s", err, output)
	}
	return true
}

func TestReferencesAndRenameReadClosedFIFOOnce(t *testing.T) {
	for _, request := range []string{"references", "rename"} {
		t.Run(request, func(t *testing.T) {
			if runFIFORequestSubprocess(t) {
				return
			}
			dir := t.TempDir()
			declaration := filepath.Join(dir, "Needle.cls")
			fifo := filepath.Join(dir, "Buffer.cls")
			for path, text := range map[string]string{declaration: "class Needle {}", fifo: "class Buffer {}"} {
				if err := os.WriteFile(path, []byte(text), 0600); err != nil {
					t.Fatal(err)
				}
			}
			h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{
				{Name: "Needle", File: declaration}, {Name: "Buffer", File: fifo},
			}})
			if got := h.snapshot().referenceCandidates("Needle").files; !reflect.DeepEqual(got, []string{declaration}) {
				t.Fatalf("initial candidates = %v", got)
			}
			if err := os.Remove(fifo); err != nil {
				t.Fatal(err)
			}
			if err := syscall.Mkfifo(fifo, 0600); err != nil {
				t.Fatal(err)
			}
			written := make(chan error, 1)
			go func() {
				written <- os.WriteFile(fifo, []byte("class Buffer { Needle value; }"), 0600)
			}()
			doc := TextDocumentIdentifier{URI: uriFromPath(declaration)}
			fifoURI := uriFromPath(fifo)
			pos := Position{Character: 6}
			fifoRange := Range{Start: Position{Character: 15}, End: Position{Character: 21}}
			declRange := Range{Start: pos, End: Position{Character: 12}}
			if request == "references" {
				params := ReferenceParams{TextDocument: doc, Position: pos, Context: ReferenceContext{IncludeDeclaration: true}}
				want := []Location{{URI: fifoURI, Range: fifoRange}, {URI: doc.URI, Range: declRange}}
				if got := h.References(params); !reflect.DeepEqual(got, want) {
					t.Errorf("references = %#v, want %#v", got, want)
				}
			} else {
				params := RenameParams{TextDocument: doc, Position: pos, NewName: "Replacement"}
				want := &WorkspaceEdit{Changes: map[DocumentURI][]TextEdit{
					fifoURI: {{Range: fifoRange, NewText: params.NewName}},
					doc.URI: {{Range: declRange, NewText: params.NewName}},
				}}
				if got := h.Rename(params); !reflect.DeepEqual(got, want) {
					t.Errorf("rename = %#v, want %#v", got, want)
				}
			}
			if err := <-written; err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestReferencesAndRenameDuringInterveningBufferEdit(t *testing.T) {
	for _, request := range []string{"references", "rename"} {
		t.Run(request, func(t *testing.T) {
			if runFIFORequestSubprocess(t) {
				return
			}
			dir := t.TempDir()
			fifo := filepath.Join(dir, "AWait.cls")
			declaration := filepath.Join(dir, "Needle.cls")
			for path, text := range map[string]string{declaration: "class Needle {}", fifo: "class AWait { Needle value; }"} {
				if err := os.WriteFile(path, []byte(text), 0600); err != nil {
					t.Fatal(err)
				}
			}
			h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{
				{Name: "Needle", File: declaration}, {Name: "AWait", File: fifo},
			}})
			h.snapshot().referenceCandidates("Needle")
			if err := os.Remove(fifo); err != nil {
				t.Fatal(err)
			}
			if err := syscall.Mkfifo(fifo, 0600); err != nil {
				t.Fatal(err)
			}

			oldURI := uriFromPath(filepath.Join(dir, "ZOld.cls"))
			newURI := uriFromPath(filepath.Join(dir, "ZNew.cls"))
			const occurrence = "class Buffer { Needle value; }"
			h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: oldURI, Text: occurrence}})
			moved := make(chan error, 1)
			go func() {
				// The request has selected candidates when its scanner opens
				// AWait. Hold its disk read while moving the unsaved occurrence.
				writer, err := os.OpenFile(fifo, os.O_WRONLY, 0)
				if err != nil {
					moved <- err
					return
				}
				h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: newURI, Text: occurrence}})
				_, err = h.applyChange(DidChangeTextDocumentParams{
					TextDocument:   VersionedTextDocumentIdentifier{URI: oldURI, Version: 2},
					ContentChanges: []TextDocumentContentChangeEvent{{Text: "class Buffer { OtherX value; }"}},
				})
				closeErr := writer.Close()
				if err == nil {
					err = closeErr
				}
				moved <- err
			}()

			doc := TextDocumentIdentifier{URI: uriFromPath(declaration)}
			pos := Position{Character: 6}
			declRange := Range{Start: pos, End: Position{Character: 12}}
			bufferRange := Range{Start: Position{Character: 15}, End: Position{Character: 21}}
			check := func(buffer DocumentURI) {
				t.Helper()
				if request == "references" {
					params := ReferenceParams{TextDocument: doc, Position: pos, Context: ReferenceContext{IncludeDeclaration: true}}
					want := []Location{{URI: doc.URI, Range: declRange}, {URI: buffer, Range: bufferRange}}
					if got := h.References(params); !reflect.DeepEqual(got, want) {
						t.Errorf("references = %#v, want %#v", got, want)
					}
				} else {
					params := RenameParams{TextDocument: doc, Position: pos, NewName: "Replacement"}
					want := &WorkspaceEdit{Changes: map[DocumentURI][]TextEdit{
						doc.URI: {{Range: declRange, NewText: params.NewName}},
						buffer:  {{Range: bufferRange, NewText: params.NewName}},
					}}
					if buffer == oldURI {
						want = nil // An unversioned edit could overwrite OtherX.
					}
					if got := h.Rename(params); !reflect.DeepEqual(got, want) {
						t.Errorf("rename = %#v, want %#v", got, want)
					}
				}
			}
			check(oldURI)
			if err := <-moved; err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(fifo); err != nil {
				t.Fatal(err)
			}
			check(newURI)
		})
	}
}

func TestRenameDiscardedWhenUneditedBufferGainsReferenceDuringScan(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edit  bool
		alias bool
	}{
		{name: "edit", edit: true},
		{name: "open"},
		{name: "edit_alias", edit: true, alias: true},
		{name: "open_alias", alias: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if runFIFORequestSubprocess(t) {
				return
			}
			dir := t.TempDir()
			fifo := filepath.Join(dir, "AWait.cls")
			declaration := filepath.Join(dir, "Needle.cls")
			for path, text := range map[string]string{declaration: "class Needle {}", fifo: "class AWait {}"} {
				if err := os.WriteFile(path, []byte(text), 0600); err != nil {
					t.Fatal(err)
				}
			}
			h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{
				{Name: "Needle", File: declaration}, {Name: "AWait", File: fifo},
			}})
			h.snapshot().referenceCandidates("Needle")
			if err := os.Remove(fifo); err != nil {
				t.Fatal(err)
			}
			if err := syscall.Mkfifo(fifo, 0600); err != nil {
				t.Fatal(err)
			}
			otherURI := uriFromPath(filepath.Join(dir, "ZOther.cls"))
			if tc.alias {
				h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: otherURI, Text: "class Other {}"}})
				otherURI = DocumentURI(strings.Replace(string(otherURI), "file://", "file://localhost", 1))
			}
			if tc.edit {
				h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: otherURI, Text: "class Other {}"}})
			}
			// The scanner blocks reading AWait while ZOther gains a reference.
			gained := make(chan error, 1)
			go func() {
				writer, err := os.OpenFile(fifo, os.O_WRONLY, 0)
				if err != nil {
					gained <- err
					return
				}
				const reference = "class Other { Needle value; }"
				if tc.edit {
					_, err = h.applyChange(DidChangeTextDocumentParams{
						TextDocument:   VersionedTextDocumentIdentifier{URI: otherURI, Version: 2},
						ContentChanges: []TextDocumentContentChangeEvent{{Text: reference}},
					})
				} else {
					h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: otherURI, Text: reference}})
				}
				if err == nil {
					_, err = writer.WriteString("class AWait {}")
				}
				closeErr := writer.Close()
				if err == nil {
					err = closeErr
				}
				gained <- err
			}()
			doc := TextDocumentIdentifier{URI: uriFromPath(declaration)}
			params := RenameParams{TextDocument: doc, Position: Position{Character: 6}, NewName: "Replacement"}
			got := h.Rename(params)
			if err := <-gained; err != nil {
				t.Fatal(err)
			}
			if got != nil {
				t.Errorf("rename = %#v, want nil: ZOther gained a reference the edit leaves broken", got)
			}
		})
	}
}

func TestServeCancelledDiskRequestsRetainSlots(t *testing.T) {
	if runFIFORequestSubprocess(t) {
		return
	}
	h := NewHandler(sampleIndex(t))
	c := startServe(t, h)
	dir := t.TempDir()
	var firstWriter *os.File
	for id := 1; id <= maxActiveRequests; id++ {
		path := filepath.Join(dir, strconv.Itoa(id)+".cls")
		if err := syscall.Mkfifo(path, 0600); err != nil {
			t.Fatal(err)
		}
		method := "textDocument/references"
		if id%2 == 0 {
			method = "textDocument/rename"
		}
		c.send(map[string]any{"id": id, "method": method, "params": RenameParams{
			TextDocument: TextDocumentIdentifier{URI: uriFromPath(path)},
			Position:     Position{Character: 6},
			NewName:      "Replacement",
		}})
		// Opening a writer succeeds only after the request starts reading the
		// FIFO. Keep it open so the indexed operation remains blocked at cancel.
		for {
			fd, err := syscall.Open(path, syscall.O_WRONLY|syscall.O_NONBLOCK, 0)
			if err == nil {
				writer := os.NewFile(uintptr(fd), path)
				defer writer.Close()
				if id == 1 {
					firstWriter = writer
				}
				break
			}
			if err != syscall.ENXIO {
				t.Fatal(err)
			}
			time.Sleep(time.Millisecond)
		}
		c.send(map[string]any{"method": "$/cancelRequest", "params": map[string]any{"id": id}})
		reply := c.mustNext(time.Second)
		var rpcErr ResponseError
		if err := json.Unmarshal(reply["error"], &rpcErr); err != nil || rpcErr.Code != errorCodeRequestCancelled {
			t.Fatalf("request %d: want cancelled, got %v", id, reply)
		}
	}
	for i, method := range []string{"textDocument/references", "textDocument/rename"} {
		c.send(map[string]any{"id": maxActiveRequests + 1 + i, "method": method})
		reply := c.mustNext(time.Second)
		var rpcErr ResponseError
		if err := json.Unmarshal(reply["error"], &rpcErr); err != nil || rpcErr.Code != errorCodeServerBusy {
			t.Fatalf("%s: want server busy, got %s", method, reply["error"])
		}
	}
	// Finishing one operation returns its slot even though its response
	// already went out. Leave the other operations blocked through shutdown.
	if err := firstWriter.Close(); err != nil {
		t.Fatal(err)
	}
	for id := maxActiveRequests + 3; ; id++ {
		c.send(map[string]any{"id": id, "method": "workspace/symbol"})
		reply := c.mustNext(time.Second)
		if reply["error"] == nil {
			break
		}
		var rpcErr ResponseError
		if err := json.Unmarshal(reply["error"], &rpcErr); err != nil || rpcErr.Code != errorCodeServerBusy {
			t.Fatalf("workspace/symbol: %s", reply["error"])
		}
		time.Sleep(time.Millisecond)
	}
	c.shutdownAndExit()
	if err := <-c.served; err != nil {
		t.Fatal(err)
	}
}
