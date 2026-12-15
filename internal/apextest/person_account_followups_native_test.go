package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestPersonAccountFollowupsNativeConformance(t *testing.T) {
	const fixture = "../../testdata/conformance/person_account_followups"
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	f, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{}
	for _, row := range rows[1:] {
		key := row[0] + "/" + row[1]
		want[key] = append(want[key], row[2]+"|"+row[3])
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			err := filepath.WalkDir(fixture, func(path string, entry os.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				rel, err := filepath.Rel(fixture, path)
				if err != nil {
					return err
				}
				rel = filepath.ToSlash(rel)
				if !strings.HasPrefix(rel, "force-app/") && !strings.HasPrefix(rel, "config/") {
					return nil
				}
				source := readFixtureFile(t, path)
				if strings.HasSuffix(rel, ".cls-meta.xml") {
					source = strings.ReplaceAll(strings.ReplaceAll(source, "62.0", api), "67.0", api)
				}
				writeFile(t, filepath.Join(root, rel), source)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			index := loadTestIndex(t, root)
			accountID := regexp.MustCompile(` with id 001[A-Za-z0-9]{12}([A-Za-z0-9]{3})?\b`)
			compare := func(t *testing.T, route, payload string) {
				t.Helper()
				got := strings.Split(payload, ";")
				if api < "58.0" {
					// Legacy SecurityException messages contain the row separator
					// and may include the inserted Account's record ID.
					got = nil
					for _, part := range strings.Split(accountID.ReplaceAllString(payload, " with id [record ID]"), ";") {
						if strings.HasPrefix(part, " first error: ") && len(got) > 0 {
							got[len(got)-1] += ";" + part
						} else {
							got = append(got, part)
						}
					}
				}
				expected := want[api+"/"+route]
				if len(expected) != 30 || len(got) != len(expected) {
					t.Fatalf("%s: rows got %d want %d", route, len(got), len(expected))
				}
				for i := range got {
					if got[i] != expected[i] {
						t.Errorf("%s: got %q want %q", route, got[i], expected[i])
					}
				}
			}
			t.Run("anonymous", func(t *testing.T) {
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				program, err := vm.CompileAnonymousWithOptions(readFixtureFile(t, filepath.Join(fixture, "anonymous.apex")), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := runner.newMachine().Execute(program)
				if err != nil {
					t.Fatal(err)
				}
				for _, line := range result.Debug {
					if strings.HasPrefix(line, "CAPTURE|") {
						compare(t, "anon", strings.TrimPrefix(line, "CAPTURE|"))
						return
					}
				}
				t.Fatal("missing capture")
			})
			for _, route := range []string{"project", "warm", "disk_restore"} {
				t.Run(route, func(t *testing.T) {
					if route == "disk_restore" {
						InvalidateRuntimeCaches()
					}
					result := Run(index, Options{SelectedClasses: []string{"PersonFollowupTest"}, Parallelism: 1, PerfCounters: route == "disk_restore"})
					if route == "disk_restore" && SnapshotPerfCounters().Phases.DiskCacheHits != 1 {
						t.Fatalf("disk restore was not used: %+v", SnapshotPerfCounters().Phases)
					}
					if _, ok := tryLoadDiskRuntime(index); !ok {
						t.Fatal("runtime disk cache was not populated")
					}
					for _, suite := range result.Suites {
						for _, c := range suite.Cases {
							if c.Problem == nil {
								t.Fatal("missing assertion capture")
							}
							_, payload, ok := strings.Cut(c.Problem.Message, "Actual: ")
							if !ok {
								t.Fatalf("unexpected failure: %s", c.Problem.Message)
							}
							compare(t, "test", payload)
							return
						}
					}
					t.Fatal("missing test")
				})
			}
		})
	}
}
