package gladecli

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/dap"
	"github.com/glade-sh/glade/internal/storage"
)

func TestDryRunDiscardsApexChanges(t *testing.T) {
	for _, command := range []string{"exec", "dap"} {
		t.Run(command, func(t *testing.T) {
			t.Run("missing", func(t *testing.T) {
				root := t.TempDir()
				writeTestProject(t, root)
				dbPath := filepath.Join(root, "database", "org.sqlite")
				runDBDryRun(t, command, root, dbPath, `insert new Account(Name = 'Transient');`)
				assertDryRunAccounts(t, dbPath)
			})
			t.Run("closed WAL", func(t *testing.T) {
				root := t.TempDir()
				writeTestProject(t, root)
				dir := t.TempDir()
				dbPath := filepath.Join(dir, "org.sqlite")
				seedDryRunDatabase(t, root, dbPath)
				db, err := sql.Open("sqlite", dbPath)
				if err != nil {
					t.Fatal(err)
				}
				var mode string
				err = db.QueryRow("PRAGMA journal_mode=WAL").Scan(&mode)
				if closeErr := db.Close(); closeErr != nil {
					t.Fatal(closeErr)
				}
				if err != nil || mode != "wal" {
					t.Fatalf("enable WAL: mode = %q, err = %v", mode, err)
				}
				checkFiles := func() {
					t.Helper()
					entries, err := os.ReadDir(dir)
					if err != nil || len(entries) != 1 || entries[0].Name() != "org.sqlite" {
						t.Fatalf("database directory = %v, err = %v", entries, err)
					}
				}
				checkFiles()
				before, err := os.ReadFile(dbPath)
				if err != nil {
					t.Fatal(err)
				}
				runDBDryRun(t, command, root, dbPath, `System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Existing']); insert new Account(Name = 'Transient');`)
				checkFiles()
				after, err := os.ReadFile(dbPath)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(before, after) {
					t.Fatal("closed WAL database changed")
				}
			})
			t.Run("flow refresh", func(t *testing.T) {
				root := t.TempDir()
				writeTestProject(t, root)
				dbPath := filepath.Join(root, "org.sqlite")
				seedDryRunDatabase(t, root, dbPath)
				flow, err := os.ReadFile("../automation/testdata/flow_merge_format/Format_constant.flow-meta.xml")
				if err != nil {
					t.Fatal(err)
				}
				writeTestFile(t, filepath.Join(root, "force-app/main/default/flows/Format_constant.flow-meta.xml"), string(flow))
				runDBDryRun(t, command, root, dbPath, `
					System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Existing']);
					Database.SaveResult result = Database.insert(new Account(Name = 'FORMAT_CONSTANT'), false);
					System.assertEquals(false, result.isSuccess());
					System.assert(result.getErrors()[0].getMessage().contains('constant='));
					insert new Account(Name = 'Transient');
				`)
				org := assertDryRunAccounts(t, dbPath, "Existing")
				if len(org.Objects["Account"].Definition.FlowRules) == 0 {
					t.Fatal("expected refreshed Account Flow metadata")
				}
			})
			t.Run("duplicate rule refresh", func(t *testing.T) {
				root := t.TempDir()
				writeTestProject(t, root)
				config := filepath.Join(root, "glade.yml")
				writeTestFile(t, config, "duplicateRules:\n  standard: on\n")
				dbPath := filepath.Join(root, "org.sqlite")
				seedDryRunDatabase(t, root, dbPath)
				writeTestFile(t, config, "duplicateRules:\n  standard: off\n")
				runDBDryRun(t, command, root, dbPath, `insert new Account(Name = 'Transient');`)
				org := assertDryRunAccounts(t, dbPath, "Existing")
				if org.StandardDuplicateRules {
					t.Fatal("expected refreshed duplicate rule setting")
				}
			})
		})
	}
}

