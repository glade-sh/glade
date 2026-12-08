package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupInsertRowRefusalNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/setup_insert_row_refusal"
	data, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) != 49 || lines[0] != "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue" {
		t.Fatalf("unexpected native matrix: %d lines", len(lines))
	}
	// One project per deployed API, owned by the parent test.
	roots := map[string]string{}
	project := func(api string) string {
		if root, ok := roots[api]; ok {
			return root
		}
		root := t.TempDir()
		source := filepath.Join(fixture, "project")
		err := filepath.WalkDir(source, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			rel, err := filepath.Rel(source, path)
			if err != nil {
				return err
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			text := strings.ReplaceAll(string(body), "__API__", api)
			if rel == "sfdx-project.json" {
				text = strings.ReplaceAll(text, "62.0", api)
			}
			writeFile(t, filepath.Join(root, rel), text)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		roots[api] = root
		return root
	}
	for number, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 9 || row[3] == "" || strings.HasPrefix(row[8], "tainted") {
			t.Fatalf("org.tsv:%d: unusable native row", number+2)
		}
		id, api, route := row[0], row[1], row[2]
		name, _, _ := strings.Cut(id, "-")
		_, native, ok := strings.Cut(strings.ReplaceAll(row[5], "&#124;", "|"), "OBS|")
		if !ok {
			t.Fatalf("org.tsv:%d: no observation", number+2)
		}
		// NATIVE partial list insert with setup rows setup_insert_row_refusal/org.tsv:<line> <route> <api>
		if route == "anonymous" {
			// internal/gladecli runs the anonymous rows through glade exec.
			continue
		}
		root := project(api)
		t.Run(id+"/"+api, func(t *testing.T) {
			index := loadTestIndex(t, root)
			var got string
			switch route {
			case "istest":
				run := Run(index, Options{SelectedClasses: []string{name + "Test"}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("missing observation: %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				if _, got, ok = strings.Cut(problem.Message, "OBS|"); !ok || problem.Type != "System.AssertException" {
					t.Fatalf("%s: %s", problem.Type, problem.Message)
				}
			default:
				t.Fatalf("org.tsv:%d: unexpected route %q", number+2, route)
			}
			if got != native {
				t.Fatalf("org.tsv:%d %s %s\nnative: %s\nGlade:  %s", number+2, route, api, native, got)
			}
		})
	}
}
