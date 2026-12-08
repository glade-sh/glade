package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The Knowledge-enabled Apex replay observes a null label for the standard
// Knowledge__kav picklist entry at APIs 62.0, 67.0 and 68.0.
func TestKnowledgePicklistApexDescribeNativeConformance(t *testing.T) {
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		for _, route := range []string{"anonymous", "isTest"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				program, err := CompileAnonymousWithOptions(`
Boolean found = false;
for (Schema.PicklistEntry entry : Schema.SObjectType.ListView.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) {
    if (entry.getValue() == 'Knowledge__kav') {
        System.assertEquals(null, entry.getLabel());
        System.assertEquals(true, entry.isActive());
        System.assertEquals(false, entry.isDefaultValue());
        found = true;
    }
}
System.assert(found);
`, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := storage.NewOrgState()
				storage.ApplyOrgShape(&org, []string{"Knowledge", "KnowledgeEnabled"})
				storage.EnsureStandardObject(&org, "ListView")
				machine := New(nil)
				machine.SetOrg(&org)
				if route == "isTest" {
					machine.EnableTestContext()
					_, err = machine.ExecuteTestInClass(program, "KnowledgeDescribeTest")
				} else {
					_, err = machine.Execute(program)
				}
				if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// The anonymous Name.Type rows in knowledge_entity_picklists/org.tsv omit both
// Knowledge entries at API 68.0 in the enabled, control and currency shapes.
func TestKnowledgeNameTypeAnonymousNativeConformance(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
List<String> articles = new List<String>();
for (Schema.PicklistEntry entry : Schema.SObjectType.Name.fields.getMap().get('Type').getDescribe().getPicklistValues()) {
    if (entry.getValue() == 'Knowledge__ka' || entry.getValue() == 'Knowledge__kav') {
        articles.add(entry.getValue());
    }
}
System.assertEquals(0, articles.size(), String.join(articles, ','));
`, CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	for shape, features := range map[string][]string{
		"control":  nil,
		"currency": {"MultiCurrency"},
		"enabled":  {"Knowledge", "KnowledgeEnabled"},
	} {
		t.Run(shape, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyOrgShape(&org, features)
			storage.EnsureStandardObject(&org, "Name")
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestKnowledgeNameTypeAnonymousPreservesStoredLabel(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
List<String> labels = new List<String>();
for (Schema.PicklistEntry entry : Schema.SObjectType.Name.fields.getMap().get('Type').getDescribe().getPicklistValues()) {
    if (entry.getValue() == 'Knowledge__kav') {
        labels.add(entry.getLabel());
    }
}
System.assertEquals(1, labels.size());
System.assertEquals('Legacy label', labels[0]);
`, CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	for shape, features := range map[string][]string{
		"control":  nil,
		"currency": {"MultiCurrency"},
		"enabled":  {"Knowledge", "KnowledgeEnabled"},
	} {
		t.Run(shape, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyOrgShape(&org, features)
			storage.EnsureStandardObject(&org, "Name")
			object := org.Objects["Name"]
			object.Definition = object.Definition.Clone()
			field := object.Definition.Fields["Type"]
			field.PicklistValues = []storage.PicklistValue{{Value: "Knowledge__kav", Label: "Legacy label", Active: true}}
			object.Definition.Fields["Type"] = field
			org.Objects["Name"] = object
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A Knowledge__kav entry the org stores on Name.Type with a blank label and
// inactive/default facets is not one of the catalog's entries. Anonymous Apex
// listed it at 9ac0d7e264 with the value as its label, and still does; only
// entries the catalog supplied are omitted.
func TestKnowledgeNameTypeAnonymousKeepsStoredBlankLabelEntry(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
Integer kav = 0;
for (Schema.PicklistEntry entry : Schema.SObjectType.Name.fields.getMap().get('Type').getDescribe().getPicklistValues()) {
    if (entry.getValue() == 'Knowledge__kav') {
        kav++;
        System.assertEquals('Knowledge__kav', entry.getLabel());
        System.assertEquals(false, entry.isActive());
        System.assertEquals(true, entry.isDefaultValue());
    }
    System.assertNotEquals('Knowledge__ka', entry.getValue());
}
System.assertEquals(1, kav);
`, CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	stored := storage.PicklistValue{Value: "Knowledge__kav", Default: true}
	for shape, features := range map[string][]string{
		"control":  nil,
		"currency": {"MultiCurrency"},
		"enabled":  {"Knowledge", "KnowledgeEnabled"},
	} {
		for _, layout := range []string{"only-stored", "among-catalog"} {
			t.Run(shape+"/"+layout, func(t *testing.T) {
				org := storage.NewOrgState()
				storage.ApplyOrgShape(&org, features)
				storage.EnsureStandardObject(&org, "Name")
				object := org.Objects["Name"]
				object.Definition = object.Definition.Clone()
				field := object.Definition.Fields["Type"]
				if field.PicklistValuesConfigured {
					t.Fatal("the stored entry must be unconfigured")
				}
				if layout == "only-stored" {
					field.PicklistValues = []storage.PicklistValue{stored}
				} else {
					values := append([]storage.PicklistValue(nil), field.PicklistValues...)
					replaced := false
					for i := range values {
						if values[i].Value == stored.Value {
							values[i], replaced = stored, true
						}
					}
					if !replaced {
						t.Fatal("catalog Name.Type has no Knowledge__kav entry to replace")
					}
					field.PicklistValues = values
				}
				object.Definition.Fields["Type"] = field
				org.Objects["Name"] = object
				machine := New(nil)
				machine.SetOrg(&org)
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
