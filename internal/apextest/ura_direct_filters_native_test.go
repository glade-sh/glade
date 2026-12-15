package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestURADirectFiltersNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/T_ura"
	const marker = "Assertion Failed: CAPURA|"
	const header = "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue"
	rows := strings.Split(strings.TrimSpace(readSavedApexFixture(t, filepath.Join(dir, "org.tsv"))), "\n")
	if len(rows) != 5 || rows[0] != header {
		t.Fatal("expected four native UserRecordAccess rows")
	}

	projects := newConformanceProjectCache(t)
	for _, line := range rows[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 9 || row[0] != "uraDirect" || row[2] != "istest" || row[3] != "true" || row[4] != "Failed" || row[1] != row[6] {
			t.Fatal("unexpected UserRecordAccess capture row")
		}
		api := row[1]
		t.Run(api, func(t *testing.T) {
			want, ok := strings.CutPrefix(row[5], "uraDirect=Fail System.AssertException: "+marker)
			if !ok {
				t.Fatal("missing native assertion payload")
			}
			major, _, _ := strings.Cut(api, ".")
			class := "UserRecordAccessProbe_" + major
			source := filepath.Join(dir, "project", "copies", major, "main", "default", "classes", class+".cls")
			target := "force-app/main/default/classes/" + class + ".cls"
			index := projects.index(t, api, map[string]string{
				target:               readSavedApexFixture(t, source),
				target + "-meta.xml": readSavedApexFixture(t, source+"-meta.xml"),
			})
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "uraDirect", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatal(run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || problem.Type != "System.AssertException" {
				t.Fatalf("expected assertion transport, got %+v", problem)
			}
			got, ok := strings.CutPrefix(problem.Message, marker)
			if !ok || got != want {
				t.Errorf("Glade: %s\nSalesforce: %s%s", problem.Message, marker, want)
			}
		})
	}
}
