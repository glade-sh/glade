package sema

import (
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

// One case per condition of CheckInnerTypeNestingMessages. The accept cases
// are captured shapes (NATIVE inner_type_nesting_positions/org.tsv:2-61
// istest 50-68; companion diagnostics.tsv:5 deploy 50.0-68.0); each reject
// case breaks exactly one condition and keeps the Glade text. The
// check-route tests in gladecli cover the same rule end to end; a trigger
// never reaches this function with a nesting diagnostic, so the file-kind
// condition is tested here.
func TestCheckInnerTypeNestingMessagesConditions(t *testing.T) {
	const glade = `type "Holder.Mid.Deeper" nests deeper than one inner level`
	nesting := func(file string) diagnostic.Diagnostic {
		return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA032", Message: glade,
			NativeMessage: InnerTypeNestingNativeMessage, File: file}
	}
	type edit func([]typesys.TypeSymbol) []typesys.TypeSymbol
	// Holder { Mid { Deeper {} } }, the captured plain shape.
	shape := func(file, api string, isTest bool, edits ...edit) typesys.Index {
		types := []typesys.TypeSymbol{
			{Kind: apexast.DeclarationClass, Name: "Holder", File: file, RequestedAPIVersion: api, IsTest: isTest, Modifiers: []string{"private"}},
			{Kind: apexast.DeclarationClass, Name: "Holder.Mid", File: file, NestingDepth: 1, Modifiers: []string{"public"}},
			{Kind: apexast.DeclarationClass, Name: "Holder.Mid.Deeper", File: file, NestingDepth: 2, Modifiers: []string{"private"}},
		}
		for _, e := range edits {
			types = e(types)
		}
		return typesys.Index{Types: types}
	}
	at := func(i int, f func(*typesys.TypeSymbol)) edit {
		return func(types []typesys.TypeSymbol) []typesys.TypeSymbol { f(&types[i]); return types }
	}
	add := func(typ typesys.TypeSymbol) edit {
		return func(types []typesys.TypeSymbol) []typesys.TypeSymbol {
			typ.File = types[0].File
			return append(types, typ)
		}
	}
	mods := func(i int, m ...string) edit { return at(i, func(t *typesys.TypeSymbol) { t.Modifiers = m }) }
	member := func(i int, kind apexast.DeclarationKind) edit {
		return at(i, func(t *typesys.TypeSymbol) {
			t.Members = append(t.Members, typesys.MemberSymbol{Kind: kind, Name: "m"})
		})
	}
	const cls = "/p/Holder.cls"
	other := diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA032", Message: `class "Holder.Mid.Deeper" cannot declare type parameters`, File: cls}
	noNative := nesting(cls)
	noNative.NativeMessage = ""
	otherCode := nesting(cls)
	otherCode.Code = "GLADESEMA031"
	dependency := shape(cls, "68.0", true)
	dependency.Types[0].Dependency = true
	one := []diagnostic.Diagnostic{nesting(cls)}
	cases := []struct {
		name  string
		index typesys.Index
		diags []diagnostic.Diagnostic
		want  string
	}{
		{"accept-istest-68", shape(cls, "68.0", true), one, InnerTypeNestingNativeMessage},
		{"accept-istest-45", shape(cls, "45.0", true), one, InnerTypeNestingNativeMessage},
		{"accept-istest-49", shape(cls, "49.0", true), one, InnerTypeNestingNativeMessage},
		{"accept-istest-58", shape(cls, "58.0", true), one, InnerTypeNestingNativeMessage},
		{"accept-plain-51", shape(cls, "51.0", false), one, InnerTypeNestingNativeMessage},
		{"accept-deep-sharing-pair", shape(cls, "68.0", true, mods(2, "with sharing", "without sharing")), one, InnerTypeNestingNativeMessage},
		{"accept-depth-three", shape(cls, "68.0", true, add(typesys.TypeSymbol{Kind: apexast.DeclarationClass, NestingDepth: 3})), one, InnerTypeNestingNativeMessage},
		{"accept-enum-values", shape(cls, "68.0", true, at(2, func(t *typesys.TypeSymbol) { t.Kind = apexast.DeclarationEnum }), member(2, apexast.DeclarationField)), one, InnerTypeNestingNativeMessage},
		{"reject-other-code", shape(cls, "68.0", true), []diagnostic.Diagnostic{otherCode}, glade},
		{"reject-no-native-message", shape(cls, "68.0", true), []diagnostic.Diagnostic{noNative}, glade},
		{"reject-trigger-file", shape("/p/Holder.trigger", "68.0", true), []diagnostic.Diagnostic{nesting("/p/Holder.trigger")}, glade},
		{"reject-no-type-for-file", shape("/p/Other.cls", "68.0", true), one, glade},
		{"reject-dependency-type", dependency, one, glade},
		{"reject-other-error-same-file", shape(cls, "68.0", true), []diagnostic.Diagnostic{nesting(cls), other}, glade},
		// Condition 3: requested API outside the captured set for the kind.
		{"reject-istest-44", shape(cls, "44.0", true), one, glade},
		{"reject-istest-46", shape(cls, "46.0", true), one, glade},
		{"reject-istest-48", shape(cls, "48.0", true), one, glade},
		{"reject-istest-51", shape(cls, "51.0", true), one, glade},
		{"reject-istest-65", shape(cls, "65.0", true), one, glade},
		{"reject-istest-69", shape(cls, "69.0", true), one, glade},
		{"reject-plain-45", shape(cls, "45.0", false), one, glade},
		{"reject-plain-49", shape(cls, "49.0", false), one, glade},
		{"reject-plain-69", shape(cls, "69.0", false), one, glade},
		// Condition 5, one part each.
		{"reject-two-inner-types", shape(cls, "68.0", true, add(typesys.TypeSymbol{Kind: apexast.DeclarationClass, NestingDepth: 1})), one, glade},
		{"reject-depth-four", shape(cls, "68.0", true, add(typesys.TypeSymbol{Kind: apexast.DeclarationClass, NestingDepth: 4})), one, glade},
		{"reject-deep-field", shape(cls, "68.0", true, member(2, apexast.DeclarationField)), one, glade},
		{"reject-deep-property", shape(cls, "68.0", true, member(2, apexast.DeclarationProperty)), one, glade},
		{"reject-deep-method", shape(cls, "68.0", true, member(2, apexast.DeclarationMethod)), one, glade},
		{"reject-deep-constructor", shape(cls, "68.0", true, member(2, apexast.DeclarationConstructor)), one, glade},
		{"reject-inner-method", shape(cls, "68.0", true, member(1, apexast.DeclarationMethod)), one, glade},
		{"reject-top-sharing", shape(cls, "68.0", true, mods(0, "private", "with sharing")), one, glade},
		{"reject-inner-sharing", shape(cls, "68.0", true, mods(1, "public", "without sharing")), one, glade},
		{"reject-deep-single-sharing", shape(cls, "68.0", true, mods(2, "public", "with sharing")), one, glade},
		{"reject-deep-inherited-sharing", shape(cls, "68.0", true, mods(2, "public", "inherited sharing")), one, glade},
		{"reject-extends", shape(cls, "68.0", true, at(2, func(t *typesys.TypeSymbol) { t.SuperClass = "Mid" })), one, glade},
		{"reject-implements", shape(cls, "68.0", true, at(2, func(t *typesys.TypeSymbol) { t.Interfaces = []string{"Contract"} })), one, glade},
		{"reject-two-access-modifiers", shape(cls, "68.0", true, mods(2, "public", "private")), one, glade},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := tc.diags[0].Message
			got := CheckInnerTypeNestingMessages(tc.index, tc.diags)
			if got[0].Message != tc.want {
				t.Fatalf("message %q; want %q", got[0].Message, tc.want)
			}
			if tc.diags[0].Message != before {
				t.Fatalf("input slice was modified")
			}
		})
	}
}
