// Open: callback delivery must follow the SQLite publisher save. Copy this file
// into internal/gladecli to rerun the original native assertions.
package gladecli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/dap"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// PE08B and PE08D observe a rolled-back and a committed after-commit event.
func TestDAPAnonymousAfterCommitDelivery(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/platform_event_flow_elements/extended"
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [EvtFixture]\n")
	readback, err := os.ReadFile(filepath.Join(fixture, "anonymous-read.apex"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(fixture, "native/api62/org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	modes := map[string]string{"PE08B": "rollback", "PE08D": "keep"}
	matched := 0
	for _, line := range rows[1:] {
		row := strings.SplitN(line, "\t", 3)
		if len(row) != 3 {
			t.Fatalf("malformed native row: %q", line)
		}
		mode, exists := modes[row[0]]
		if !exists || row[1] != "anonymous" {
			continue
		}
		matched++
		var want map[string]any
		if err := json.Unmarshal([]byte(row[2]), &want); err != nil {
			t.Fatal(err)
		}
		key := "Evt-" + row[0] + "-anonymous"
		source := fmt.Sprintf("List<Boolean> published = EvtProbe.send('%s','after','log','%s'); System.assertEquals(new List<Boolean>{%t},published);", key, mode, want["published"])
		for _, host := range []string{"live", "sqlite"} {
			t.Run(row[0]+"/"+host, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), dapTestTimeout)
				defer cancel()
				handler := dap.NewHandler(dap.Snapshot{})
				org, runtime, api, err := loadDAPStartupState(root)
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				machine.SetOrg(&org)
				if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, runtime); err != nil {
					t.Fatal(err)
				}
				db := filepath.Join(t.TempDir(), "org.sqlite")
				if host == "live" {
					program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					handler.StartLiveSession(machine, program)
				} else {
					if err := handleDAPLaunch(ctx, handler, dap.LaunchRequest{AnonymousBody: source}, root, db, false); err != nil {
						t.Fatal(err)
					}
					handler.Handle(dap.Request{Command: dap.CommandConfigurationDone})
				}
			wait:
				for {
					select {
					case event := <-handler.Events():
						if event.Event == "terminated" {
							break wait
						}
						if body, ok := event.Body.(map[string]any); event.Event == "output" && ok && body["category"] == "stderr" {
							t.Fatalf("debugger: %v", body["output"])
						}
					case <-ctx.Done():
						t.Fatal(ctx.Err())
					}
				}
				if host == "sqlite" {
					store, err := storage.OpenSQLite(db)
					if err != nil {
						t.Fatal(err)
					}
					defer store.Close()
					org, err = store.Load()
					if err != nil {
						t.Fatal(err)
					}
					machine.SetOrg(&org)
				}
				query, err := vm.CompileAnonymousWithOptions(strings.ReplaceAll(string(readback), "CASE_ID", row[0]), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := machine.Execute(query)
				if err != nil || len(result.Debug) != 1 {
					t.Fatalf("readback returned %v, err=%v", result.Debug, err)
				}
				payload, found := strings.CutPrefix(result.Debug[0], "EVT_OBS|"+row[0]+"|anonymous|")
				var got map[string]any
				if !found || json.Unmarshal([]byte(payload), &got) != nil || !reflect.DeepEqual(got, want) {
					t.Errorf("readback %s, native %s", result.Debug[0], row[2])
				}
			})
		}
	}
	if matched != 2 {
		t.Fatalf("matched %d after-commit capture rows, want 2", matched)
	}
}
