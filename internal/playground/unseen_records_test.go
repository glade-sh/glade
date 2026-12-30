package playground

import (
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/storage"
)

// A run does not show the records that another process saved.
func TestResetIsRefusedAfterARunOverUnseenRecords(t *testing.T) {
	for name, body := range map[string]string{
		"does not compile": "this is not Apex",
		"passes":           "System.debug('nothing about records');",
	} {
		t.Run(name, func(t *testing.T) {
			runner, dbPath := runnerBehindAnotherProcess(t)
			if _, err := runner.Run(t.Context(), RunRequest{AnonymousBody: body}); err != nil {
				t.Fatal(err)
			}
			currentOrg(t, runner) // as the page does after a run
			if err := runner.Reset(0); !errors.Is(err, errDatabaseChanged) {
				t.Fatalf("reset = %v, want a refusal", err)
			}
			wantSavedAccounts(t, dbPath, "Own", "Other")
			if err := runner.Reset(0); err != nil {
				t.Fatalf("reset after the refusal: %v", err)
			}
		})
	}
}

func wantSavedAccounts(t *testing.T, dbPath string, want ...string) {
	t.Helper()
	saved, err := storage.LoadSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	names := accountNames(saved)
	for _, name := range want {
		if !names[name] {
			t.Fatalf("saved Accounts = %v, want %v", names, want)
		}
	}
}

func openTestServer(t *testing.T, dbPath string) (*Server, func(method, path, body string) *httptest.ResponseRecorder) {
	t.Helper()
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir(), ID: "default"})
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(ws, ServerOptions{Version: "test", DBPath: dbPath, ShowExamples: true})
	if err := server.runner.readinessError(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.runner.store.close)
	return server, func(method, path, body string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, "/playground/api/"+path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, request)
		return recorder
	}
}

