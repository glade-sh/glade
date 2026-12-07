package apextest

import (
	"context"
	"encoding/csv"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The C0 ledger at a13a222a2 records these API 68 observations. The selected
// classes and dependency metadata match the retained administrator fixture.
func TestAdminStandardFieldGridNativeConformance(t *testing.T) {
	const sourceAPI = "68.0"
	const fixture = "testdata/conformance/admin_standard_field_grid/org.tsv"
	file, err := os.Open(fixture)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 6
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 29 || strings.Join(rows[0], ",") != "bucket,probe,source_api,class,method,assertion" {
		t.Fatalf("invalid native rows: %v", err)
	}
	observations := make(map[string][]string, len(rows)-1)
	for _, row := range rows[1:] {
		key := row[3] + "." + row[4]
		if row[2] != sourceAPI || observations[key] != nil {
			t.Fatalf("invalid source API or duplicate native case: %v", row[:5])
		}
		observations[key] = row
	}

	const project = "testdata/conformance/standard_custom_field_admin/project"
	root := t.TempDir()
	err = filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(project, path)
		if err != nil {
			return err
		}
		source := string(body)
		switch {
		case strings.HasSuffix(rel, ".cls-meta.xml"):
			source = strings.NewReplacer(">62.0<", ">68.0<", ">67.0<", ">68.0<").Replace(source)
		case rel == "sfdx-project.json":
			source = strings.Replace(source, `"sourceApiVersion":"67.0"`, `"sourceApiVersion":"68.0"`, 1)
		}
		writeFile(t, filepath.Join(root, rel), source)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, root)
	opts := Options{SelectedClasses: []string{"FlsTest62", "FlsTest67"}, NoDiskCache: true, Parallelism: 1}
	var cases []TestCase
	for _, candidate := range Discover(index, opts) {
		if observations[candidate.ClassName+"."+candidate.MethodName] != nil {
			cases = append(cases, candidate)
		}
	}
	if len(cases) != len(observations) {
		t.Fatalf("selected %d cases; captured %d", len(cases), len(observations))
	}
	run := RunCasesContext(context.Background(), index, opts, cases)
	if run.Summary().Total != len(observations) {
		t.Fatalf("unexpected suite result: %+v", run.Summary())
	}
	for _, suite := range run.Suites {
		for _, result := range suite.Cases {
			row := observations[suite.Name+"."+result.MethodName]
			if row == nil {
				t.Fatalf("unexpected case %s.%s", suite.Name, result.MethodName)
			}
			t.Run(row[3]+"/"+row[4], func(t *testing.T) {
				if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
					t.Fatalf("missing captured assertion: %+v", result.Problem)
				}
				if got := result.Problem.Message; got != row[5] {
					t.Fatalf("bucket %s, probe %s: native=%q; Glade=%q", row[0], row[1], row[5], got)
				}
			})
		}
	}
}
