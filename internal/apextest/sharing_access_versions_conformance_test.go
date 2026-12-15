package apextest

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

// The saved-test assertions use all four fixture classes listed for each method in cases.tsv.
// NATIVE original observations testdata/conformance/sharing_access_versions/org.tsv:2–11 isTest 50.0–68.0
// NATIVE fresh scratch observations testdata/conformance/sharing_access_versions/org.tsv:12–21 isTest 50.0–68.0
// NATIVE independent repeat testdata/conformance/sharing_access_versions/org.tsv:22–31 isTest 50.0–68.0
// NATIVE independent scratch org, first pass testdata/conformance/sharing_access_versions/org.tsv:32–41 isTest 50.0–68.0
// NATIVE independent scratch org, independent repeat testdata/conformance/sharing_access_versions/org.tsv:42–51 isTest 50.0–68.0
func TestSharingAccessSourceVersions(t *testing.T) {
	base := filepath.Join("testdata", "conformance")
	dir := filepath.Join(base, "sharing_access_versions")
	entryPoints := readNativeTSV(t, filepath.Join(dir, "cases.tsv"))
	if len(entryPoints) != 8 {
		t.Fatalf("got %d entry points, want 8", len(entryPoints))
	}
	type observationKey struct {
		family, method string
		version        int
	}
	captures := map[string]map[observationKey]string{
		"archive":     {},
		"run-1":       {},
		"run-2":       {},
		"recapture-1": {},
		"recapture-2": {},
	}
	for i, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		native := captures[row["capture"]]
		if native == nil {
			t.Fatalf("org.tsv:%d: unknown capture %q", i+2, row["capture"])
		}
		for _, version := range strings.Split(row["captured_apis"], ",") {
			api, err := strconv.Atoi(version)
			key := observationKey{row["family"], row["method"], api}
			if err != nil || api < 50 || api > 68 || native[key] != "" || row["message"] == "" {
				t.Fatalf("invalid native observation for %s/%s at %q", key.family, key.method, version)
			}
			native[key] = row["message"]
		}
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		for _, family := range []string{"sharing_access_modes", "sharing_access_follow", "sharing_access_extra"} {
			t.Run(api+"/"+family, func(t *testing.T) {
				want := map[string]string{}
				for _, row := range entryPoints {
					if row["family"] != family {
						continue
					}
					method := row["method"]
					key := observationKey{family, method, version}
					msg := captures["archive"][key]
					if msg == "" {
						t.Fatalf("missing native observation for %s at %s", method, api)
					}
					for _, run := range []string{"run-1", "run-2", "recapture-1", "recapture-2"} {
						if got := captures[run][key]; got != msg {
							t.Fatalf("%s %s at %s: got %q, archive %q", run, method, api, got, msg)
						}
					}
					classes := strings.Split(row["classes"], ",")
					if len(classes) != 4 {
						t.Fatalf("%s: got %d fixture classes, want 4", method, len(classes))
					}
					for _, class := range classes {
						key := class + "." + method
						if _, exists := want[key]; exists {
							t.Fatalf("duplicate entry point %s", key)
						}
						want[key] = msg
					}
				}
				root := copyNativeBehaviorProject(t, filepath.Join(base, family, "project"), api)
				index := loadTestIndex(t, root)
				opts := Options{NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict}
				var selected []TestCase
				for _, tc := range Discover(index, opts) {
					if _, ok := want[tc.ClassName+"."+tc.MethodName]; ok {
						selected = append(selected, tc)
					}
				}
				if len(want) == 0 || len(selected) != len(want) {
					t.Fatalf("selected %d cases for %d expectations", len(selected), len(want))
				}
				run := RunCasesContext(t.Context(), index, opts, selected)
				for _, suite := range run.Suites {
					for _, got := range suite.Cases {
						key := got.ClassName + "." + got.MethodName
						if got.Status != testreport.StatusFail || got.Problem == nil || got.Problem.Type != "System.AssertException" || got.Problem.Message != want[key] {
							t.Errorf("%s: got %s %+v, want %q", key, got.Status, got.Problem, want[key])
						}
						delete(want, key)
					}
				}
				if len(want) != 0 {
					t.Fatalf("missing %d results", len(want))
				}
			})
		}
	}
}