// A result on the earlier org must not stand in for a database that cannot be
// read. A newer Glade can also have raised the version of the database.
func TestPlaygroundReportsADatabaseItCannotLoadAgain(t *testing.T) {
	for name, change := range map[string]string{
		"a broken record": `insert into records(object_name, id, record_json) values('Account', '001000000000999', 'not JSON')`,
		"a newer version": `pragma user_version = 99`,
	} {
		t.Run(name, func(t *testing.T) {
			dbPath := filepath.Join(t.TempDir(), "org.sqlite")
			server, call := openTestServer(t, dbPath)
			const run = `{"anonymousBody":"System.debug([SELECT COUNT() FROM Account]);","useCache":true}`
			for range 2 {
				if response := call(http.MethodPost, "run", run); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"status":"pass"`) {
					t.Fatalf("run = HTTP %d: %s", response.Code, response.Body)
				}
			}
			db, err := sql.Open("sqlite", dbPath)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err := db.Exec(change); err != nil {
				t.Fatal(err)
			}
			for _, request := range [][3]string{
				{http.MethodPost, "run", run}, {http.MethodGet, "database", ""}, {http.MethodPost, "reset", ""},
				{http.MethodPost, "seed", "{}"}, {http.MethodPost, "examples/load", `{"id":"trigger-contact-task"}`},
			} {
				response := call(request[0], request[1], request[2])
				if response.Code < 400 || !strings.Contains(response.Body.String(), "could not be loaded again") {
					t.Errorf("%s = HTTP %d: %.300s", request[1], response.Code, response.Body)
				}
			}
			if _, err := storage.LoadSQLite(dbPath); err == nil {
				t.Error("a fresh start accepts this database")
			}
			_ = server
		})
	}
}

// The files of the workspace outlive an example that is not loaded.
func TestRefusedExampleLoadKeepsTheWorkspace(t *testing.T) {
	const edited = "force-app/main/default/classes/Edited.cls"
	dbPath := filepath.Join(t.TempDir(), "org.sqlite")
	server, call := openTestServer(t, dbPath)
	save := func() {
		t.Helper()
		if _, err := server.workspace.SaveFile(FileSaveRequest{Path: edited, Content: "public class Edited {}"}); err != nil {
			t.Fatal(err)
		}
	}
	save()
	wantEdited := func(want bool) {
		t.Helper()
		if got := server.workspace.FileHash(edited) != ""; got != want {
			t.Fatalf("edited file in the workspace = %t, want %t", got, want)
		}
	}
	wantEdited(true)
	if err := persistAccount(t, openTestRunner(t, dbPath), "Other"); err != nil {
		t.Fatal(err)
	}
	const example = `{"id":"trigger-contact-task"}`
	if response := call(http.MethodPost, "examples/load", example); response.Code != http.StatusConflict {
		t.Fatalf("load over unseen records = HTTP %d: %s", response.Code, response.Body)
	}
	wantEdited(true)

	// The other process saves while the files change, just before the records go.
	source, err := server.readSource("trigger-contact-task")
	if err != nil {
		t.Fatal(err)
	}
	err = server.runner.resetAfter(server.runner.confirmSeen, 0, func() (func() error, error) {
		replacement, err := server.workspace.replaceFiles(source.id, source.files, source.readOnly)
		if err != nil {
			return nil, err
		}
		wantEdited(false)
		return replacement.undo, persistAccount(t, openTestRunner(t, dbPath), "Late")
	})
	if !errors.Is(err, errDatabaseChanged) {
		t.Fatalf("reset after a late save = %v, want a refusal", err)
	}
	wantEdited(true)
	wantSavedAccounts(t, dbPath, "Other", "Late")

	if response := call(http.MethodPost, "examples/load", `{"id":"no such example"}`); response.Code != http.StatusBadRequest {
		t.Fatalf("load of an unknown example = HTTP %d: %s", response.Code, response.Body)
	}
	wantEdited(true)
	wantSavedAccounts(t, dbPath, "Other", "Late")
	if response := call(http.MethodPost, "examples/load", example); response.Code != http.StatusOK {
		t.Fatalf("load after the refusal = HTTP %d: %s", response.Code, response.Body)
	}
	wantEdited(false)
}

// Neither the records nor the files go when the example cannot be written.
func TestFailedExampleLoadKeepsRecordsAndFiles(t *testing.T) {
	const edited = "force-app/main/default/classes/Edited.cls"
	dbPath := filepath.Join(t.TempDir(), "org.sqlite")
	server, call := openTestServer(t, dbPath)
	if err := persistAccount(t, server.runner, "Mine"); err != nil {
		t.Fatal(err)
	}
	if _, err := server.workspace.SaveFile(FileSaveRequest{Path: edited, Content: "public class Edited {}"}); err != nil {
		t.Fatal(err)
	}
	before, err := server.workspace.Metadata()
	if err != nil {
		t.Fatal(err)
	}
	fail := map[string]func(t *testing.T) func(){
		// A program holds a database in the workspace open.
		"file in use": func(t *testing.T) func() {
			path := filepath.Join(server.workspace.Root, "held.sqlite")
			held, err := storage.OpenSQLite(path)
			if err != nil {
				t.Fatal(err)
			}
			return func() {
				_ = held.Close()
				_ = os.Remove(path)
			}
		},
		"workspace is read-only": func(t *testing.T) func() {
			if runtime.GOOS == "windows" || os.Geteuid() == 0 {
				t.Skip("needs directory permissions")
			}
			if err := os.Chmod(server.workspace.Root, 0o500); err != nil {
				t.Fatal(err)
			}
			return func() { _ = os.Chmod(server.workspace.Root, 0o755) }
		},
	}
	for name, prepare := range fail {
		t.Run(name, func(t *testing.T) {
			restore := prepare(t)
			response := call(http.MethodPost, "examples/load", `{"id":"trigger-contact-task"}`)
			restore()
			if response.Code < 400 {
				t.Fatalf("load = HTTP %d: %.200s", response.Code, response.Body)
			}
			wantSavedAccounts(t, dbPath, "Mine")
			after, err := server.workspace.Metadata()
			if err != nil || !reflect.DeepEqual(after.Files, before.Files) || after.ExampleID != before.ExampleID {
				t.Fatalf("workspace after the failed load: %v, %v, want %v", after.Files, err, before.Files)
			}
			left, err := filepath.Glob(filepath.Join(filepath.Dir(server.workspace.Root), ".glade-load-*"))
			if err != nil || len(left) != 0 {
				t.Fatalf("left behind: %v, %v", left, err)
			}
		})
	}
}

// A stored result belongs to the run that made it. A later run that failed on
// other records must not bring it back.
func TestFailedRunDoesNotReviveAnEarlierResult(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "org.sqlite")
	runner := openTestRunner(t, dbPath)
	if err := persistAccount(t, runner, "One"); err != nil {
		t.Fatal(err)
	}
	request := RunRequest{AnonymousBody: "System.assertEquals(1, [SELECT COUNT() FROM Account]);", UseCache: true}
	run := func(want RunStatus, hit bool) {
		t.Helper()
		result, err := runner.Run(t.Context(), request)
		if err != nil || result.Status != want || result.CacheHit != hit {
			t.Fatalf("run = %s, cached %t, %v, want %s, cached %t", result.Status, result.CacheHit, err, want, hit)
		}
	}
	run(RunStatusPass, false)
	run(RunStatusPass, true)
	if err := openTestRunner(t, dbPath).Reset(0); err != nil {
		t.Fatal(err)
	}
	run(RunStatusRuntimeError, false)
	run(RunStatusRuntimeError, false)
}

// A page that opens loads its first example by itself. The user has not asked
// to delete anything, so that never deletes records, whoever saved them.
func TestOpeningThePageKeepsRecords(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "org.sqlite")
	const automatic = `,"automatic":true`
	var call func(method, path, body string) *httptest.ResponseRecorder
	load := func(extra string, want int) {
		t.Helper()
		if response := call(http.MethodPost, "examples/load", `{"id":"trigger-contact-task"`+extra+`}`); response.Code != want {
			t.Fatalf("load%s = HTTP %d, want %d: %.300s", extra, response.Code, want, response.Body)
		}
	}
	restart := func() *Server {
		t.Helper()
		server, next := openTestServer(t, dbPath)
		call = next
		return server
	}
	restart()
	load(automatic, http.StatusOK)
	load(automatic, http.StatusOK)

	// Saved while the playground runs.
	if err := persistAccount(t, openTestRunner(t, dbPath), "Other"); err != nil {
		t.Fatal(err)
	}
	load(automatic, http.StatusConflict)
	load(automatic, http.StatusConflict)
	wantSavedAccounts(t, dbPath, "Other")
	load("", http.StatusOK) // The page has said what this deletes.

	// Saved by the user, on this page.
	server := restart()
	load(automatic, http.StatusOK)
	if err := persistAccount(t, server.runner, "Mine"); err != nil {
		t.Fatal(err)
	}
	load(automatic, http.StatusConflict)
	wantSavedAccounts(t, dbPath, "Mine")
	load("", http.StatusOK)

	// A run that saves no record leaves nothing to keep.
	if result, err := server.runner.Run(t.Context(), RunRequest{AnonymousBody: "System.debug(1);", Mode: RunModePersist}); err != nil || result.Status != RunStatusPass {
		t.Fatalf("run: %#v, %v", result, err)
	}
	load(automatic, http.StatusOK)
	restart()
	load(automatic, http.StatusOK)
}

func TestOpeningThePageKeepsRecordsSavedWhileStopped(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "org.sqlite")
	if err := persistAccount(t, openTestRunner(t, dbPath), "While stopped"); err != nil {
		t.Fatal(err)
	}
	_, call := openTestServer(t, dbPath)
	response := call(http.MethodPost, "examples/load", `{"id":"trigger-contact-task","automatic":true}`)
	wantSavedAccounts(t, dbPath, "While stopped")
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "holds records") {
		t.Fatalf("load as the page opens = HTTP %d: %.300s", response.Code, response.Body)
	}
	if response := call(http.MethodPost, "examples/load", `{"id":"trigger-contact-task"}`); response.Code != http.StatusOK {
		t.Fatalf("load that the user asked for = HTTP %d: %.300s", response.Code, response.Body)
	}
}
