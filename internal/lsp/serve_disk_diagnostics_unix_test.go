//go:build darwin || linux

package lsp

import (
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestServeShutdownReleasesDiagnosticsWaitingForDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Draft.cls")
	if err := unix.Mkfifo(path, 0600); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(sampleIndex(t))
	handler.diskParse = map[string]ParseDiagnosticsError{path: {Path: path}}
	c := startServe(t, handler)
	c.send(map[string]any{"method": "textDocument/didClose", "params": DidCloseTextDocumentParams{
		TextDocument: TextDocumentIdentifier{URI: uriFromPath(path)},
	}})

	// The writer can open only once the diagnostics job is opening the
	// reader. Holding it open without writing keeps the read pending.
	deadline := time.Now().Add(2 * time.Second)
	for {
		writer, err := unix.Open(path, unix.O_WRONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
		if err == nil {
			defer unix.Close(writer)
			break
		}
		if err != unix.ENXIO {
			t.Fatal(err)
		}
		if time.Now().After(deadline) {
			t.Fatal("diagnostics did not start reading the closed file")
		}
		time.Sleep(time.Millisecond)
	}

	c.shutdownAndExit()
	select {
	case err := <-c.served:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve did not return while the closed file read was pending")
	}
}
