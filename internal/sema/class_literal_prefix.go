package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

// A non-type suffix on a class literal names its nearest enclosing type.
// Static values, including enum constants, are invalid type references.
func semaClassLiteralPrefix(model *semaTypeMemberView, owner, name string) (string, bool) {
	if _, args := semaGenericBaseAndArgs(name); len(args) != 0 {
		return "", false
	}
	if _, _, ok := semaLookupTypeMembers(model, resolveNestedTypeName(model, owner, name)); ok {
		return "", false
	}
	for dot := strings.LastIndexByte(name, '.'); dot > 0; dot = strings.LastIndexByte(name[:dot], '.') {
		prefix := resolveNestedTypeName(model, owner, name[:dot])
		members, _, ok := semaLookupTypeMembers(model, prefix)
		if !ok {
			continue
		}
		if members.platform && !members.sobject {
			return "", false
		}
		next, _, _ := strings.Cut(name[dot+1:], ".")
		if field, ok := semaResolveFieldFor(model, prefix, next, semaBehindType); ok && hasModifier(field.member.Modifiers, "static") {
			return "", true
		}
		return prefix, false
	}
	return "", false
}

// A namespace-qualified inner class literal must name a type in that namespace.
// The local Outer.Inner declaration alone does not make ns.Outer.Inner available.
func (a *Analyzer) missingNamespacedInnerLiteral(typ typesys.TypeSymbol, literal string, start int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	if !semaHasAPISuffixFold(literal, ".class") {
		return diagnostic.Diagnostic{}, false
	}
	name := literal[:len(literal)-len(".class")]
	if _, system := absentDatabaseTypeName(name); system || semaFlowInterviewLiteral(name) {
		return diagnostic.Diagnostic{}, false
	}
	if strings.ContainsAny(name, "<[") {
		return diagnostic.Diagnostic{}, false
	}
	switch strings.Count(name, ".") {
	case 0:
		return diagnostic.Diagnostic{}, false
	case 1:
		// ns.Outer.class over an unnamespaced source class, where ns names no
		// namespace, project source or type, is rejected on the @IsTest and
		// anonymous routes at 50.0-68.0 (absent_namespace_type_positions/org.tsv).
		if !unboundQualifiedSourceLiteral(a, model, name) && !absentDatabaseType(model, typ.Name, name) {
			return diagnostic.Diagnostic{}, false
		}
	default:
		if !a.qualifiedTypeMissRejected(typ.Name, name, model, false) {
			return diagnostic.Diagnostic{}, false
		}
		if prefix, _ := semaClassLiteralPrefix(model, typ.Name, name); prefix != "" {
			return diagnostic.Diagnostic{}, false
		}
	}
	at, end, found := semaIRNameSpan(source, start, literal)
	if !found {
		end = start + len(literal)
	}
	message := "Invalid type: " + name
	return diagnostic.Diagnostic{
		Severity: diagnostic.Error, Code: "GLADESEMA006", Message: message, NativeMessage: message,
		File: typ.File, Range: semaRange(source, at, end), HasNativeTokenRange: found,
	}, true
}

// missingCollectionLiteral reports a collection literal of a flow or a Database
// type that does not exist. Unlike the literal of Flow.Interview.X or of a
// Database type with System in front, it needs its element types
// (flow_collection_literal/org.tsv, delete_filter/org.tsv). A call on the literal is a syntax error.
func (a *Analyzer) missingCollectionLiteral(typ typesys.TypeSymbol, literal string, start int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	name, ok := cutSuffixFold(literal, ".class")
	if !ok || !strings.ContainsAny(name, "<[") {
		return diagnostic.Diagnostic{}, false
	}
	for _, ref := range extractTypeNames(name) {
		if absentDatabaseType(model, typ.Name, ref) ||
			semaFlowInterviewLiteral(ref) && !semaTypePositionKnownAtVersion(a, model, typ.Name, ref, typ.EffectiveAPIVersion) {
			message := "Invalid type: " + ref
			return diagnostic.Diagnostic{
				Severity: diagnostic.Error, Code: "GLADESEMA006", Message: message, NativeMessage: message,
				File: typ.File, Range: semaRange(source, start, start+len(literal)), HasNativeTokenRange: true,
			}, true
		}
	}
	return diagnostic.Diagnostic{}, false
}

// semaFlowInterviewLiteral reports whether target is Flow.Interview.<Name>,
// without an array suffix.
// Native resolves the class literal of such a name to a Type whether or not
// the flow exists; only the declaration and constructor forms are rejected
// (flow_interview_missing/org.tsv).
func semaFlowInterviewLiteral(target string) bool {
	const prefix = "Flow.Interview."
	return len(target) > len(prefix) && strings.EqualFold(target[:len(prefix)], prefix) && !strings.ContainsAny(target, "<[")
}

// An unknown qualifier cannot name an unnamespaced saved class merely because
// the class after the dot exists. Known owners and package namespaces use
// their own nested-type and package resolution.
func unboundQualifiedSourceLiteral(a *Analyzer, model *semaTypeMemberView, literal string) bool {
	root, suffix, qualified := strings.Cut(literal, ".")
	if !qualified || semaQualifierNamesKnownNamespace(a, root) || semaQualifierNamesProjectSource(a, root) {
		return false
	}
	if _, known := model.lookupName(root); known {
		return false
	}
	if _, known := model.lookupName(literal); known {
		return false
	}
	member, found := model.lookupName(suffix)
	return found && member.namespace == "" && !member.platform && !member.dependency
}

// symbol_reference_65_66/org.tsv rejects this saved-class literal at every captured API.
func semaCapturedClassLiteralRejected(model *semaTypeMemberView, owner typesys.TypeSymbol, name string) bool {
	if !semaVersionAllows(owner.EffectiveAPIVersion, apexversion.Range{Since: 50, Until: 69}) ||
		!strings.EqualFold(name, "Salesforce_Backup.SalesforceBackupIntegrationUtil") {
		return false
	}
	// A source declaration with this spelling still resolves normally.
	members, _, found := semaLookupTypeMembers(model, resolveNestedTypeName(model, owner.Name, name))
	return !found || members.platform
}
