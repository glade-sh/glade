package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestFieldTokenSourceVersionNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/schema_collection_boundaries/field-token-source-version"
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 3 {
		t.Fatalf("native rows: %d, %v", len(rows), err)
	}
	// Isolate the captured default Developer shape from repository config.
	root := t.TempDir()
	copyDiskRuntimeScopeProject(t, dir, root)
	writeFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: []\n")
	index := loadTestIndex(t, root)
	if !slices.Contains(index.OrgShapeFeatures, project.PlainDeveloperDescribeShape) {
		t.Fatalf("field-token fixture requires the plain Developer org shape, got %v", index.OrgShapeFeatures)
	}
	for _, row := range rows[1:] {
		t.Run(row[2], func(t *testing.T) {
			run := Run(index, Options{SelectedClasses: []string{row[0]}, SelectedMethod: row[1], NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing token observation: %+v", run)
			}
			want := "G4TAIL:" + row[3] + ":END"
			if message := run.Suites[0].Cases[0].Problem.Message; !strings.HasSuffix(message, want) {
				t.Fatalf("Glade %q, native %q", message, want)
			}
		})
	}
}
