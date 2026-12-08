package lsp

import (
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestFileURINativePathRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Apex #1.cls")
	absPath, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	slashPath := filepath.ToSlash(absPath)
	if !strings.HasPrefix(slashPath, "/") {
		slashPath = "/" + slashPath
	}
	want := DocumentURI((&url.URL{Scheme: "file", Path: slashPath}).String())
	if got := uriFromPath(path); got != want {
		t.Errorf("uriFromPath(%q) = %q, want %q", path, got, want)
	}
	if got := pathFromURI(want); got != absPath {
		t.Errorf("pathFromURI(%q) = %q, want %q", want, got, absPath)
	}
}

func TestRemoteFileURIDoesNotReadLocalDrive(t *testing.T) {
	if runtime.GOOS != "windows" {
		// Without drive volumes, a drive-style remote URI keeps its rooted
		// path and never resolves to a relative "C:" directory in the
		// working directory.
		t.Chdir(t.TempDir())
		const localText = "LocalOnly"
		if err := os.Mkdir("C:", 0700); err != nil {
			t.Fatal(err)
		}
		local := filepath.Join("C:", "Foo.cls")
		if err := os.WriteFile(local, []byte(localText), 0600); err != nil {
			t.Fatal(err)
		}
		handler := NewHandler(typesys.Index{})
		t.Cleanup(func() { handler.Shutdown() })
		request := handler.snapshot()
		if got := request.wordAt(DocumentURI(local), Position{Character: 2}); got != localText {
			t.Fatalf("local path read %q, want %q", got, localText)
		}
		remote := DocumentURI("file://remote.example/C:/Foo.cls")
		if got := pathFromURI(remote); got != filepath.FromSlash("/C:/Foo.cls") {
			t.Fatalf("pathFromURI(%q) = %q, want rooted /C:/Foo.cls", remote, got)
		}
		if got := request.wordAt(remote, Position{Character: 2}); got != "" {
			t.Fatalf("remote file URI read local text %q", got)
		}
		return
	}
	path := filepath.Join(t.TempDir(), "Foo.cls")
	const localText = "LocalOnly"
	if err := os.WriteFile(path, []byte(localText), 0600); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(typesys.Index{})
	t.Cleanup(func() { handler.Shutdown() })

	request := handler.snapshot()
	if got := request.wordAt(DocumentURI(path), Position{Character: 2}); got != localText {
		t.Fatalf("local path read %q, want %q", got, localText)
	}
	remote := url.URL{Scheme: "file", Host: "remote.example", Path: "/" + filepath.ToSlash(path)}
	if got := request.wordAt(DocumentURI(remote.String()), Position{Character: 2}); got != "" {
		t.Fatalf("remote file URI read local text %q", got)
	}
}

func TestDriveRelativeFileURIDoesNotReadWorkingDirectory(t *testing.T) {
	if runtime.GOOS != "windows" {
		// Without drive volumes, a drive-relative URI path stays rooted and
		// never reads a same-named "C:" file from the working directory.
		t.Chdir(t.TempDir())
		const filename = "C:Relative.cls"
		const localText = "LocalOnly"
		if err := os.WriteFile(filename, []byte(localText), 0600); err != nil {
			t.Fatal(err)
		}
		handler := NewHandler(typesys.Index{})
		t.Cleanup(func() { handler.Shutdown() })
		request := handler.snapshot()
		pos := Position{Character: 2}
		if got := request.wordAt(DocumentURI(filename), pos); got != localText {
			t.Fatalf("working-directory path read %q, want %q", got, localText)
		}
		uri := DocumentURI("file:///" + filename)
		if got := pathFromURI(uri); got != "/"+filename {
			t.Fatalf("pathFromURI(%q) = %q, want rooted /%s", uri, got, filename)
		}
		if got := request.wordAt(uri, pos); got != "" {
			t.Fatalf("%q read working-directory text %q", uri, got)
		}
		return
	}
	dir, err := filepath.Abs(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	const filename = "Relative.cls"
	const localText = "LocalOnly"
	if err := os.WriteFile(filename, []byte(localText), 0600); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(typesys.Index{})
	t.Cleanup(func() { handler.Shutdown() })

	request := handler.snapshot()
	pos := Position{Character: 2}
	if got := request.wordAt(DocumentURI(filename), pos); got != localText {
		t.Fatalf("working-directory path read %q, want %q", got, localText)
	}
	uri := DocumentURI("file:///" + filepath.VolumeName(dir) + filename)
	if got := request.wordAt(uri, pos); got != "" {
		t.Fatalf("%q read working-directory text %q", uri, got)
	}
}

func TestPublishDiagnosticsPreservesSingleLetterURIScheme(t *testing.T) {
	for _, uri := range []DocumentURI{"x://workspace/Virtual.cls", "x:/workspace/Virtual.cls", "x:Virtual.cls"} {
		handler := &Handler{}
		notifications := handler.PublishDiagnostics([]diagnostic.Diagnostic{{File: string(uri), Message: "example"}})
		if len(notifications) != 1 {
			t.Fatalf("%q produced %d diagnostics notifications, want 1", uri, len(notifications))
		}
		params := notifications[0].Params.(PublishDiagnosticsParams)
		if params.URI != uri {
			t.Errorf("diagnostics for %q published at %q", uri, params.URI)
		}
	}
}

func TestPublishDiagnosticsPreservesPathWhenWorkingDirectoryIsDeleted(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires removing the current working directory")
	}
	outsidePath := filepath.Join(t.TempDir(), "Unrelated.cls")
	if err := os.WriteFile(outsidePath, []byte("class Unrelated {}"), 0600); err != nil {
		t.Fatal(err)
	}
	path := strings.TrimPrefix(outsidePath, "/")

	cwd := t.TempDir()
	t.Chdir(cwd)
	if err := os.Remove(cwd); err != nil {
		t.Fatal(err)
	}
	if _, err := filepath.Abs(path); err == nil {
		t.Fatal("expected absolute path resolution to fail in the deleted working directory")
	}

	handler := &Handler{}
	notifications := handler.PublishDiagnostics([]diagnostic.Diagnostic{{File: path, Message: "example"}})
	if len(notifications) != 1 {
		t.Fatalf("produced %d diagnostics notifications, want 1", len(notifications))
	}
	params := notifications[0].Params.(PublishDiagnosticsParams)
	want := DocumentURI((&url.URL{Scheme: "file", Path: path}).String())
	if params.URI != want {
		t.Errorf("diagnostics published at %q, want %q", params.URI, want)
	}
}
