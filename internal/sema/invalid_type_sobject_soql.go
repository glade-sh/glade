package sema

import "strings"

// semaUndeclaredLocalCustomQueryObject reports the object spellings the
// invalid_type_sobject_soql capture rows cover: a local (unnamespaced) custom
// object `X__c` or its custom share `X__Share`. A namespaced name, a custom
// metadata type, a platform event, a change event or any other suffix has no
// row and keeps the merge-base message.
func semaUndeclaredLocalCustomQueryObject(name string) bool {
	name = strings.TrimSpace(name)
	var stem string
	switch {
	case semaHasAPISuffixFold(name, "__c"):
		stem = name[:len(name)-len("__c")]
	case semaHasAPISuffixFold(name, "__share"):
		stem = name[:len(name)-len("__share")]
	default:
		return false
	}
	if stem == "" || strings.Contains(stem, "__") || strings.ContainsAny(stem, ". ") {
		return false
	}
	return true
}

// semaRootSOQLFromObject reports whether the object token at offset is the one
// that follows the query's own FROM, outside every parenthesised subquery.
func semaRootSOQLFromObject(queryText string, offset int) bool {
	from := semaTopLevelSOQLFromIndex(queryText)
	if from < 0 || offset < 0 {
		return false
	}
	start := from + len(" from ")
	for start < len(queryText) && (queryText[start] == ' ' || queryText[start] == '\t' || queryText[start] == '\r' || queryText[start] == '\n') {
		start++
	}
	return offset == start
}
