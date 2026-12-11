package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScheduledJobPauseResumeNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/scheduled_job_pause_resume"
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 2*len(nativeAPIs50Through68())+1 {
		t.Fatalf("native rows=%d: %v", len(rows), err)
	}
	classes := map[string]string{}
	for _, class := range []string{"ResumeByIdProbe", "PauseResumeByNameProbe"} {
		classes[class] = readFixtureFile(t, filepath.Join(fixture, "source", class+".cls"))
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		class, api := row[0], row[1]
		key := api + "/" + class
		want, ok := strings.CutPrefix(row[5], "probe=Fail System.AssertException: ")
		if seen[key] || classes[class] == "" || row[2] != "istest" || row[3] != "true" || row[4] != "Failed" || !ok || api != row[6] {
			t.Fatalf("invalid native row %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			index := nativeBoundaryIndex(t, api, map[string]string{class: classes[class]}, nil)
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one probe: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || userModeInaccessibleExceptionType(problem.Type) != "System.AssertException" || problem.Message != want {
				t.Fatalf("native=%q; Glade=%+v", want, problem)
			}
		})
	}
	for _, api := range nativeAPIs50Through68() {
		for class := range classes {
			if !seen[api+"/"+class] {
				t.Fatalf("missing native row %s/%s", api, class)
			}
		}
	}
}
