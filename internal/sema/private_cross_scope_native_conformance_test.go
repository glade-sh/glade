package sema

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestPrivateCrossScopeNeighborsNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/conformance/private_cross_scope/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil || len(rows) != 1+19*4 {
		t.Fatalf("invalid native matrix: %v", err)
	}
	for _, row := range rows[1:] {
		if len(row) != 4 || row[3] != "true" {
			t.Fatalf("invalid native row: %v", row)
		}
		t.Run(row[0]+"/"+row[1]+"/"+row[2], func(t *testing.T) {
			root := t.TempDir()
			parent := filepath.Join(root, "ReviewPrivateParent.cls")
			writeSemaFile(t, parent, `public virtual class ReviewPrivateParent { private String tag() { return 'base'; } }`)
			p := project.Project{Root: root, SourceAPIVersion: row[0], ApexFiles: []string{parent}}
			body := `class ReviewChild extends ReviewPrivateParent { ` + row[2] + ` String tag() { return 'leaf'; } }`
			if row[1] == "istest" {
				body = `@IsTest private class Probe { private class ReviewChild extends ReviewPrivateParent { ` + row[2] + ` String tag() { return 'leaf'; } } }`
				path := filepath.Join(root, "Probe.cls")
				writeSemaFile(t, path, body)
				p.ApexFiles = append(p.ApexFiles, path)
			}
			index := typesys.Build(p, schema.Schema{})
			var result Result
			if row[1] == "anonymous" {
				result = analyzeCapturedAnonymousDeclarations(t, row[0], index, map[string]string{"ReviewChild.cls": body})
			} else {
				result = Analyze(index)
			}
			if result.HasErrors() {
				t.Fatalf("native compiled; diagnostics: %#v", result.Diagnostics)
			}
		})
	}
}
