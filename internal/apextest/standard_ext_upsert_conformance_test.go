package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Native rows: testdata/native-capture/standard_ext_upsert/org.tsv.
func TestStandardExtUpsertNativeConformance(t *testing.T) {
	runStandardExtUpsertNativeConformance(t, "standard_ext_upsert")
}

// Replay the saved test with the same ungranted external ID field and source
// API as each Account or Contact capture.
func runStandardExtUpsertNativeConformance(t *testing.T, family string) {
	t.Helper()
	dir := filepath.Join("testdata", "native-capture", family)
	want := map[string]map[string]string{}
	for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "source_api,case,observation") {
		api, name := row[0], row[1]
		if want[api] == nil {
			want[api] = map[string]string{}
		}
		if _, exists := want[api][name]; exists {
			t.Fatalf("duplicate native row for %s/%s", api, name)
		}
		want[api][name] = row[2]
	}
	if len(want) != 19 {
		t.Fatalf("expected 19 API groups, got %d", len(want))
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			rows := want[api]
			if len(rows) != 48 {
				t.Fatalf("expected 48 native rows, got %d", len(rows))
			}
			root := t.TempDir()
			for _, name := range []string{"sfdx-project.json", "force-app"} {
				copyTree(t, filepath.Join(dir, "project", name), filepath.Join(root, name), api)
			}
			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{"ExtProbeTest"}, SelectedMethod: "extProbe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("expected one observation: %+v", run.Summary())
			}
			_, observed, found := strings.Cut(run.Suites[0].Cases[0].Problem.Message, "OBSERVED_EXT\n")
			if !found {
				t.Fatalf("missing capture assertion: %+v", run.Suites[0].Cases[0].Problem)
			}
			got := map[string]string{}
			for _, line := range strings.Split(observed, "\n") {
				name, value, ok := strings.Cut(line, "=")
				if !ok {
					t.Fatalf("malformed observation: %q", line)
				}
				if _, exists := got[name]; exists {
					t.Fatalf("duplicate observation for %s", name)
				}
				got[name] = value
			}
			if len(got) != len(rows) {
				t.Fatalf("got %d observations, want %d", len(got), len(rows))
			}
			for name, native := range rows {
				if g, ok := got[name]; !ok {
					t.Errorf("%s: Glade produced no observation", name)
				} else if g != native {
					t.Errorf("%s:\n native: %s\n Glade:  %s", name, native, g)
				}
			}
		})
	}
}
