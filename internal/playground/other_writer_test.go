package playground

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/storage"
)

func openTestRunner(t *testing.T, dbPath string) *Runner {
	t.Helper()
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir(), ID: "default"})
	if err != nil {
		t.Fatal(err)
	}
	runner := NewRunner(ws, RunnerOptions{Version: "test", DBPath: dbPath})
	if err := runner.readinessError(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runner.store.close)
	return runner
}

func persistAccount(t *testing.T, runner *Runner, name string) error {
	t.Helper()
	result, err := runner.Run(t.Context(), RunRequest{AnonymousBody: "insert new Account(Name = '" + name + "');", Mode: RunModePersist})
	if err == nil && result.Status != RunStatusPass {
		t.Fatalf("run: %#v", result)
	}
	return err
}

// The browser asks for a cached result on every run.
func TestRunnerRepeatsAPersistRun(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "org.sqlite")
	runner := openTestRunner(t, dbPath)
	request := RunRequest{AnonymousBody: "insert new Account(Name = 'Repeated');", Mode: RunModePersist, UseCache: true}
	for range 2 {
		result, err := runner.Run(t.Context(), request)
		if err != nil || result.Status != RunStatusPass || result.CacheHit {
			t.Fatalf("run: %#v, %v", result, err)
		}
	}
	if got := len(runner.Org().Objects["Account"].Records); got != 2 {
		t.Fatalf("Accounts after two runs = %d, want 2", got)
	}
	if err := openTestRunner(t, dbPath).Reset(); err != nil {
		t.Fatal(err)
	}
	if result, err := runner.Run(t.Context(), request); err == nil || !strings.Contains(err.Error(), "Restart the playground") {
		t.Fatalf("the same run after a reset by another process = %#v, %v, want a refusal", result, err)
	}
}

func accountNames(org storage.OrgState) map[string]bool {
	names := make(map[string]bool)
	for _, record := range org.Objects["Account"].Records {
		names[record.Fields["Name"].String] = true
	}
	return names
}

// A save replaces the whole database, so it must not follow another process.
func TestRunnerKeepsRecordsOfAnotherProcess(t *testing.T) {
	const seed = `{"version":"glade.storage.v1","objects":[{"name":"Account","records":[{"fields":{"Name":{"kind":"string","string":"Rejected"}}}]}]}`
	for name, write := range map[string]func(*testing.T, *Runner) error{
		"run":   func(t *testing.T, runner *Runner) error { return persistAccount(t, runner, "Rejected") },
		"seed":  func(_ *testing.T, runner *Runner) error { return runner.Seed(strings.NewReader(seed)) },
		"reset": func(_ *testing.T, runner *Runner) error { return runner.Reset() },
	} {
		t.Run(name, func(t *testing.T) {
			dbPath := filepath.Join(t.TempDir(), "org.sqlite")
			runner := openTestRunner(t, dbPath)
			if err := persistAccount(t, runner, "Own"); err != nil {
				t.Fatal(err)
			}
			if err := persistAccount(t, openTestRunner(t, dbPath), "Other"); err != nil {
				t.Fatal(err)
			}
			err := write(t, runner)
			if err == nil || !strings.Contains(err.Error(), "Restart the playground") {
				t.Errorf("write after another process = %v, want a refusal", err)
			}
			if names := accountNames(runner.CurrentOrg()); names["Rejected"] || !names["Own"] {
				t.Errorf("the playground shows %v after the refusal", names)
			}
			saved, err := storage.LoadSQLite(dbPath)
			if err != nil {
				t.Fatal(err)
			}
			if names := accountNames(saved); !names["Own"] || !names["Other"] || names["Rejected"] {
				t.Fatalf("saved Accounts = %v, want Own and Other", names)
			}
			if err := persistAccount(t, openTestRunner(t, dbPath), "After the restart"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A database of an old release has no feature profile. The first save adds it.
func TestRunnerSavesADatabaseWithoutFeatures(t *testing.T) {
	for name, change := range map[string]string{
		"missing": `delete from org_meta where key = 'glade.org.features'`,
		"null":    `insert or replace into org_meta(key, value) values('glade.org.features', 'null')`,
	} {
		t.Run(name, func(t *testing.T) {
			dbPath := filepath.Join(t.TempDir(), "org.sqlite")
			openTestRunner(t, dbPath).store.close()
			db, err := sql.Open("sqlite", dbPath)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(change); err != nil {
				t.Fatal(err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			runner := openTestRunner(t, dbPath)
			for _, account := range []string{"First", "Second"} {
				if err := persistAccount(t, runner, account); err != nil {
					t.Fatal(err)
				}
			}
			saved, err := storage.LoadSQLite(dbPath)
			if err != nil {
				t.Fatal(err)
			}
			if names := accountNames(saved); !names["First"] || !names["Second"] {
				t.Fatalf("saved Accounts = %v", names)
			}
		})
	}
}

// Opening and scratch runs must not rewrite a database of an old release: the
// changes that a save makes to it can drop columns that Glade does not know.
func TestRunnerLeavesAnOldDatabaseAloneUntilTheFirstSave(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "org.sqlite")
	first := openTestRunner(t, dbPath)
	if err := persistAccount(t, first, "Saved"); err != nil {
		t.Fatal(err)
	}
	first.store.close()
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`drop index records_by_id_prefix`,
		`delete from schema_migrations where version = 2`,
		`insert into object_definitions(name, definition_json) values('businesslicenseapplication', '{"apiName":"businesslicenseapplication"}')`,
		`alter table records add column custom_note text`,
		`update records set custom_note = 'mine'`,
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	runner := openTestRunner(t, dbPath)
	result, err := runner.Run(t.Context(), RunRequest{AnonymousBody: "insert new Account(Name = 'Scratch');", Mode: RunModeScratch})
	if err != nil || result.Status != RunStatusPass {
		t.Fatalf("scratch run: %#v, %v", result, err)
	}
	after, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("opening the playground changed the database")
	}
	if err := persistAccount(t, runner, "First save"); err != nil {
		t.Fatal(err)
	}
}
