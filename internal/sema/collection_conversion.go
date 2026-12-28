package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/overload"
)

// semaRefusedCollection reports a conversion of collections that Salesforce
// refuses without a cast.
func semaRefusedCollection(paramType, argType string, model *semaTypeMemberView) bool {
	return overload.RefusedCollection(argType, paramType, overload.Assignment, semaCollectionTypes{model})
}

// semaCollectionTypes answers for element types. It says yes where the checker
// does not know one of them.
type semaCollectionTypes struct{ model *semaTypeMemberView }

func (t semaCollectionTypes) Same(left, right string) bool {
	left, right = semaCanonicalAssignableType(left), semaCanonicalAssignableType(right)
	if strings.EqualFold(left, right) || semaCustomAPITypeLocalNamesMatch(left, right) || semaNestedShortTypeEquivalent(left, right, t.model) {
		return true
	}
	leftName, leftKnown := t.identity(left)
	rightName, rightKnown := t.identity(right)
	return !leftKnown || !rightKnown || leftName == rightName
}

func (t semaCollectionTypes) Assignable(from, to string) bool {
	return t.Same(from, to) || semaKnownStandardObjectListAssignable(to, from, t.model) ||
		semaTypeMatches(t.model, from, to, make(map[string]bool)) || semaAssignableToType(to, from, t.model)
}

// identity names a primitive type, a class of the project or a record.
func (t semaCollectionTypes) identity(typeName string) (string, bool) {
	if overload.Primitive(typeName) {
		return normalizeName(typeName), !semaProjectTypeShadowsPlatform(t.model, typeName)
	}
	if isSemaSObjectLike(typeName, t.model) {
		return "record " + strings.TrimPrefix(normalizeName(typeName), "schema."), true
	}
	members, _, ok := semaLookupTypeMembers(t.model, typeName)
	if !ok || members.platform || members.dependency || members.sobject {
		return "", false
	}
	return normalizeName(members.name), true
}

// A declared collection can fail at save time even when each key would
// convert on its own. An Object operand leaves the check to the VM.
// NATIVE internal/apextest/testdata/conformance/collection_conversions/org.tsv:510-685 anonymous 50,62,67,68
func semaCollectionCast(target, value string, model *semaTypeMemberView) (allowed, checked bool) {
	targetBase, targetArgs := semaGenericBaseAndArgs(target)
	valueBase, valueArgs := semaGenericBaseAndArgs(value)
	if len(targetArgs) == 0 || len(targetArgs) != len(valueArgs) {
		return false, false
	}
	targetBase, valueBase = normalizeName(targetBase), normalizeName(valueBase)
	switch {
	case targetBase == valueBase && (targetBase == "list" || targetBase == "set" || targetBase == "map"):
		// For unobserved scalar casts, keep the ordinary compatibility check.
		for i, from := range valueArgs {
			to := targetArgs[i]
			if strings.EqualFold(from, to) || !overload.Primitive(from) || !overload.Primitive(to) {
				continue
			}
			if overload.ScalarCastConflict(from, to, i == 0 && targetBase != "list") {
				break
			}
			return !overload.RefusedCollection(value, target, overload.CompileCast, semaCollectionTypes{model}), false
		}
	case targetBase == "iterable" && (valueBase == "list" || valueBase == "set"):
		// An Iterable view can save even when assignment would fail.
		return !overload.RefusedCollection(value, target, overload.CompileCast, semaCollectionTypes{model}), false
	default:
		return false, false
	}
	return !overload.RefusedCollection(value, target, overload.CompileCast, semaCollectionTypes{model}), true
}

// NATIVE testdata/collection_comparison/org.tsv. Set elements and map keys
// must have the same declared type on both sides of an equality comparison.
func collectionComparisonError(left, right string, model *semaTypeMemberView) string {
	lb, la := semaGenericBaseAndArgs(left)
	if !(strings.EqualFold(lb, "Set") || strings.EqualFold(lb, "Map")) || len(la) == 0 {
		return ""
	}
	rb, ra := semaGenericBaseAndArgs(right)
	if !strings.EqualFold(lb, rb) || len(la) != len(ra) || (semaCollectionTypes{model}).Same(la[0], ra[0]) {
		return ""
	}
	return "Comparison arguments must be compatible types: " + strings.ReplaceAll(left, ", ", ",") + ", " + strings.ReplaceAll(right, ", ", ",")
}

// NATIVE testdata/iterable_assignment/org.tsv and collection_conversions/org.tsv.
// Sets became assignable to Iterable in API 58. Lists gained element
// widening in API 60. Lists of records already widened to SObject.
func legacyIterableAssignment(api, target, value string, model *semaTypeMemberView) string {
	if !apexversion.Before(api, 60) || !strings.Contains(target, "<") {
		return ""
	}
	to, ta := semaGenericBaseAndArgs(target)
	if !strings.EqualFold(semaCanonicalPlatformAlias(to), "Iterable") || len(ta) != 1 || semaProjectTypeShadowsPlatform(model, to) {
		return ""
	}
	from, fa := semaGenericBaseAndArgs(value)
	if len(fa) != 1 {
		return ""
	}
	switch normalizeName(from) {
	case "set":
		if !apexversion.Before(api, 58) {
			return ""
		}
	case "list":
		if (semaCollectionTypes{model}).Same(fa[0], ta[0]) || strings.EqualFold(ta[0], "SObject") && isSemaSObjectLike(fa[0], model) {
			return ""
		}
	default:
		return ""
	}
	return "Illegal assignment from " + value + " to System.Iterable<" + ta[0] + ">"
}
