package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSingleEmailTestVersionPredicateNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "single-email-test-version-predicate")
	read := func(name string) [][]string {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		r := csv.NewReader(f)
		r.Comma = '\t'
		rows, err := r.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	cases := map[string][]string{}
	for _, row := range read("cases.tsv")[1:] {
		cases[row[0]] = row
	}
	rows := read("org.tsv")
	if len(rows) != 9 {
		t.Fatalf("expected eight native rows, got %d", len(rows)-1)
	}
	for _, row := range rows[1:] {
		row := row
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			c, ok := cases[row[0]]
			if !ok || row[2] != "istest" || c[1] != row[2] {
				t.Fatal("invalid case or route")
			}
			var observed []struct {
				Message   string `json:"message"`
				Method    string `json:"method"`
				Status    string `json:"status"`
				Exception string `json:"exception_type"`
			}
			if err := json.Unmarshal([]byte(row[3]), &observed); err != nil || len(observed) != 1 {
				t.Fatalf("invalid native observation: %v", err)
			}
			src, err := os.ReadFile(filepath.Join(dir, c[2]))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+row[1]+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			path := filepath.Join(root, "force-app/main/default/classes/SetEmailObservation.cls")
			writeFile(t, path, string(src))
			writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+row[1]+`</apiVersion><status>Active</status></ApexClass>`)
			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{"SetEmailObservation"}, SelectedMethod: observed[0].Method, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing test observation: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			got := problem.Message
			if observed[0].Status != "fail" || problem.Type != observed[0].Exception || got != observed[0].Message {
				t.Errorf("native=%s\nglade=%s", observed[0].Message, got)
			}
		})
	}
}
