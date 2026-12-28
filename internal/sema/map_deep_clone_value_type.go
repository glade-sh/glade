package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/overload"
	"github.com/glade-sh/glade/internal/typesys"
)

// Zero-argument deepClone requires record elements or record map values.
// Raw receivers and unknown list elements keep their runtime check.
// NATIVE review_round11 dc_typed_self, dc_object, dc_int, dc_account anonymous 62,67
func semaDeepCloneValueTypeDiagnostic(typ typesys.TypeSymbol, model *semaTypeMemberView, receiverType, method string, argc, start, end int, source string) (diagnostic.Diagnostic, bool) {
	if argc != 0 || !strings.EqualFold(strings.TrimSpace(method), "deepClone") {
		return diagnostic.Diagnostic{}, false
	}
	base, args := semaGenericBaseAndArgs(receiverType)
	declared := strings.ReplaceAll(normalizeArrayType(semaStripTypeModifiers(receiverType)), " ", "")
	var message string
	switch {
	case normalizeName(base) == "map" && len(args) == 2 && strings.TrimSpace(args[1]) != "" && !semaMapDeepCloneValueSObjectLike(args[1], model):
		message = "Operation only applies to SObject value map types: " + declared
	// NATIVE collection_views_more/org.tsv:970-985 istest 50,62,67,68
	// NATIVE collection_views_last/org.tsv:2-257 istest 50,62,67,68
	case normalizeName(base) == "list" && len(args) == 1:
		elem := resolveNestedTypeName(model, typ.Name, args[0])
		if !refusedListCloneElement(elem, model) {
			return diagnostic.Diagnostic{}, false
		}
		message = "Operation only applies to SObject list types: " + declared
	default:
		return diagnostic.Diagnostic{}, false
	}
	return diagnostic.Diagnostic{
		Severity:      diagnostic.Error,
		Code:          "GLADESEMA023",
		Message:       message,
		NativeMessage: message,
		File:          typ.File,
		Range:         semaRange(source, start, end),
	}, true
}

// The rows distinguish numbers, text, Object and declared Apex classes
// from records. Leave other scalars and unresolved types to the VM.
func refusedListCloneElement(elem string, model *semaTypeMemberView) bool {
	if overload.Primitive(elem) {
		return !semaProjectTypeShadowsPlatform(model, elem) &&
			(overload.Numeric(elem) || strings.EqualFold(elem, "String") || strings.EqualFold(elem, "Id") || strings.EqualFold(elem, "Object"))
	}
	if semaMapDeepCloneValueSObjectLike(elem, model) {
		return false
	}
	members, _, ok := semaLookupTypeMembers(model, elem)
	return ok && members.kind == apexast.DeclarationClass && !members.platform && !members.dependency && !members.sobject
}

// semaMapDeepCloneValueSObjectLike reports whether a map value type passes the
// SObject-value gate. It extends isSemaSObjectLike with the name shapes the
// run-time gate (vm.isSObjectLikeType) accepts and no captured row refuses —
// big objects, shares and change events — so the compile refusal never
// rejects a value the run time would allow.
func semaMapDeepCloneValueSObjectLike(valueType string, model *semaTypeMemberView) bool {
	if isSemaSObjectLike(valueType, model) {
		return true
	}
	name := strings.ToLower(strings.TrimSpace(valueType))
	return strings.HasSuffix(name, "__b") || strings.HasSuffix(name, "__share") || strings.HasSuffix(name, "changeevent")
}
