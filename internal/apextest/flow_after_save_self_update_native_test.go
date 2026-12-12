package apextest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// NATIVE rows: testdata/conformance/flow_after_save_self_update/org.tsv.
// A record-triggered after-save Flow whose Update Records element writes the
// triggering record does not run any record-triggered Flow again for that
// write, whether or not the write changes a field, at APIs 50.0, 62.0, 67.0
// and 68.0. Glade ran the Flow again for each such write until it hit its
// recursion limit.
func TestFlowAfterSaveSelfUpdateNativeConformance(t *testing.T) {
	runFlowSelfUpdateNative(t, "testdata/conformance/flow_after_save_self_update")
}

// NATIVE rows: testdata/conformance/flow_after_save_self_update_triggers/org.tsv.
// The same write also runs the object's before and after update Apex triggers,
// once per batch (the A and B tags): A1=1,B1=1 for one record and A3=3,B3=3 for
// a three-record insert, whose three interviews write through one update.
func TestFlowAfterSaveSelfUpdateTriggersNativeConformance(t *testing.T) {
	runFlowSelfUpdateNative(t, "testdata/conformance/flow_after_save_self_update_triggers")
}

func runFlowSelfUpdateNative(t *testing.T, fixture string) {
	read := func(path string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(fixture, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	type native struct{ id, api, outcome string }
	var rows []native
	for line, row := range strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:] {
		cols := strings.Split(row, "\t")
		if len(cols) < 9 || cols[2] != "anonymous" || cols[3] != "True" || cols[4] != "True" || !strings.HasPrefix(cols[8], "cleaned") {
			t.Fatalf("invalid native row %d: %s", line+2, row)
		}
		rows = append(rows, native{cols[0], cols[1], strings.ReplaceAll(cols[5], "&#124;", "|")})
	}
	if len(rows) == 0 {
		t.Fatal("no native rows")
	}
	debug := regexp.MustCompile(`System\.debug\((?s:(.*))\);\s*$`)
	for i, row := range rows {
		t.Run(row.id+"/"+row.api, func(t *testing.T) {
			line := i + 2
			apex := read(row.id + ".apex")
			if !debug.MatchString(apex) {
				t.Fatal("fixture apex changed")
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, row.api))
			writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [RE]\n")
			err := filepath.WalkDir(filepath.Join(fixture, "project/force-app"), func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				name, err := filepath.Rel(filepath.Join(fixture, "project"), path)
				if err != nil {
					return err
				}
				body := read(filepath.Join("project", name))
				if strings.HasSuffix(name, "trigger-meta.xml") {
					// The capture ran each trigger at the case's API; Flows stay at 62.0.
					body = strings.Replace(body, "<apiVersion>62.0</apiVersion>", "<apiVersion>"+row.api+"</apiVersion>", 1)
				}
				writeFile(t, filepath.Join(root, name), body)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			org := capturedFixtureOrg(t, index, row.api)
			runtime := CompileProjectRuntimeForRequest(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			observed, err := runAnonymousObservation(t, runner, index, apex, row.api)
			if err != nil || len(observed.Debug) != 1 || observed.Debug[0] != row.outcome {
				t.Fatalf("NATIVE %s/org.tsv:%d anonymous %s: want %q, got %q, error %v", filepath.Base(fixture), line, row.api, row.outcome, observed.Debug, err)
			}
			// Retain the saved-class route as a separate local control.
			probe := "@IsTest private class SelfUpdateProbe { @IsTest static void observe() {\n" +
				debug.ReplaceAllString(apex, "System.assert(false, $1);") + "\n} }"
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/SelfUpdateProbe.cls"), probe)
			index = loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{"SelfUpdateProbe"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if run.Summary().Total != 1 || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected test selection: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil {
				t.Fatal("probe did not report")
			}
			got, want := problem.Message, row.outcome
			if !strings.Contains(got, want) {
				t.Fatalf("NATIVE %s/org.tsv:%d saved control %s: want %q; Glade %q", filepath.Base(fixture), line, row.api, want, got)
			}
		})
	}
}
