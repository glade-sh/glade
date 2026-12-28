package sema

import "strings"

// A list passed to a copy constructor supplies elements of the exact
// declared type, even where assigning a list view would be allowed.
// NATIVE testdata/list_copy/org.tsv, collection_views_more/org.tsv:1178-1201
func refusedCollectionCopy(target, source string, model *semaTypeMemberView) (string, bool) {
	targetBase, targetArgs := semaGenericBaseAndArgs(target)
	sourceBase, sourceArgs := semaGenericBaseAndArgs(source)
	if len(targetArgs) == 0 || len(sourceArgs) == 0 {
		return "", false
	}
	item := targetArgs[0]
	if strings.EqualFold(sourceBase, "List") {
		if (semaCollectionTypes{model}).Same(sourceArgs[0], item) {
			return "", false
		}
	} else if !strings.EqualFold(item, "String") || !strings.EqualFold(sourceArgs[0], "Id") {
		return "", false
	}
	expected := ""
	switch normalizeName(sourceBase) + " to " + normalizeName(targetBase) {
	case "set to set", "list to set":
		expected = "a List or a Set of type: " + item
	case "set to list", "list to list":
		expected = "an Integer or a List of type " + item
	case "map to map":
		expected = "a Map with the same key and value types, or a valid SObject List"
	default:
		return "", false
	}
	return "Invalid initializer type " + source + " found for " + target + ": expected " + expected, true
}
