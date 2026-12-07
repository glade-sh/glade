package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestSharingDeleteSourceVersionsNativeConformance(t *testing.T) {
	const family = "testdata/conformance/sharing_access_modes"
	dir := filepath.Join(family, "delete_versions")
	methods := readReleaseGateTSV(t, filepath.Join(dir, "cases.tsv"), "method,sharing,object,access_mode")
	// delete_versions/org.tsv records the original capture (lines 2–96),
	// the fresh scratch org (97–191), and its independent repeat (192–286).
	captures := []string{"original", "first", "repeat"}
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "api,method,observation,capture")
	if len(methods) != 5 || len(rows) != 19*len(methods)*len(captures) {
		t.Fatal("incomplete native delete matrix")
	}
	type cell struct{ api, method, capture string }
	expected := map[cell]string{}
	for _, row := range rows {
		key := cell{row[0], row[1], row[3]}
		if _, exists := expected[key]; exists {
			t.Fatalf("duplicate native observation for %+v", key)
		}
		expected[key] = row[2]
	}

	for n := 50; n <= 68; n++ {
		api := fmt.Sprintf("%d.0", n)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(family, "project"))); err != nil {
				t.Fatal(err)
			}
			// Each probe variant calls its own with/without-sharing helpers.
			// Stamp all three executing classes with the captured source API.
			var probes []string
			for _, variant := range []string{"62", "66", "67", "68"} {
				probes = append(probes, "SamProbe"+variant)
				for _, prefix := range []string{"SamProbe", "SamShW", "SamShWo"} {
					path := filepath.Join(root, "force-app/main/default/classes", prefix+variant+".cls-meta.xml")
					meta, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					writeFile(t, path, strings.Replace(string(meta), variant+".0", api, 1))
				}
			}
			index := loadTestIndex(t, root)
			opts := Options{SelectedClasses: probes, NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict}
			var selected []TestCase
			for _, c := range Discover(index, opts) {
				if _, ok := expected[cell{api, c.MethodName, "original"}]; ok {
					selected = append(selected, c)
				}
			}
			run := RunCasesContext(t.Context(), index, opts, selected)
			observed := map[string]string{}
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					if c.Problem != nil {
						observed[c.ClassName+"."+c.MethodName] = c.Problem.Message
					}
				}
			}
			for _, probe := range probes {
				for _, row := range methods {
					method := row[0]
					name := probe + "." + method
					for _, capture := range captures {
						want, ok := expected[cell{api, method, capture}]
						if !ok {
							t.Fatalf("missing %s native row for %s at %s", capture, method, api)
						}
						if got := observed[name]; got != "Assertion Failed: RESULT => "+want {
							t.Errorf("%s (%s capture): native %q, Glade %q", name, capture, want, got)
						}
					}
				}
			}
		})
	}
}
