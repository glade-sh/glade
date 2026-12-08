package playground

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
)

// A successful persist must be identical after reopening, independently of a
// later compile failure or the result cache.
func TestRunnerPersistedOrgRoundTrips(t *testing.T) {
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	for _, body := range []string{"insert new Account(Name = 'one');", "insert new Account(Name = 'two'); insert new Account(Name = 'three');"} {
		t.Run(body, func(t *testing.T) {
			root := t.TempDir()
			ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: root, ID: "default"})
			if err != nil {
				t.Fatal(err)
			}
			opts := RunnerOptions{Version: "test", DBPath: filepath.Join(root, "org.sqlite")}
			runner := NewRunner(ws, opts)
			result, err := runner.Run(t.Context(), RunRequest{AnonymousBody: body, Mode: RunModePersist, LimitMode: "permissive"})
			if err != nil || result.Status != RunStatusPass {
				t.Fatalf("run: %#v, %v", result, err)
			}
			before := runner.Org()
			after := NewRunner(ws, opts).Org()
			if !samePlaygroundOrg(t, before, after) {
				for name, obj := range before.Objects {
					a, _ := json.Marshal(obj)
					b, _ := json.Marshal(after.Objects[name])
					if string(a) != string(b) {
						t.Errorf("object %s differs after reopen\nbefore: %s\nafter: %s", name, a, b)
					}
				}
				t.Fatal("persisted org differs after reopen")
			}
		})
	}
}

func TestRunnerPreservesDatabaseOnLoadError(t *testing.T) {
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	root := t.TempDir()
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: root, ID: "default"})
	if err != nil {
		t.Fatal(err)
	}
	opts := RunnerOptions{Version: "test", DBPath: filepath.Join(root, "org.sqlite")}
	runner := NewRunner(ws, opts)

	db, err := sql.Open("sqlite", opts.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var hasAccount bool
	if err := db.QueryRow(`select exists(select 1 from object_definitions where name = 'Account')`).Scan(&hasAccount); err != nil {
		t.Fatalf("read first-run baseline: %v", err)
	}
	if !hasAccount {
		t.Fatal("first run did not save the Account definition")
	}
	result, err := runner.Run(t.Context(), RunRequest{
		AnonymousBody: "insert new Account(Name = 'Saved Account');",
		Mode:          RunModePersist,
	})
	if err != nil || result.Status != RunStatusPass {
		t.Fatalf("save account: %#v, %v", result, err)
	}
	// Older v1 databases have no record lookup index.
	if _, err := db.Exec(`drop index records_by_id_prefix; delete from schema_migrations where version = 2`); err != nil {
		t.Fatal(err)
	}
	// The database still opens and contains the saved Account, but Load cannot decode its metadata.
	if _, err := db.Exec(`insert or replace into org_meta(key, value) values ('glade.org.metadata', '{')`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(opts.DBPath)
	if err != nil {
		t.Fatal(err)
	}

	server := NewServer(ws, ServerOptions{Version: opts.Version, DBPath: opts.DBPath, ShowExamples: true})
	_, err = server.runner.Run(t.Context(), RunRequest{AnonymousBody: "System.debug('probe');"})
	if err == nil || !strings.Contains(err.Error(), "decode org metadata") {
		t.Errorf("Run() error = %v, want SQLite metadata decode error", err)
	}
	t.Run("load example", func(t *testing.T) {
		const edited = "System.debug('my saved work');"
		path := filepath.Join(ws.Root, "anonymous.apex")
		if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/playground/api/examples/load", strings.NewReader(`{"id":"trigger-contact-task"}`))
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "decode org metadata") {
			t.Errorf("load example status = %d, want 500 with metadata decode error", rec.Code)
		}
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(body) != edited {
			t.Error("loading the example replaced the edited anonymous.apex")
		}
	})
	t.Run("database snapshot", func(t *testing.T) {
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/playground/api/database", nil))
		if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "decode org metadata") {
			t.Errorf("database status = %d, want 500 with metadata decode error", rec.Code)
		}
	})
	after, err := os.ReadFile(opts.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("runner changed the saved database after a load error")
	}
}
