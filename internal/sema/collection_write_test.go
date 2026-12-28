package sema

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE internal/apextest/testdata/conformance/collection_conversions/org.tsv fieldMap, propertySet, addAllList anonymous 50,62,67,68
// NATIVE collection_views_more/org.tsv:970-985,1202-1297 istest 50,62,67,68
// NATIVE collection_views_last/org.tsv:2-129 istest 50,62,67,68
func TestCollectionAssignmentTargets(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "WriteTarget.cls")
	writeSemaFile(t, file, `public class WriteTarget {
        public Map<String,String> byText;
        public Set<String> texts { get; set; }
        public WriteTarget() {}
    }`)
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: []string{file}}, schema.Schema{})
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}
	for _, tc := range []struct{ body, want string }{
		{"List<Contact> a = new List<Contact>(); a.add([SELECT Id FROM Contact]);", ""},
		{"List<Contact> a = new List<Contact>(); Integer i=0; a.set(i, [SELECT Id FROM Contact]);", ""},
		{"List<Contact> a = new List<Contact>(); Integer i=0; a[i]=[SELECT Id FROM Contact];", ""},
		{"Map<Integer,Contact> m = new Map<Integer,Contact>(); m.put(2,[SELECT Id FROM Contact]);", ""},
		{"List<Decimal> d = new List<Decimal>(); d.deepClone();", "Operation only applies to SObject list types: List<Decimal>"},
		{"List<String> a = new List<String>(); if (!a.isEmpty()) a.deepClone();", "Operation only applies to SObject list types: List<String>"},
		{"List<WriteTarget> a = new List<WriteTarget>(); a.deepClone();", "Operation only applies to SObject list types: List<WriteTarget>"},
		{"List<SObject> a = new List<SObject>(); a.deepClone();", ""},
		{"List<Date> a = new List<Date>(); if (!a.isEmpty()) a.deepClone();", ""},
		{"List<Boolean> a = new List<Boolean>(); if (!a.isEmpty()) a.deepClone();", ""},
		{"List<Account> a = new List<Account>(); a.deepClone(true);", ""},
		{"List<Account> a = new List<Account>(); a.deepClone();", ""},
		{"Map<Id,String> ids = new Map<Id,String>(); new WriteTarget().byText = ids;", "Illegal assignment from Map<Id,String> to Map<String,String>"},
		{"Set<Id> ids = new Set<Id>(); new WriteTarget().texts = ids;", "Illegal assignment from Set<Id> to Set<String>"},
		{"List<String> out = new List<String>(); Set<Id> ids = new Set<Id>(); out.addAll(ids);", "Method does not exist or incorrect signature: void addAll(Set<Id>) from the type List<String>"},
		{"new WriteTarget().texts = new Set<String>();", ""},
		{"new WriteTarget().byText = new Map<String,String>();", ""},
		{"List<String> out = new List<String>(); out.addAll(new Set<String>());", ""},
		{"List<Long> out = new List<Integer>(); out.addAll(new Set<Long>{2L});", ""},
	} {
		result := AnalyzeAnonymous(index, tc.body, "67.0")
		if tc.want == "" {
			if result.HasErrors() {
				t.Errorf("%s: %v", tc.body, result.Diagnostics)
			}
		} else if !result.HasErrors() || len(result.Diagnostics) != 1 || result.Diagnostics[0].NativeMessage != tc.want {
			t.Errorf("%s: want %q, got %v", tc.body, tc.want, result.Diagnostics)
		}
	}
}
