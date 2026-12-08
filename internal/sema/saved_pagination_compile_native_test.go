package sema

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestSavedPaginationNativeCompile(t *testing.T) {
	const evidence = "internal/apextest/testdata/conformance/g2p_saved_pagination"
	fixtures := filepath.Join("..", "..", evidence)
	data, err := os.ReadFile(filepath.Join(fixtures, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Scopes map[string]string
		Bodies map[string]string
		Probes map[string][]string
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	org, err := os.Open(filepath.Join(fixtures, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer org.Close()
	reader := csv.NewReader(org)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 || !slices.Equal(rows[0], []string{"ledger_row", "case", "class", "api", "route", "outcome", "diagnostic"}) {
		t.Fatal("invalid native compilation table header")
	}
	type observation struct {
		name, source, outcome, diagnostic, citation string
	}
	byAPI := make(map[string]map[string]observation)
	for i, row := range rows[1:] {
		ledger, form, class, api, route, outcome, nativeDiagnostic := row[0], row[1], row[2], row[3], row[4], row[5], row[6]
		scope, expression, _ := strings.Cut(form, "-")
		body, ok := source.Bodies[expression]
		if !ok || source.Scopes[scope] == "" || !slices.Contains(source.Probes[ledger], form) || route != "saved-ApexClass" {
			t.Fatalf("unknown saved-class case in native row %d: %v", i+2, row)
		}
		if outcome != "compiled" && outcome != "rejected" || (outcome == "rejected") != (nativeDiagnostic != "") {
			t.Fatalf("invalid native compilation outcome in row %d: %v", i+2, row)
		}
		if expression == "accept" && outcome != "compiled" ||
			expression == "reject" && (outcome != "rejected" || !strings.Contains(strings.ToLower(nativeDiagnostic), "getpaginationcursor")) {
			t.Fatalf("failed native control at row %d: %v", i+2, row)
		}
		if byAPI[api] == nil {
			byAPI[api] = make(map[string]observation)
		}
		key := ledger + "/" + form
		if _, ok := byAPI[api][key]; ok {
			t.Fatalf("repeated native case %s at API %s", key, api)
		}
		apex := strings.NewReplacer("PROBE_CLASS", class, "PROBE_BODY", body).Replace(source.Scopes[scope])
		byAPI[api][key] = observation{
			name: class, source: apex, outcome: outcome, diagnostic: nativeDiagnostic,
			citation: fmt.Sprintf("NATIVE %s %s/org.tsv:%d %s %s", outcome, evidence, i+2, route, api),
		}
	}
	if len(byAPI) != 19 {
		t.Fatalf("captured %d API versions, want 19", len(byAPI))
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			var files []string
			observations := make(map[string]observation)
			for ledger, forms := range source.Probes {
				for _, form := range forms {
					row, ok := byAPI[api][ledger+"/"+form]
					if !ok {
						t.Fatalf("missing native capture for %s %s at %s", ledger, form, api)
					}
					path := filepath.Join(root, row.name+".cls")
					if _, ok := observations[path]; ok {
						t.Fatalf("duplicate native class %s", row.name)
					}
					writeSemaFile(t, path, row.source)
					writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
					observations[path] = row
					files = append(files, path)
				}
			}
			slices.Sort(files)
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: files}, schema.Schema{})
			result := Analyze(index)
			errors := make(map[string][]diagnostic.Diagnostic)
			for _, issue := range result.Diagnostics {
				if issue.Severity != diagnostic.Error {
					continue
				}
				if _, ok := observations[issue.File]; !ok {
					t.Fatalf("diagnostic outside captured sources: %v", issue)
				}
				errors[issue.File] = append(errors[issue.File], issue)
			}
			for _, path := range files {
				row := observations[path]
				t.Run(row.name, func(t *testing.T) {
					t.Log(row.citation)
					if (len(errors[path]) == 0) != (row.outcome == "compiled") {
						t.Fatalf("%s: %s; Glade diagnostics %v", row.citation, row.diagnostic, errors[path])
					}
					if row.outcome == "rejected" && (len(errors[path]) != 1 || errors[path][0].NativeMessage != row.diagnostic) {
						t.Fatalf("%s: want %q; Glade diagnostics %v", row.citation, row.diagnostic, errors[path])
					}
				})
			}
		})
	}
}
