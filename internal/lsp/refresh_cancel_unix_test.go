//go:build darwin || linux

package lsp

import (
	"context"
	"errors"
	"io"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/typesys"
	"golang.org/x/sys/unix"
)

func TestServeCancelDuringDiskParseReconciliation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Broken.cls")
	if err := unix.Mkfifo(path, 0600); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(typesys.Index{})
	h.diskParse = map[string]ParseDiagnosticsError{path: {Path: path}}
	h.SetRefresher(func(context.Context, RefreshRequest) (Base, error) {
		return Base{}, nil
	})

	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- ServeContext(ctx, server, io.Discard, h) }()
	if err := WriteMessage(client, Notification{JSONRPC: jsonRPCVersion, Method: "textDocument/didSave", Params: DidSaveTextDocumentParams{
		TextDocument: TextDocumentIdentifier{URI: uriFromPath(filepath.Join(dir, "Other.cls"))},
	}}); err != nil {
		t.Fatal(err)
	}

	// A writer can open only when the refresh worker has reached the FIFO.
	deadline := time.Now().Add(2 * time.Second)
	for {
		writer, err := unix.Open(path, unix.O_WRONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
		if err == nil {
			defer unix.Close(writer)
			break
		}
		if err != unix.ENXIO || time.Now().After(deadline) {
			t.Fatalf("waiting for refresh to retry the disk parse: %v", err)
		}
		time.Sleep(time.Millisecond)
	}

	if h.docMu.TryLock() {
		h.docMu.Unlock()
	} else {
		t.Error("refresh held the document lock while reading from disk")
	}
	cancel()
	select {
	case err := <-served:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("ServeContext returned %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ServeContext did not return while disk reconciliation was blocked")
	}
}
