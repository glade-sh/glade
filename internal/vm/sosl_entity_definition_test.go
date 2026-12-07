package vm

import (
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/sosl"
	"github.com/glade-sh/glade/internal/storage"
)

// The plain Developer captures at APIs 50–68 sort QualifiedApiName after
// LIMIT. Compare the entire returned group without asserting its internal order.
func TestSOSLEntityDefinitionLabelWindows(t *testing.T) {
	org := storage.NewOrgState()
	org.EnableStandardSpreadSource()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
	org.Objects["Probe__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Probe__c", Label: "Probe Item"}}
	machine := New(nil)
	machine.SetOrg(&org)
	for _, tc := range []struct{ term, names string }{
		{"Quote*", "QuoteTemplateRichTextData"},
		{"Account*", "Account AccountChangeEvent AccountCleanInfo AccountCleanInfoChangeEvent AccountContactRole AccountContactRoleChangeEvent AccountFeed AccountHistory AccountPartner AccountShare"},
		{"acc*", "AcceptedEventRelation Account AccountChangeEvent AccountCleanInfo AccountCleanInfoChangeEvent AccountContactRole AccountContactRoleChangeEvent AccountFeed AccountHistory AccountPartner AccountShare WorkAccess WorkAccessChangeEvent WorkAccessShare"},
		{"Cont*", "Contact ContactChangeEvent ContactFeed ContactHistory ContactShare ContentDocument ContentVersion ContentVersionChangeEvent ContentVersionHistory Contract ContractChangeEvent ContractContactRole ContractFeed ContractHistory ContractStatus"},
		{"pro*", "ProcessDefinition ProcessInstance ProcessInstanceChangeEvent ProcessInstanceHistory ProcessInstanceStep ProcessInstanceStepChangeEvent ProcessNode Product2 Product2ChangeEvent Product2Feed Product2History ProductEntitlementTemplate ProductServiceCampaignItemStatus ProductServiceCampaignStatus Profile"},
		{"Probe Item", "Probe__c"},
	} {
		t.Run(tc.term, func(t *testing.T) {
			names := entityDefinitionSearchNames(t, machine, "FIND '"+tc.term+"' IN ALL FIELDS RETURNING EntityDefinition(Label, QualifiedApiName) LIMIT 15")
			slices.Sort(names)
			if !slices.Equal(names, strings.Fields(tc.names)) {
				t.Errorf("got %v, want %s", names, tc.names)
			}
		})
	}

	// The custom object lies outside the captured prefix window. WHERE and
	// explicit ordering can still select it ahead of a standard entity.
	names := entityDefinitionSearchNames(t, machine, "FIND 'pro*' RETURNING EntityDefinition(QualifiedApiName WHERE QualifiedApiName IN ('Probe__c', 'Product2') ORDER BY QualifiedApiName ASC LIMIT 1)")
	if !slices.Equal(names, []string{"Probe__c"}) {
		t.Fatalf("ordered search returned %v", names)
	}
}

func TestSOSLEntityDefinitionPreservesExplicitMetadata(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
	storage.EnsureStandardObject(&org, "EntityDefinition")
	machine := New(nil)
	machine.SetOrg(&org)
	names := entityDefinitionSearchNames(t, machine, "FIND 'Quote Template Rich Text Data' RETURNING EntityDefinition(QualifiedApiName)")
	if !slices.Equal(names, []string{"QuoteTemplateRichTextData"}) {
		t.Fatalf("search with default label returned %v", names)
	}

	entities := org.Objects["EntityDefinition"]
	entities.PutRecord("template-row", storage.Record{
		ID: "template-row", Object: "EntityDefinition", Fields: map[string]storage.Value{
			"QualifiedApiName": storage.StringValue("QuoteTemplateRichTextData"),
			"Label":            storage.StringValue("Quote Template Override"),
		},
	})
	org.Objects["EntityDefinition"] = entities
	names = entityDefinitionSearchNames(t, machine, "FIND 'Quote*' RETURNING EntityDefinition(QualifiedApiName)")
	if !slices.Equal(names, []string{"QuoteTemplateRichTextData"}) {
		t.Fatalf("search with explicit entity returned %v", names)
	}
	names = entityDefinitionSearchNames(t, machine, "FIND 'Quote Template Override' RETURNING EntityDefinition(QualifiedApiName)")
	if !slices.Equal(names, []string{"QuoteTemplateRichTextData"}) {
		t.Fatalf("search with explicit label returned %v", names)
	}
}

func entityDefinitionSearchNames(t *testing.T, machine *VM, queryText string) []string {
	t.Helper()
	query, err := sosl.Parse(queryText)
	if err != nil {
		t.Fatal(err)
	}
	groups, err := machine.executeSOSLQuery(query, accessLevelValue("SYSTEM_MODE"))
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 {
		t.Fatalf("got %d groups, want 1", len(groups))
	}
	var names []string
	for _, row := range groups[0].Rows.List {
		names = append(names, row.Fields["QualifiedApiName"].Text)
	}
	return names
}
