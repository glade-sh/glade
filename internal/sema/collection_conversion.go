package sema

import (
	"strings"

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

// semaCollectionCastAllowed reports a cast between collections that saves,
// although the same assignment without a cast does not: a Set<SObject> as an
// Iterable<Account>, for example (collection_conversions, castSetIterable).
func semaCollectionCastAllowed(target, value string, model *semaTypeMemberView) bool {
	targetBase, targetArgs := semaGenericBaseAndArgs(target)
	valueBase, valueArgs := semaGenericBaseAndArgs(value)
	if len(targetArgs) == 0 || len(targetArgs) != len(valueArgs) {
		return false
	}
	targetBase, valueBase = normalizeName(targetBase), normalizeName(valueBase)
	switch {
	case targetBase == valueBase && (targetBase == "list" || targetBase == "set" || targetBase == "map"):
	case targetBase == "iterable" && (valueBase == "list" || valueBase == "set"):
	default:
		return false
	}
	return !overload.RefusedCollection(value, target, overload.CompileCast, semaCollectionTypes{model})
}
