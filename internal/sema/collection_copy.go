package sema

import "strings"

// refusedCollectionCopy answers the native text for new Set<String>(ids) and
// the like, where the elements or the keys are Ids and Strings are wanted.
// Other pairs of types were not captured in this position.
func refusedCollectionCopy(target, source string) (string, bool) {
	targetBase, targetArgs := semaGenericBaseAndArgs(target)
	sourceBase, sourceArgs := semaGenericBaseAndArgs(source)
	if len(targetArgs) == 0 || len(sourceArgs) == 0 || !strings.EqualFold(targetArgs[0], "String") || !strings.EqualFold(sourceArgs[0], "Id") {
		return "", false
	}
	expected := ""
	switch normalizeName(sourceBase) + " to " + normalizeName(targetBase) {
	case "set to set", "list to set":
		expected = "a List or a Set of type: String"
	case "set to list":
		expected = "an Integer or a List of type String"
	case "map to map":
		expected = "a Map with the same key and value types, or a valid SObject List"
	default:
		return "", false
	}
	return "Invalid initializer type " + source + " found for " + target + ": expected " + expected, true
}
