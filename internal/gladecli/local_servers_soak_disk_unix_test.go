//go:build darwin || linux

package gladecli

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/lsp"
	"golang.org/x/sys/unix"
)

func soakShutdownWaitingForDisk(t *testing.T) {
	root := t.TempDir()
	writeTestProject(t, root)
	path := filepath.Join(root, "force-app/main/classes/Draft.cls")
	const clean = "public class Draft {}"
	writeTestFile(t, path, clean)
	loader, err := newLSPProjectLoader(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := lsp.NewPendingHandler()
	handler.SetRefresher(loader.refresh)
	handler.SetBase(loader.base())
	editor := startSoakEditor(t, handler)
	uri := lsp.DocumentURI((&url.URL{Scheme: "file", Path: path}).String())

	// Record a disk parse failure through the refresh path while the file
	// is still readable, then block the close diagnostic's recheck.
	writeTestFile(t, path, "public class Draft {")
	if err := editor.send("workspace/didChangeWatchedFiles", lsp.DidChangeWatchedFilesParams{
		Changes: []lsp.FileEvent{{URI: uri, Type: 2}},
	}, 0); err != nil {
		t.Fatal(err)
	}
	diagnostics, err := editor.readDiagnostics(uri)
	if err != nil {
		t.Fatal(err)
	}
	if len(diagnostics) == 0 {
		t.Fatal("expected diagnostics for the broken saved file")
	}
	if err := editor.openDocument(uri, clean); err != nil {
		t.Fatal(err)
	}
	if err := editor.diagnostics(uri); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mkfifo(path, 0600); err != nil {
		t.Fatal(err)
	}
	if err := editor.closeDocument(uri); err != nil {
		t.Fatal(err)
	}

	// The writer opens only after a reader starts. Keep it open through
	// shutdown so the diagnostics read cannot complete before cancellation.
	for deadline := time.Now().Add(5 * time.Second); ; {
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
	if err := editor.shutdown(); err != nil {
		t.Fatal(err)
	}
}