// Copy a quiescent main file and its journal before the writer closes. The
// copies have no live locks or shared-memory file, as after an interrupted run.
func TestDryRunReadsCommittedJournalState(t *testing.T) {
	for _, tc := range []struct {
		name, sidecar, setup, want string
	}{
		{
			name: "hot rollback journal", sidecar: "-journal", want: "Existing",
			// Spill dirty pages to the main file before copying the open transaction.
			setup: `PRAGMA journal_mode=DELETE; PRAGMA cache_size=1; BEGIN IMMEDIATE;
				DELETE FROM records; CREATE TABLE spill (data); INSERT INTO spill VALUES (zeroblob(262144))`,
		},
		{
			name: "committed WAL", sidecar: "-wal", want: "FromWAL",
			setup: `PRAGMA journal_mode=WAL; PRAGMA wal_autocheckpoint=0;
				UPDATE records SET record_json=replace(record_json,'Existing','FromWAL') WHERE object_name='Account'`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTestProject(t, root)
			source := filepath.Join(t.TempDir(), "source.sqlite")
			seedDryRunDatabase(t, root, source)
			writer, err := sql.Open("sqlite", source)
			if err != nil {
				t.Fatal(err)
			}
			defer writer.Close()
			if _, err := writer.Exec(tc.setup); err != nil {
				t.Fatal(err)
			}
			for _, command := range []string{"exec", "dap"} {
				t.Run(command, func(t *testing.T) {
					path := filepath.Join(t.TempDir(), "org.sqlite")
					for _, suffix := range []string{"", tc.sidecar} {
						data, err := os.ReadFile(source + suffix)
						if err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(path+suffix, data, 0600); err != nil {
							t.Fatal(err)
						}
					}
					runDBDryRun(t, command, root, path, `System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = '`+tc.want+`']); insert new Account(Name = 'Transient');`)
					// Opening the copy again could clean up a leaked sidecar.
					if _, err := os.Stat(path + "-shm"); !errors.Is(err, os.ErrNotExist) {
						t.Fatalf("expected no -shm after dry-run, stat error = %v", err)
					}
					assertDryRunAccounts(t, path, tc.want)
				})
			}
		})
	}
}

func seedDryRunDatabase(t *testing.T, root, dbPath string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"exec", "--project", root, "--db", dbPath, "--json", `insert new Account(Name = 'Existing');`}, &stdout, &stderr); code != 0 {
		t.Fatalf("seed exec failed: stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func assertDryRunAccounts(t *testing.T, path string, wantNames ...string) storage.OrgState {
	t.Helper()
	store, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	account, ok := org.Objects["Account"]
	if !ok {
		t.Fatal("Account missing from initialized database")
	}
	var names []string
	for _, record := range account.Records {
		name, _ := record.GetField("Name")
		names = append(names, name.String)
	}
	slices.Sort(names)
	if !slices.Equal(names, wantNames) {
		t.Fatalf("saved Account names = %q, want %q", names, wantNames)
	}
	return org
}

func runDBDryRun(t *testing.T, command, root, dbPath, source string) {
	t.Helper()
	args := []string{"--project", root, "--db", dbPath, "--dry-run"}
	if command == "exec" {
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), append(append([]string{"exec", "--json"}, args...), source), &stdout, &stderr); code != 0 {
			t.Fatalf("dry-run exec failed: stdout=%q stderr=%q", stdout.String(), stderr.String())
		}
		return
	}

	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	defer inW.Close()
	defer outR.Close()
	done := make(chan error, 1)
	go func() {
		defer outW.Close()
		done <- runDAP(context.Background(), args, inR, outW)
	}()
	messages := make(chan map[string]any, 16)
	go readDAPMessages(t, outR, messages)
	writeDAPRequest(t, inW, dap.CommandInitialize, 1, nil)
	writeDAPRequest(t, inW, dap.CommandLaunch, 2, map[string]any{"source": source})
	writeDAPRequest(t, inW, dap.CommandConfigurationDone, 3, nil)
	if stderr := waitForDAPTerminatedAndStderr(t, messages); stderr != "" {
		t.Fatalf("dry-run DAP failed: %s", stderr)
	}
	_ = inW.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(dapTestTimeout):
		t.Fatal("DAP server did not stop")
	}
}
