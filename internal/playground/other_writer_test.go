package playground

import (
	"bytes"
	"database/sql"
	"errors"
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
	if err := openTestRunner(t, dbPath).Reset(0); err != nil {
		t.Fatal(err)
	}
	result, err := runner.Run(t.Context(), request)
	if err != nil || result.Status != RunStatusPass {
		t.Fatalf("the same run after a reset by another process: %#v, %v", result, err)
	}
	if got := len(runner.Org().Objects["Account"].Records); got != 1 {
		t.Fatalf("Accounts after the reset and one run = %d, want 1", got)
	}
}

func currentOrg(t *testing.T, runner *Runner) storage.OrgState {
	t.Helper()
	org, _, err := runner.CurrentOrg()
	if err != nil {
		t.Fatal(err)
	}
	return org
}

func accountNames(org storage.OrgState) map[string]bool {
	names := make(map[string]bool)
	for _, record := range org.Objects["Account"].Records {
		names[record.Fields["Name"].String] = true
	}
	return names
}

// A save replaces the whole database, so the playground first loads what
// another process has saved.
func TestRunnerKeepsRecordsOfAnotherProcess(t *testing.T) {
	const seed = `{"version":"glade.storage.v1","objects":[{"name":"Account","records":[{"fields":{"Name":{"kind":"string","string":"Mine"}}}]}]}`
	for name, write := range map[string]func(*testing.T, *Runner) error{
		"run":  func(t *testing.T, runner *Runner) error { return persistAccount(t, runner, "Mine") },
		"seed": func(_ *testing.T, runner *Runner) error { return runner.Seed(strings.NewReader(seed)) },
	} {
		t.Run(name, func(t *testing.T) {
			runner, dbPath := runnerBehindAnotherProcess(t)
			if err := write(t, runner); err != nil {
				t.Fatal(err)
			}
			saved, err := storage.LoadSQLite(dbPath)
			if err != nil {
				t.Fatal(err)
			}
			for _, names := range []map[string]bool{accountNames(saved), accountNames(currentOrg(t, runner))} {
				if !names["Own"] || !names["Other"] || !names["Mine"] {
					t.Fatalf("Accounts = %v, want Own, Other and Mine", names)
				}
			}
		})
	}
}

func runnerBehindAnotherProcess(t *testing.T) (*Runner, string) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "org.sqlite")
	runner := openTestRunner(t, dbPath)
	if err := persistAccount(t, runner, "Own"); err != nil {
		t.Fatal(err)
	}
	if err := persistAccount(t, openTestRunner(t, dbPath), "Other"); err != nil {
		t.Fatal(err)
	}
	return runner, dbPath
}

func TestRunnerRefusesToResetRecordsNotYetSeen(t *testing.T) {
	runner, dbPath := runnerBehindAnotherProcess(t)
	if err := runner.Reset(0); !errors.Is(err, errDatabaseChanged) {
		t.Fatalf("reset after another process = %v, want a refusal", err)
	}
	saved, err := storage.LoadSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if names := accountNames(saved); !names["Own"] || !names["Other"] {
		t.Fatalf("saved Accounts = %v, want Own and Other", names)
	}
	if err := runner.Reset(0); err != nil {
		t.Fatal(err)
	}
}

// The page loads the database after each run. Only the revision that it names
// in the reset was on the screen.
func TestRunnerResetsRecordsThatWereSeen(t *testing.T) {
	runner, _ := runnerBehindAnotherProcess(t)
	org, seen, err := runner.CurrentOrg()
	if err != nil || seen == 0 || !accountNames(org)["Other"] {
		t.Fatalf("Accounts at %d = %v, %v, want Other among them", seen, accountNames(org), err)
	}
	if err := runner.Reset(seen - 1); !errors.Is(err, errDatabaseChanged) {
		t.Fatalf("reset after an earlier view = %v, want a refusal", err)
	}
	runner, _ = runnerBehindAnotherProcess(t)
	if _, seen, err = runner.CurrentOrg(); err != nil {
		t.Fatal(err)
	}
	if err := runner.Reset(seen); err != nil {
		t.Fatal(err)
	}
}

// Another process can also save while a run is under way.
func TestRunnerRefusesASaveOvertakenWhileItRan(t *testing.T) {
	runner, dbPath := runnerBehindAnotherProcess(t)
	runner.store.mu.Lock()
	err := runner.store.save(runner.store.org.Clone())
	names := accountNames(runner.store.org)
	runner.store.mu.Unlock()
	if !errors.Is(err, storage.ErrSQLiteSnapshotStale) || !strings.Contains(err.Error(), "try again") {
		t.Fatalf("overtaken save = %v, want a refusal", err)
	}
	if !names["Own"] || !names["Other"] {
		t.Fatalf("Accounts after the refusal = %v, want the saved ones", names)
	}
	if err := persistAccount(t, runner, "Mine"); err != nil {
		t.Fatal(err)
	}
	saved, err := storage.LoadSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if names := accountNames(saved); !names["Own"] || !names["Other"] || !names["Mine"] {
		t.Fatalf("saved Accounts = %v", names)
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
