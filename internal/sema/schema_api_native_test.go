package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestSchemaAPISourceNativeConformance(t *testing.T) {
	file, err := os.Open("../vm/testdata/conformance/g2-schema-api/org.tsv")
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
	checked := 0
	for _, row := range rows[1:] {
		probe, api, surface, object, field, present := row[0], row[1], row[2], row[3], row[4], row[5]
		if surface != "source" {
			continue
		}
		checked++
		for _, route := range []struct{ name, body string }{
			{"read", fmt.Sprintf("System.debug(row.%s);", field)},
			{"write", fmt.Sprintf("row.%s = null;", field)},
		} {
			t.Run(probe+"/"+api+"/"+field+"/"+route.name, func(t *testing.T) {
				root := t.TempDir()
				path := filepath.Join(root, "SchemaAPIProbe.cls")
				writeSemaFile(t, path, fmt.Sprintf("@IsTest private class SchemaAPIProbe { @IsTest static void observe() { %s row = new %s(); %s } }", object, object, route.body))
				index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
				result := Analyze(index)
				for _, diagnostic := range result.Diagnostics {
					if strings.Contains(diagnostic.Message, "Variable does not exist: "+field) && present == "false" {
						return
					}
				}
				if present == "false" || result.HasErrors() {
					t.Fatalf("native source membership %s, local diagnostics %v", present, result.Diagnostics)
				}
			})
		}
	}
	if checked == 0 {
		t.Fatal("no native source membership rows")
	}
}
