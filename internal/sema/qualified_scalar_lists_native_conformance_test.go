package sema

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestQualifiedScalarListsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/qualified-scalar-lists"
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 39 {
		t.Fatalf("native rows: %d, %v", len(rows), err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		api, route := row[0], row[1]
		t.Run(route+"/"+api, func(t *testing.T) {
			var result Result
			if route == "anonymous" {
				index := typesys.Build(project.Project{Root: t.TempDir(), SourceAPIVersion: api}, schema.Schema{})
				result = AnalyzeAnonymous(index, string(body), api)
			} else {
				source := "@IsTest private class ScalarListProbe { @IsTest static void probe() {\n" + string(body) + "\n} }"
				result = analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"ScalarListProbe.cls": source}, api)
			}
			messages := make(map[string]bool)
			for _, item := range result.Diagnostics {
				messages[item.NativeMessage] = true
				messages[item.Message] = true
			}
			for _, expected := range strings.Split(row[2], "; ") {
				if !messages[expected] {
					t.Errorf("missing %q in %v", expected, result.Diagnostics)
				}
			}
		})
	}
}
