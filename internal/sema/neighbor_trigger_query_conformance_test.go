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

const neighborNamespacedField = "g5reed__Missing__c"

func readNeighborFieldRows(t *testing.T, probe string) [][]string {
	t.Helper()
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "namespaced_standard_field_soql", "neighbor-probes-r3-g5", probe, "org.tsv")
	file, err := os.Open(fixture)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("empty or invalid native rows: %v", err)
	}
	return rows[1:]
}

func neighborFieldSchema() schema.Schema {
	shape := queryDiagnosticSchema()
	shape.Objects[0].Fields = append(shape.Objects[0].Fields,
		schema.Field{Name: "ParentId", Type: "Lookup", RelationshipName: "Parent", ReferenceTo: []string{"Account"}})
	return shape
}

func neighborFieldIndex() typesys.Index {
	return typesys.Index{Project: typesys.ProjectInfo{PackageFieldsNarrow: true}, Objects: neighborFieldSchema().Objects}
}

func TestTriggerInlineSOQLNativeConformance(t *testing.T) {
	queries := map[string]string{
		"order":  "SELECT Id FROM Account ORDER BY " + neighborNamespacedField,
		"parent": "SELECT Account." + neighborNamespacedField + " FROM Contact",
		"select": "SELECT " + neighborNamespacedField + " FROM Account",
		"where":  "SELECT Id FROM Account WHERE " + neighborNamespacedField + " = null",
	}
	for _, row := range readNeighborFieldRows(t, "39") {
		variant := strings.Split(row[0], "_")[1]
		t.Run(variant+"/"+row[1], func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "QueryProbe.trigger")
			source := "trigger QueryProbe on Account (before insert) { System.debug([" + queries[variant] + "]); }"
			writeSemaFile(t, path, source)
			writeSemaFile(t, path+"-meta.xml", "<ApexTrigger><apiVersion>"+row[1]+"</apiVersion><status>Active</status></ApexTrigger>")
			index := typesys.Build(project.Project{Root: root, ApexFiles: []string{path}}, neighborFieldSchema())
			index.Project.PackageFieldsNarrow = true
			result := Analyze(index)
			for _, diagnostic := range result.Diagnostics {
				if diagnostic.File == path && diagnostic.Code == "GLADESEMA_QUERY_FIELD" && strings.Contains(diagnostic.Message, neighborNamespacedField) {
					return
				}
			}
			t.Fatalf("native %s; Glade diagnostics %#v", row[5], result.Diagnostics)
		})
	}
}
