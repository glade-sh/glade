package storage

import "testing"

func TestUndeclaredPrefixReadsLocalNames(t *testing.T) {
	item := ObjectDefinition{APIName: "Item__c", Fields: map[string]Field{"Code__c": {APIName: "Code__c"}, "lib__Only__c": {APIName: "lib__Only__c"}}}
	for _, tc := range []struct {
		declared            []string
		name, object, field string
	}{
		{nil, "pkg", "Item__c", "Code__c"},
		{[]string{"other"}, "PKG", "Item__c", "Code__c"},
		{[]string{"Pkg"}, "pkg", "", ""},
	} {
		org := NewOrgState()
		org.Objects["Item__c"] = ObjectState{Definition: item}
		org.Objects["lib__Note__c"] = ObjectState{Definition: ObjectDefinition{APIName: "lib__Note__c"}}
		org.Metadata.DeclaredPackages = tc.declared
		if got, _ := ResolveObjectName(org, tc.name+"__Item__c"); got != tc.object {
			t.Errorf("declared %q: object %q, want %q", tc.declared, got, tc.object)
		}
		if got, _ := ResolveQueryFieldName(&org, item, tc.name+"__Code__c"); got != tc.field {
			t.Errorf("declared %q: field %q, want %q", tc.declared, got, tc.field)
		}
		// Another package's name is no local name, and a path has its own object.
		if got, ok := ResolveObjectName(org, tc.name+"__Note__c"); ok {
			t.Errorf("read %q of another package", got)
		}
		for _, field := range []string{"__Only__c", "__Missing__c"} {
			if got, ok := ResolveQueryFieldName(&org, item, tc.name+field); ok {
				t.Errorf("%s read %q", field, got)
			}
		}
		if got, ok := ResolveQueryFieldName(&org, item, "Parent."+tc.name+"__Code__c"); ok {
			t.Errorf("path read %q", got)
		}
		if got, ok := ResolveObjectName(org, "sobjectfieldmap:"+tc.name+"__Item__c"); ok {
			t.Errorf("an internal mark read %q", got)
		}
	}
}

// v0.5.4 found no object of a project with a namespace of its own under
// another prefix.
func TestUndeclaredPrefixLeavesNamespacedProjectAlone(t *testing.T) {
	org := NewOrgState()
	org.Namespace = "own"
	org.Objects["own__Item__c"] = ObjectState{Definition: ObjectDefinition{APIName: "own__Item__c"}}
	if got, ok := ResolveObjectName(org, "pkg__Item__c"); ok {
		t.Errorf("pkg__Item__c read %q", got)
	}
	field := ObjectDefinition{APIName: "Account", Fields: map[string]Field{"own__Code__c": {APIName: "own__Code__c"}}}
	if got, ok := ResolveQueryFieldName(&org, field, "pkg__Code__c"); ok {
		t.Errorf("pkg__Code__c read %q", got)
	}
	for _, name := range []string{"Item__c", "own__Item__c"} {
		if got, _ := ResolveObjectName(org, name); got != "own__Item__c" {
			t.Errorf("%s read %q", name, got)
		}
	}
}

// Glade marks a value of a describe result with the name of its object behind
// a word and a colon. Such a mark is no custom name under a package prefix.
func TestMarkOfAValueHasNoPackagePrefix(t *testing.T) {
	org := NewOrgState()
	org.Objects["Item__c"] = ObjectState{Definition: ObjectDefinition{APIName: "Item__c"}}
	for _, namespace := range []string{"", "acme"} {
		org.Namespace = namespace
		for _, mark := range []string{"sobjectfieldmap:acme__Item__c", "sobject-populated-fields:pkg__Item__c", "pkg ns__Item__c", ":__Item__c"} {
			if got, ok := ResolveObjectName(org, mark); ok {
				t.Errorf("namespace %q: %q is read as %s", namespace, mark, got)
			}
			if got, ok := org.UndeclaredLocalName(mark); ok {
				t.Errorf("namespace %q: %q has the local name %s", namespace, mark, got)
			}
		}
		if got, ok := ResolveObjectName(org, "p2_kg__Item__c"); !ok || got != "Item__c" {
			t.Errorf("namespace %q: a prefix with a digit and an underscore reads %q %t", namespace, got, ok)
		}
	}
}

