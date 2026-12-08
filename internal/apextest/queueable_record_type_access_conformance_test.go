package apextest

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE testdata/conformance/queueable_record_type_access/org.tsv:2-57 records the original controls.
// Lines 58-323 and 324-589 record independent runs of the saved and anonymous probes at APIs 50.0-68.0.
func TestQueueableRecordTypeAccessNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/queueable_record_type_access"
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")[1:]
	cases := readNativeTSV(t, filepath.Join(dir, "cases.tsv"))
	const archived = 56
	const caseCount = 19 * 14
	if len(cases) != caseCount || len(rows) != archived+2*caseCount {
		t.Fatalf("expected %d cases and %d observations, got %d and %d", caseCount, archived+2*caseCount, len(cases), len(rows))
	}
	type fixture struct{ setup, api string }
	want := map[fixture][]string{}
	anonymous := map[string]map[string]string{}
	for i, c := range cases {
		row := rows[archived+i]
		if repeat := rows[archived+caseCount+i]; row != repeat {
			t.Fatalf("native runs differ for %s at %s:\n%s\n%s", c["case"], c["api"], row, repeat)
		}
		if i < archived && row != rows[i] {
			t.Fatalf("native result differs from archive for %s at %s:\n%s\n%s", c["case"], c["api"], row, rows[i])
		}
		if !strings.HasPrefix(row, strings.Join([]string{c["setup"], c["api"], c["route"], c["input"], ""}, "\t")) {
			t.Fatalf("unexpected observation for %s at %s: %s", c["case"], c["api"], row)
		}
		_, rest, _ := strings.Cut(row, "\t")
		_, observation, _ := strings.Cut(rest, "\t")
		message := "WORKENTRY_ROW|" + strings.ReplaceAll(observation, "\t", "|")
		key := fixture{c["setup"], c["api"]}
		if c["route"] == "anonymous" {
			if anonymous[key.api] == nil {
				anonymous[key.api] = map[string]string{}
			}
			anonymous[key.api][c["case"]] = message
			continue
		}
		want[key] = append(want[key], message)
	}
	for _, api := range releaseGateAPIs() {
		for _, setup := range []string{"standard-default", "split-default"} {
			key := fixture{setup, api}
			t.Run(key.setup+"/"+key.api, func(t *testing.T) {
				root := t.TempDir()
				copyTree(t, filepath.Join(dir, "project"), root, key.api)
				if key.setup == "split-default" {
					copyTree(t, filepath.Join(dir, key.setup), root, key.api)
				}
				index := loadTestIndex(t, root)
				var got []string
				run := Run(index, Options{
					SelectedClasses: []string{"WorkEntryProbeTest"}, SelectedMethod: "capture",
					NoDiskCache: true, Parallelism: 1,
					debugSink: func(_, _ string, lines []string) { got = append(got, lines...) },
				})
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
					t.Fatalf("saved probe failed: %s", firstRunProblem(run))
				}
				if len(got) != 6 || !slices.Equal(got, want[key]) {
					t.Errorf("native:\n%s\nGlade:\n%s", strings.Join(want[key], "\n"), strings.Join(got, "\n"))
				}
				if key.setup == "split-default" {
					checkAnonymousOmittedRecordType(t, index, key.api, readTestFile(t, filepath.Join(dir, "omitted-record-type.apex")), anonymous[key.api])
				}
			})
		}
	}
}

func checkAnonymousOmittedRecordType(t *testing.T, index typesys.Index, api, source string, want map[string]string) {
	t.Helper()
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	org := orgFromIndex(index)
	profileID, ok := recordFieldID(org.Objects["Profile"], "Name", "Standard User")
	if !ok {
		t.Fatal("missing Standard User profile")
	}
	subject := storage.Record{ID: "005000000000099", Object: "User", Fields: map[string]storage.Value{
		"ProfileId": storage.IDValue(profileID), "IsActive": storage.BooleanValue(true),
	}}
	org.Objects["User"].Records[subject.ID] = subject
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
	for _, role := range []string{"admin", "standard"} {
		t.Run("anonymous."+role, func(t *testing.T) {
			result, err := runner.execute(program, func(machine *vm.VM) {
				if role == "standard" {
					machine.SetCurrentUser(subject)
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			if expected := want["anonymous."+role]; !slices.Equal(result.Debug, []string{expected}) {
				t.Fatalf("native: %s\nGlade: %s", expected, result.Debug)
			}
		})
	}
}
