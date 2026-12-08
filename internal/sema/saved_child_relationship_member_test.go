package sema

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// The saved Account child-property capture is in grid-retriage-int6/chunks/
// chunk-08.jsonl:1991-2009 at 5c5dde830e4d1d12ff5f9bb42af1484f826b1e01.
func TestSavedVersionedChildRelationshipMember(t *testing.T) {
	const source = `@IsTest private class Probe {
    @IsTest static void probe() {
insert new Account(Name='Relationship probe');
Account a=[SELECT Id,(SELECT Id FROM ContactPointOttSvcs LIMIT 1) FROM Account LIMIT 1];
System.debug(LoggingLevel.ERROR,'PROPERTY_ROW|'+String.valueOf(a.ContactPointOttSvcs.size()));
    }
}`
	for api := 50; api <= 68; api++ {
		version := fmt.Sprintf("%d.0", api)
		t.Run(version, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, version)
			found := 0
			for _, d := range result.Diagnostics {
				if d.NativeMessage == "Variable does not exist: ContactPointOttSvcs" {
					found++
					if !d.HasNativeTokenRange || d.Range == nil || d.Range.Start.Line != 5 || d.Range.Start.Column != 66 {
						t.Errorf("wrong child property location: %+v", d)
					}
				}
			}
			if api < 68 && (found != 1 || len(result.Diagnostics) != 2) || api == 68 && len(result.Diagnostics) != 0 {
				t.Errorf("unexpected diagnostics: %+v", result.Diagnostics)
			}
		})
	}
	// The same query and .size() receiver bind to an explicit project lookup at API 67.
	root := t.TempDir()
	path := filepath.Join(root, "Probe.cls")
	writeSemaFile(t, path, source)
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: []string{path}}, schema.Schema{Objects: []schema.Object{{
		Name: "OtherChild__c",
		Fields: []schema.Field{
			{Name: "Id", Type: "Id"},
			{Name: "Parent__c", Type: "Lookup", ReferenceTo: []string{"Account"}, ChildRelationshipName: "ContactPointOttSvcs"},
		},
	}}})
	if result := Analyze(index); len(result.Diagnostics) != 0 {
		t.Fatalf("declared child relationship rejected: %+v", result.Diagnostics)
	}
}
