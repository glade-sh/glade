package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFailureWhitespaceNative(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "test_failure_whitespace")
	body, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(body), "\n"), "\n") {
		row := strings.SplitN(line, "\t", 4)
		if len(row) != 4 {
			t.Fatalf("invalid native row: %q", line)
		}
		rows = append(rows, row)
	}
	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := copyPermsetMutingProject(t, filepath.Join(dir, "project"), api)
			className := "ReportShapeV" + strings.TrimSuffix(api, ".0")
			if api != "62.0" && api != "67.0" {
				classes := filepath.Join(root, "force-app", "main", "default", "classes")
				for _, suffix := range []string{".cls", ".cls-meta.xml"} {
					path := filepath.Join(classes, "ReportShapeV62"+suffix)
					body, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if err := os.Remove(path); err != nil {
						t.Fatal(err)
					}
					writeFile(t, filepath.Join(classes, className+suffix), strings.ReplaceAll(string(body), "ReportShapeV62", className))
				}
			}
			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{className}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 {
				t.Fatalf("expected one suite: %+v", run.Summary())
			}
			found := map[string]string{}
			for _, result := range run.Suites[0].Cases {
				if result.Problem == nil {
					t.Errorf("%s unexpectedly passed", result.MethodName)
					continue
				}
				name := result.Problem.Type
				if !strings.Contains(name, ".") {
					name = "System." + name
				}
				// The native rows are test-result messages; Problem.Message keeps
				// the raw exception text.
				found[strings.ToLower(result.MethodName)] = name + ": " + result.Problem.ResultMessage()
			}
			n := 0
			for _, row := range rows[1:] {
				if row[0] != api {
					continue
				}
				n++
				t.Run(row[2], func(t *testing.T) {
					var want string
					if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
						t.Fatal(err)
					}
					if got := found[strings.ToLower(row[2])]; got != want {
						t.Fatalf("native=%q; Glade=%q", want, got)
					}
				})
			}
			if n != 6 {
				t.Fatalf("native rows: %d", n)
			}
		})
	}
}
