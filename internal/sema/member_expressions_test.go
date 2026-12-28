package sema

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE testdata/member_expressions/org.tsv:2-277 saved 50.0, 62.0, 67.0, 68.0
func TestMemberExpressionsNativeConformance(t *testing.T) {
	replayMemberExpressions(t, "member_expressions", 69)
}

// NATIVE testdata/member_expression_routes/org.tsv:2-69 anonymous and saved 50.0, 62.0, 67.0, 68.0
func TestMemberExpressionRoutesNativeConformance(t *testing.T) {
	replayMemberExpressions(t, "member_expression_routes", 17)
}

func replayMemberExpressions(t *testing.T, dir string, count int) {
	t.Helper()
	read := func(family, file string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("testdata", family, file))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	var classes, sources map[string]string
	if err := json.Unmarshal(read("member_expressions", "cases.json"), &classes); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(read(dir, "cases.json"), &sources); err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(read(dir, "org.tsv"))), "\n")[1:]
	if len(sources) != count || len(rows) != 4*len(sources) {
		t.Fatalf("%d classes, %d rows", len(sources), len(rows))
	}
	seen := make(map[string]bool)
	for _, line := range rows {
		row := strings.Split(line, "\t")
		name, api := row[0], row[1]
		key := name + "/" + api
		if seen[key] || sources[name] == "" {
			t.Fatalf("duplicate row or missing class: %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			route, outcome := "saved", row[2:]
			if len(row) == 5 {
				route, outcome = row[2], row[3:]
			}
			prefix := name + ": "
			var result Result
			switch route {
			case "saved":
				files := map[string]string{name + ".cls": sources[name]}
				for _, helper := range []string{"ChoiceBox", "UvnHost"} {
					if strings.Contains(sources[name], helper) {
						files[helper+".cls"] = classes[helper]
					}
				}
				result = analyzeDeclarationProjectWithAPIVersion(t, files, api)
			case "anonymous":
				prefix = ""
				root := t.TempDir()
				path := filepath.Join(root, "ChoiceBox.cls")
				writeSemaFile(t, path, classes["ChoiceBox"])
				index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
				if index.HasErrors() {
					t.Fatal(index.Diagnostics)
				}
				result = AnalyzeAnonymous(index, sources[name], api)
			default:
				t.Fatal(route)
			}
			if outcome[0] == "true" {
				if result.HasErrors() {
					t.Errorf("expected success, got %+v", result.Diagnostics)
				}
				return
			}
			if !result.HasErrors() || len(result.Diagnostics) != 1 || prefix+semaNativeDiagnosticText(result.Diagnostics[0]) != outcome[1] {
				t.Errorf("want %q, got %+v", outcome[1], result.Diagnostics)
			}
		})
	}
}
