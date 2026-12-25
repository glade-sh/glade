package project

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Looking for the word first names the record types and roles the patterns
// find on the stripped source, for every Apex source of the test data and for
// sources where the word is written in other ways.
func TestSetupReferencesAreThoseOfThePatterns(t *testing.T) {
	sources := []string{
		"class A { Object o = [SELECT Id FROM Account WHERE RECORDTYPE.DeveloperName = 'Partner']; }",
		"class A { Object o = [SELECT Id FROM recordtype WHERE SObjectType = 'Case' AND Name = 'Phone']; }",
		"class A { Id i = Schema.SObjectType.Account.getRecordTypeInfosByName().get('Big').getRecordTypeId(); }",
		"class A { Object o = [SELECT Id FROM U\u017FerRole WHERE DeveloperName = 'Head']; }",
		"class A { Object r = new USERROLE(Name = 'Lead'); }",
		"class A { // RecordType.Name = 'x' UserRole\n }",
		"class A { Object o = new User/**/Role(Name = 'Lead'); }",
	}
	roots, err := filepath.Glob("../*/testdata")
	if err != nil {
		t.Fatal(err)
	}
	for _, root := range append(roots, "../../testdata") {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if ext := filepath.Ext(path); err != nil || d.IsDir() || ext != ".cls" && ext != ".trigger" {
				return nil
			}
			if data, err := os.ReadFile(path); err == nil {
				sources = append(sources, string(data))
			}
			return nil
		})
	}
	types, roles := 0, 0
	for _, source := range sources {
		stripped := stripApexComments(source)
		gotTypes, gotRoles := setupReferences(source)
		wantTypes, wantRoles := recordTypeReferences(stripped), roleReferences(stripped)
		if len(gotTypes)+len(wantTypes) != 0 && !reflect.DeepEqual(gotTypes, wantTypes) || len(gotRoles)+len(wantRoles) != 0 && !reflect.DeepEqual(gotRoles, wantRoles) {
			t.Fatalf("got %v %v, want %v %v\n%.600s", gotTypes, gotRoles, wantTypes, wantRoles, source)
		}
		types, roles = types+len(wantTypes), roles+len(wantRoles)
	}
	if len(sources) < 5000 || types < 5 || roles < 3 {
		t.Fatalf("%d sources, %d record types, %d roles", len(sources), types, roles)
	}
}

// A source that holds neither word is not stripped and not searched.
func TestSetupReferencesSkipSourcesWithoutTheWords(t *testing.T) {
	source := strings.Repeat("public class Plain { void run(Account a) { a.Name = 'x'; } }\n", 500)
	if allocations := testing.AllocsPerRun(5, func() { setupReferences(source) }); allocations > 3 {
		t.Fatalf("%.0f allocations", allocations)
	}
}
