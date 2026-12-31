package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/typesys"
)

// qualifiedDiagnosticType spells a type as a compiler message does: an inner
// type carries its outer class, and type arguments follow each other without a
// space. Other names stay as they are written.
//
// NATIVE set_element_classes/org.tsv ElmAssignSetChildBase, ElmAssignSetLeafFace
// and ElmAssignKeyCallerObject.
func qualifiedDiagnosticType(model *semaTypeMemberView, owner, typeName string) string {
	base, args := semaGenericBaseAndArgs(typeName)
	if len(args) > 0 {
		for i, arg := range args {
			args[i] = qualifiedDiagnosticType(model, owner, arg)
		}
		return strings.TrimSpace(base) + "<" + strings.Join(args, ",") + ">"
	}
	name := strings.TrimSpace(typeName)
	if name == "" || model == nil {
		return name
	}
	resolved := resolveNestedTypeName(model, owner, name)
	if len(resolved) <= len(name) || !strings.EqualFold(resolved[len(resolved)-len(name)-1:], "."+name) {
		return name
	}
	if members, ok := model.lookupName(resolved); !ok || members.platform {
		return name
	}
	return resolved
}

// innerTypeSpelling is qualifiedDiagnosticType for the scanner of local
// initializers, which has the project's types but no member model.
func innerTypeSpelling(owner string, lookup func(string) (typesys.TypeSymbol, bool), typeName string) string {
	base, args := semaGenericBaseAndArgs(typeName)
	if len(args) > 0 {
		for i, arg := range args {
			args[i] = innerTypeSpelling(owner, lookup, arg)
		}
		return strings.TrimSpace(base) + "<" + strings.Join(args, ",") + ">"
	}
	name := strings.TrimSpace(typeName)
	parts := strings.Split(owner, ".")
	for depth := len(parts); depth > 0 && owner != "" && name != ""; depth-- {
		if target, ok := lookup(strings.Join(parts[:depth], ".") + "." + name); ok && !target.Dependency {
			return target.Name
		}
	}
	return name
}