// Formulas, workflow and flows ask the definition alone.
func TestDefinitionKnowsDeclaredPrefixes(t *testing.T) {
	plain := ObjectDefinition{APIName: "Item__c", Fields: map[string]Field{"Code__c": {APIName: "Code__c"}, "lib__Only__c": {APIName: "lib__Only__c"}}}
	org := NewOrgState()
	org.SetSourceNamespaces([]string{"Sub"})
	org.Metadata.DeclaredPackages = []string{"Lib"}
	marked := org.WithDeclaredPrefixes(plain)
	for _, tc := range []struct {
		definition ObjectDefinition
		name, want string
	}{
		{marked, "pkg__Code__c", "Code__c"}, {marked, "PKG__CODE__C", "Code__c"},
		{marked, "lib__Code__c", ""}, {marked, "sub__Code__c", ""}, {marked, "mark:pkg__Code__c", ""},
		{marked, "Parent.pkg__Code__c", ""}, {marked, "pkg__Only__c", ""},
		{plain, "pkg__Code__c", ""},
	} {
		if got, ok := ResolveFieldName(tc.definition, "", tc.name); got != tc.want || ok != (tc.want != "") {
			t.Errorf("%s = %q, %t, want %q", tc.name, got, ok, tc.want)
		}
	}
	project := NewOrgState()
	project.Objects["Item__c"] = ObjectState{Definition: marked}
	saved := NewOrgState()
	saved.Objects["Item__c"] = ObjectState{Definition: plain}
	if saved.SameSourceNamespaces(project) {
		t.Error("an older database is not refreshed")
	}
	saved.CopySourceNamespaces(project)
	if got, _ := ResolveFieldName(saved.Objects["Item__c"].Definition, "", "pkg__Code__c"); got != "Code__c" {
		t.Errorf("after the refresh pkg__Code__c = %q", got)
	}
}

// A project that declares another package gives every object of the org the new
// list, also one that only the org still has. An object of no project has none.
func TestCopySourceNamespacesLeavesNoOlderList(t *testing.T) {
	definition := ObjectDefinition{APIName: "Item__c", Fields: map[string]Field{"Code__c": {APIName: "Code__c"}}}
	org := NewOrgState()
	for _, name := range []string{"Item__c", "Gone__c"} {
		definition.APIName = name
		org.Objects[name] = ObjectState{Definition: org.WithDeclaredPrefixes(definition)}
	}
	definition.APIName = "Loose__c"
	org.Objects["Loose__c"] = ObjectState{Definition: definition}
	before := org.Objects
	for _, step := range []struct {
		declared []string
		want     string
	}{{[]string{"pkg"}, ""}, {nil, "Code__c"}, {[]string{"other"}, "Code__c"}} {
		project := NewOrgState()
		project.Metadata.DeclaredPackages = step.declared
		definition.APIName = "Item__c"
		project.Objects["Item__c"] = ObjectState{Definition: project.WithDeclaredPrefixes(definition)}
		org.CopySourceNamespaces(project)
		if !org.SameSourceNamespaces(project) {
			t.Errorf("declared %q: the lists differ", step.declared)
		}
		for name, want := range map[string]string{"Item__c": step.want, "Gone__c": step.want, "Loose__c": ""} {
			if got, _ := ResolveFieldName(org.Objects[name].Definition, "", "pkg__Code__c"); got != want {
				t.Errorf("declared %q: %s gives %q, want %q", step.declared, name, got, want)
			}
		}
	}
	if got, _ := ResolveFieldName(before["Item__c"].Definition, "", "pkg__Code__c"); got != "Code__c" {
		t.Error("the earlier object map was changed in place")
	}
}
