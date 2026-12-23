package sema

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const auraScopeVersionMessage = "Annotation property, scope on AuraEnabled, must be in version 55 or higher"

// NATIVE internal/sema/testdata/conformance/aura-enabled-properties/org.tsv
// saved class deployments at API 50.0-68.0.
func TestAuraEnabledPropertiesNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/aura-enabled-properties"
	data, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ ID, Source string }
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	sources := map[string]string{}
	for _, c := range cases {
		sources[c.ID] = c.Source
	}
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for i, row := range rows[1:] {
		id, api, compiled, message := row[0], row[1], row[2] == "true", row[3]
		seen[id] = true
		t.Run(id+"/"+api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{id + ".cls": sources[id]}, api)
			if compiled {
				if result.HasErrors() {
					t.Fatalf("org.tsv:%d: native deployed; Glade %+v", i+2, result.Diagnostics)
				}
				return
			}
			if len(result.Diagnostics) == 0 || result.Diagnostics[0].Message != message {
				t.Fatalf("org.tsv:%d: native %q; Glade %+v", i+2, message, result.Diagnostics)
			}
			// Glade reports errors in the declaration at the annotation.
			if strings.Contains(message, "require at least one") || strings.Contains(message, "prefix 'get'") || strings.Contains(message, "is not allowed on") {
				return
			}
			line, _ := strconv.Atoi(row[4])
			column, _ := strconv.Atoi(row[5])
			if r := result.Diagnostics[0].Range; r == nil || r.Start.Line != line || r.Start.Column != column {
				t.Fatalf("org.tsv:%d: native position %d:%d; Glade %+v", i+2, line, column, r)
			}
		})
	}
	if len(seen) != len(cases) {
		t.Fatalf("%d cases, %d with native rows", len(cases), len(seen))
	}
}
