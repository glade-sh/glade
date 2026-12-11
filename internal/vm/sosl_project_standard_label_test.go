package vm

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestSOSLSearchesProjectStandardObjectLabel(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "Communities", "NetworksEnabled", "Quotes"})
	storage.EnsureStandardObject(&org, "Case")
	object := org.Objects["Case"]
	object.Definition.Label = "Project Cases"
	org.Objects["Case"] = object
	machine := New(nil)
	machine.SetOrg(&org)
	got := entityDefinitionSearchNames(t, machine, "FIND 'Project Cases' RETURNING EntityDefinition(QualifiedApiName)")
	if !slices.Equal(got, []string{"Case"}) {
		t.Fatalf("Project Cases returned %v, want Case", got)
	}
	got = entityDefinitionSearchNames(t, machine, "FIND 'Cont*' RETURNING EntityDefinition(QualifiedApiName) LIMIT 1")
	if !slices.Equal(got, []string{"Contract"}) {
		t.Fatalf("Cont* first row = %v, want Contract", got)
	}
}

func TestSOSLStandardObjectLabelEqualToAPIName(t *testing.T) {
	for _, tc := range []struct{ label, term string }{
		{label: "Product2", term: "Product2"},
		{label: "", term: "Product"},
	} {
		t.Run(tc.term, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "Communities", "NetworksEnabled", "Quotes"})
			storage.EnsureStandardObject(&org, "EntityDefinition")
			storage.EnsureStandardObject(&org, "Product2")
			object := org.Objects["Product2"]
			object.Definition.Label = tc.label
			org.Objects["Product2"] = object
			machine := New(nil)
			machine.SetOrg(&org)

			assertEntityDefinitionSearchRoutes(t, machine, tc.term, " RETURNING EntityDefinition(QualifiedApiName)", `
				System.assertEquals(1, rows.size());
				System.assertEquals('Product2', rows[0].get('QualifiedApiName'));`)
		})
	}
}
