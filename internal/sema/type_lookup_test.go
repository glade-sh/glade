package sema

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// has answers whether lookup finds a type, whichever layer holds it, and
// neither copies the type on the way.
func TestTypeMemberViewHasWhatItFinds(t *testing.T) {
	class := func(name, file string, dependency bool) typesys.TypeSymbol {
		return typesys.TypeSymbol{Kind: apexast.DeclarationClass, Name: name, LocalName: name, File: file, Dependency: dependency,
			Members: []typesys.MemberSymbol{{Kind: apexast.DeclarationField, Name: "own", Type: "Integer"}}}
	}
	index := typesys.Index{
		Types:   []typesys.TypeSymbol{class("Link", "Link.cls", false), class("Link.Inner", "Link.cls", false), class("Packaged", "package/Packaged.cls", true)},
		Objects: []schema.Object{{Name: "Thing__c", Fields: []schema.Field{{Name: "Size__c", Type: "Number"}}}},
	}
	names := []string{"Link", "LINK.inner", "Packaged", "Thing__c", "Account", "Math", "ApexPages.StandardController", "Missing", "Missing__c", "Link.Missing", "Thing__Share", ""}
	want := map[string]bool{"Link": true, "LINK.inner": true, "Packaged": true, "Thing__c": true, "Account": true, "Math": true, "ApexPages.StandardController": true}
	views := map[string]func() *semaTypeMemberView{
		"layered": func() *semaTypeMemberView { return buildSemaTypeMemberState(index, nil).view() },
		"flat":    func() *semaTypeMemberView { return newSemaTypeMemberState(buildTypeMembers(index)).view() },
		"unit": func() *semaTypeMemberView {
			view := buildSemaTypeMemberState(index, nil).view()
			view.sourceUnit = "Link.cls"
			return view
		},
		"current": func() *semaTypeMemberView {
			view := buildSemaTypeMemberState(index, nil).view()
			view.current = map[string]typeMembers{normalizeName("Link"): {name: "Link"}}
			return view
		},
	}
	for kind, build := range views {
		t.Run(kind, func(t *testing.T) {
			asked, found := build(), build()
			for range 2 { // the second round meets the types the first made visible
				for _, name := range names {
					has := asked.hasName(name)
					members, ok := found.lookupName(name)
					if has != ok || has != want[name] {
						t.Errorf("%q: has %t, lookup finds %t, want %t", name, has, ok, want[name])
					}
					if again, _ := asked.lookupName(name); ok && (again.name != members.name || !reflect.DeepEqual(again.fields, members.fields)) {
						t.Errorf("%q is another type after has", name)
					}
				}
			}
		})
	}
	view := views["layered"]()
	if allocated := testing.AllocsPerRun(100, func() { view.hasName("Link"); view.has("missing") }); allocated > 2 {
		t.Errorf("two questions allocate %v times", allocated)
	}
}
