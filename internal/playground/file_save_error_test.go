package playground

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileSaveFilesystemErrorResponse(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	secret := "fixture-save-" + "credential"
	t.Setenv("SF_SESSION_ID", secret)
	blocker := filepath.Join(home, secret)
	writePlaygroundTestFile(t, blocker, "")
	ws := &Workspace{Root: filepath.Join(blocker, "project")}
	for _, tc := range []struct {
		name   string
		public bool
		status int
	}{
		{"project write", false, http.StatusBadRequest},
		{"public quota check", true, http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := &Server{workspace: ws, public: tc.public}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPut, "/playground/api/files", strings.NewReader(`{"path":"hello.apex","content":"System.debug(1);"}`))
			handler.serveHTTP(rec, req, nil)
			var out struct{ Error string }
			if rec.Code != tc.status || json.Unmarshal(rec.Body.Bytes(), &out) != nil || out.Error == "" {
				t.Fatal("expected a file-save JSON error")
			}
			if strings.Contains(out.Error, home) || strings.Contains(out.Error, secret) {
				t.Fatal("file-save error exposed the server's workspace path")
			}
		})
	}
	t.Run("relative filesystem error", func(t *testing.T) {
		handler := &Server{workspace: &Workspace{Root: home}}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/playground/api/files", strings.NewReader(`{"path":"`+secret+`/hello.apex"}`))
		handler.serveHTTP(rec, req, nil)
		var out struct{ Error string }
		if rec.Code != http.StatusBadRequest || json.Unmarshal(rec.Body.Bytes(), &out) != nil {
			t.Fatal("expected a file-save error for a non-directory ancestor")
		}
		if strings.Contains(out.Error, secret) || !strings.Contains(out.Error, "[REDACTED]") {
			t.Fatal("relative filesystem error did not mask the known credential")
		}
	})
}

func TestWorkspaceReadAndDeleteFilesystemErrorResponse(t *testing.T) {
	root := t.TempDir()
	secret := "fixture-workspace-" + "credential"
	t.Setenv("SF_SESSION_ID", secret)
	blocker := filepath.Join(root, secret)
	writePlaygroundTestFile(t, blocker, "")
	ws := &Workspace{Root: filepath.Join(blocker, "workspace")}
	handler := &Server{workspace: ws}
	// Keep the OS operation and cause, which vary by platform.
	var pathErr *os.PathError
	if !errors.As(os.MkdirAll(ws.Root, 0o750), &pathErr) {
		t.Fatal("expected workspace directory failure")
	}
	want := pathErr.Op + ": " + pathErr.Err.Error()
	for _, tc := range []struct {
		method, route string
		status        int
	}{
		{http.MethodGet, "/playground/api/workspace", http.StatusInternalServerError},
		{http.MethodDelete, "/playground/api/files?path=example.apex", http.StatusBadRequest},
		{http.MethodPost, "/playground/api/seed", http.StatusBadRequest},
	} {
		t.Run(tc.method+" "+tc.route, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.route, nil))
			var out struct{ Error string }
			if rec.Code != tc.status || json.Unmarshal(rec.Body.Bytes(), &out) != nil {
				t.Fatal("expected workspace API JSON error")
			}
			if out.Error != want || strings.Contains(out.Error, root) || strings.Contains(out.Error, secret) {
				t.Fatal("workspace response did not preserve the filesystem cause safely")
			}
		})
	}
}

func TestPlaygroundProjectConfigurationDiagnostics(t *testing.T) {
	_, missingErr := os.Stat(filepath.Join(t.TempDir(), "missing"))
	for _, tc := range []struct {
		name, file, contents string
		want                 []string
	}{
		{"source API version", "sfdx-project.json", `{"sourceApiVersion":"67.bad"}`, []string{`unsupported source API version "67.bad"`, "expected a whole version no later than"}},
		{"metadata file", "glade.yml", "project:\n  extraMetadataDirs: [., glade.yml]\n", []string{"project.extraMetadataDirs:", "entry 2", "not a directory"}},
		{"missing metadata directory", "glade.yml", "project:\n  extraMetadataDirs: [., missing]\n", []string{"project.extraMetadataDirs:", "entry 2", errors.Unwrap(missingErr).Error()}},
		{"unreadable metadata directory", "glade.yml", "project:\n  extraMetadataDirs: [., ../unreadable]\n", []string{"project.extraMetadataDirs:", "entry 2", os.ErrPermission.Error()}},
		{"malformed YAML", "glade.yml", "project:\n  invalid line\n", []string{"glade.yml:2: expected key: value"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir(), ID: "default"})
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "unreadable metadata directory" {
				dir := filepath.Join(ws.ProjectRoot, "..", "unreadable")
				if err := os.Mkdir(dir, 0); err != nil {
					t.Fatal(err)
				}
				if _, err := os.ReadDir(dir); err == nil {
					t.Skip("host permits reading a mode-000 directory")
				}
			}
			writePlaygroundTestFile(t, filepath.Join(ws.ProjectRoot, tc.file), tc.contents)
			runner := NewRunner(ws, RunnerOptions{Version: "test"})
			result, err := runner.Run(t.Context(), RunRequest{AnonymousBody: "System.debug(1);", Mode: RunModeScratch})
			if err != nil {
				t.Fatal(err)
			}
			if result.Status != RunStatusCompileError || len(result.Diagnostics) != 1 {
				t.Fatalf("status %s, diagnostics %v", result.Status, result.Diagnostics)
			}
			if strings.Contains(result.Diagnostics[0].Message, filepath.Dir(ws.ProjectRoot)) {
				t.Error("project configuration diagnostic exposed the workspace path")
			}
			for _, want := range tc.want {
				if !strings.Contains(result.Diagnostics[0].Message, want) {
					t.Errorf("diagnostic %q lacks %q", result.Diagnostics[0].Message, want)
				}
			}
		})
	}
}
