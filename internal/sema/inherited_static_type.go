package sema

import (
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// typeBehindInheritedStatic returns scope without the first name of path when
// that name is a static variable of a superclass and also a type. A subclass
// does not see the variable by its bare name, so the name means the type:
// FwConfig.NAME is the constant of the class FwConfig although the superclass
// declares a static String fwConfig.
//
// A method call in instance code is left out. Salesforce takes the variable
// there (RooCall, RooEnumName).
//
// NATIVE RooConst RooConstS RooGrandConst internal/apextest/testdata/conformance/inherited-static-names-type/org.tsv saved 50.0, 62.0, 67.0, 68.0
func (a *Analyzer) typeBehindInheritedStatic(typ typesys.TypeSymbol, member typesys.MemberSymbol, path string, called bool, scope irSemaScope, model *semaTypeMemberView) (irSemaScope, bool) {
	if !a.inheritedStaticType(typ, member, path, called, scope, model) {
		return scope, false
	}
	name, _, _ := strings.Cut(path, ".")
	name = strings.TrimSpace(name)
	scope.frames = slices.Clone(scope.frames)
	scope.frames[0] = maps.Clone(scope.frames[0])
	delete(scope.frames[0], normalizeName(name))
	scope.flatMemo, scope.flatVersion = &irSemaScopeFlatMemo{}, new(uint64)
	return scope, true
}

func (a *Analyzer) inheritedStaticType(typ typesys.TypeSymbol, member typesys.MemberSymbol, path string, called bool, scope irSemaScope, model *semaTypeMemberView) bool {
	name, _, dotted := strings.Cut(path, ".")
	name = strings.TrimSpace(name)
	binding, bound := scope.binding(name)
	if model == nil || scope.anonymous || !dotted && !called || !bound || binding.origin != irSemaOriginField || called && !hasModifier(member.Modifiers, "static") {
		return false
	}
	field, found := nearestField(model, typ.Name, name)
	if !found || strings.EqualFold(field.owner, typ.Name) || !hasModifier(field.member.Modifiers, "static") || !a.simpleTypeName(typ, name, model) {
		return false
	}
	return true
}

// simpleTypeName tells whether code of typ can name a type by name alone.
func (a *Analyzer) simpleTypeName(typ typesys.TypeSymbol, name string, model *semaTypeMemberView) bool {
	if _, nested := a.scopedNestedType(model, typ.Name, name); nested {
		return true
	}
	if members, known := model.lookupName(name); known && !members.platform && strings.EqualFold(members.name, name) {
		return true
	}
	_, standard := storage.ResolveKnownStandardObjectName(name)
	return standard || savedNameNeedsNoNamespace(model, name)
}

// NATIVE schema_paths/org.tsv:2-21. A resolved variable member wins first.
func inheritedSchemaFieldToken(model *semaTypeMemberView, owner string, parts []string) bool {
	if model == nil || owner == "" || len(parts) < 3 {
		return false
	}
	switch strings.ToLower(parts[1]) {
	case "field", "fields", "sobjecttype":
	default:
		return false
	}
	field, found := nearestField(model, owner, parts[0])
	if !found || strings.EqualFold(field.owner, owner) || !hasModifier(field.member.Modifiers, "static") {
		return false
	}
	if strings.EqualFold(parts[1], "Field") {
		parts = slices.Clone(parts)
		parts[1] = "Fields"
	}
	return semaKnownSObjectFieldTokenPath(strings.Join(parts, "."), model)
}
