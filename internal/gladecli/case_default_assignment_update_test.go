package gladecli

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCaseDefaultAssignmentUpdateNativeConformance(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	const fixture = "testdata/conformance/case_default_assignment_update"
	cases := readCriteriaTSV(t, filepath.Join(fixture, "cases.tsv"))
	rows := readCriteriaTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(cases) != 3 || len(rows) != 9 {
		t.Fatalf("incomplete capture: %d cases, %d native rows", len(cases), len(rows))
	}
	var source strings.Builder
	for _, c := range cases {
		fmt.Fprintf(&source, "System.debug('PROBE|%s|' + %s);\n", c["id"], c["source"])
	}

	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{
				"sfdx-project.json",
				"force-app/main/default/classes/CaseAssignmentProbe.cls-meta.xml",
				"force-app/main/default/classes/CaseAssignmentProbeTest.cls-meta.xml",
			} {
				path := filepath.Join(root, name)
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				writeTestFile(t, path, strings.ReplaceAll(string(data), "62.0", api))
			}

			var wantDebug []string
			wantTests := map[string]string{}
			for _, row := range rows {
				if row["api"] == api {
					id := row["id"]
					wantDebug = append(wantDebug, strings.Join([]string{"PROBE", id,
						row["started_as_user"], row["subject_updated"], row["owner_is_queue"], row["owner_is_user"]}, "|"))
					wantTests[id] = strings.ToLower(row["apex_test_outcome"])
				}
			}
			if len(wantTests) != len(cases) {
				t.Fatalf("expected %d distinct native tests, got %v", len(cases), wantTests)
			}

			var stdout, stderr bytes.Buffer
			args := []string{"exec", "--project", root, "--json", source.String()}
			if code := Run(t.Context(), args, &stdout, &stderr); code != 0 {
				t.Fatalf("exec failed (%d): %s %s", code, stderr.String(), stdout.String())
			}
			var result struct{ Debug []string }
			decodeCLIEnvelopeData(t, stdout.Bytes(), "exec", &result)
			if !slices.Equal(result.Debug, wantDebug) {
				t.Errorf("named class via anonymous Apex: got %v, native %v", result.Debug, wantDebug)
			}

			run := runSelectionTestInRoot(t, root, "--class", "CaseAssignmentProbeTest", "--no-serve")
			gotTests := map[string]string{}
			for _, suite := range run.Suites {
				for _, method := range suite.Cases {
					gotTests[method.MethodName] = string(method.Status)
				}
			}
			if run.Summary().Total != len(wantTests) || !maps.Equal(gotTests, wantTests) {
				t.Errorf("named test methods: got %v, native %v", gotTests, wantTests)
			}
		})
	}
}
