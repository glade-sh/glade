package playground

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The saved org of a workspace follows the packages of the workspace of today.
func TestMergeOrgSchemaTakesDeclaredPackages(t *testing.T) {
	project := func(packages ...string) storage.OrgState {
		org := storage.NewOrgState()
		org.Metadata.DeclaredPackages = packages
		org.Objects["Child__c"] = storage.ObjectState{Definition: org.WithDeclaredPrefixes(storage.ObjectDefinition{
			APIName: "Child__c", Fields: map[string]storage.Field{"Tag__c": {APIName: "Tag__c"}},
		})}
		return org
	}
	for _, step := range []struct {
		saved, now storage.OrgState
		own        bool
	}{{project(), project("pkg"), false}, {project("pkg"), project(), true}} {
		merged := mergeOrgSchema(step.saved, step.now)
		if _, ok := storage.ResolveObjectName(merged, "pkg__Child__c"); ok != step.own {
			t.Errorf("declared %q: object found %t", step.now.Metadata.DeclaredPackages, ok)
		}
		if _, ok := storage.ResolveFieldName(merged.Objects["Child__c"].Definition, "", "pkg__Tag__c"); ok != step.own {
			t.Errorf("declared %q: field found %t", step.now.Metadata.DeclaredPackages, ok)
		}
	}
}
