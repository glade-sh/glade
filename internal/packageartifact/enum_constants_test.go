package packageartifact

import (
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestEnumConstants(t *testing.T) {
	source := "/* é */\nglobal enum Dir { // up, down\n  UP, /* , } */ DOWN,\n  Left_1 // last }\n}\n"
	members := enumConstants(source, diagnostic.Range{Start: diagnostic.Position{Offset: 9}, End: diagnostic.Position{Offset: len(source) - 1}})
	want := []struct {
		name         string
		line, column int
	}{{"UP", 3, 3}, {"DOWN", 3, 17}, {"Left_1", 4, 3}}
	if len(members) != len(want) {
		t.Fatalf("members = %+v", members)
	}
	for i, member := range members {
		start, end := member.Range.Start, member.Range.End
		if member.Name != want[i].name || start.Line != want[i].line || start.Column != want[i].column || source[start.Offset:end.Offset] != want[i].name {
			t.Errorf("member %d = %+v, want %+v", i, member, want[i])
		}
	}
	if members := enumConstants(source, diagnostic.Range{End: diagnostic.Position{Offset: len(source) + 1}}); members != nil {
		t.Errorf("a range outside the source gives %+v", members)
	}
}

func TestGlobalContractKeepsEnumConstants(t *testing.T) {
	types := globalContractTypes([]ApexType{
		{Kind: apexast.DeclarationEnum, Name: "Dir", Modifiers: []string{"global"}, Members: []ApexMember{{Kind: apexast.DeclarationField, Name: "UP"}}},
		{Kind: apexast.DeclarationEnum, Name: "Hidden", Modifiers: []string{"public"}, Members: []ApexMember{{Kind: apexast.DeclarationField, Name: "A"}}},
		{Kind: apexast.DeclarationClass, Name: "Tool", Modifiers: []string{"global"}, Members: []ApexMember{{Kind: apexast.DeclarationField, Name: "secret"}}},
	})
	if len(types) != 2 || len(types[0].Members) != 1 || len(types[1].Members) != 0 {
		t.Fatalf("types = %+v", types)
	}
	if got := types[0].Members[0]; got.Type != "Dir" || !hasModifier(got.Modifiers, "global") || !hasModifier(got.Modifiers, "static") {
		t.Errorf("constant = %+v", got)
	}
}
