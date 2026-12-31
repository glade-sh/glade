package storage

import (
	"strings"
	"sync"
)

// LookupPointsToName reports whether the parent of a queried lookup is a Name:
// exactly where describe says namePointing. That is a lookup with more than one
// target object. With one target the parent is that object, also where Glade's
// own tables call the lookup polymorphic. A field that the catalog does not
// know, such as the owner of a custom object, is judged by its targets.
//
// NATIVE internal/apextest/testdata/conformance/lookup_parent_types/org.tsv istest, rest 50.0, 62.0, 67.0, 68.0
// and describe-org.tsv
func LookupPointsToName(definition ObjectDefinition, field string) bool {
	if described, known := standardDescribeFieldForName(definition.APIName, field); known {
		return described.NamePointing
	}
	for _, relation := range definition.Relations {
		// A lookup can be split over several relations.
		if len(relation.ParentObjects) > 1 && strings.EqualFold(relation.Field, field) {
			return true
		}
	}
	return false
}

type unnamedLookup struct{ object, field string }

var unnamedLookups sync.Map // unnamedLookup to bool

// StandardLookupUnnamed reports a standard lookup without a relationship name:
// a query cannot go through it. Opportunity.ContactId is one.
//
// NATIVE internal/apextest/testdata/conformance/lookup_parent_types/describe-org.tsv
// 50.0, 68.0 and org.tsv RtTypeTest.parents, rest Opportunity.Contact 50.0-68.0
func StandardLookupUnnamed(object, field string) bool {
	key := unnamedLookup{object, field}
	if known, ok := unnamedLookups.Load(key); ok {
		return known.(bool)
	}
	described, known := standardDescribeFieldForName(object, field)
	unnamed := known && len(described.ReferenceTo) != 0 && described.RelationshipName == ""
	if known {
		unnamedLookups.Store(key, unnamed)
	}
	return unnamed
}

// NameHasColumn reports a field or relationship of the entity Name, which a
// query reads through a lookup that points to a Name: the captured describe of
// Name lists them.
func NameHasColumn(name string) bool {
	nameColumns.once.Do(func() {
		nameColumns.known = make(map[string]bool)
		describe, found, err := lookupStandardDescribeFieldsV2("Name")
		if err != nil || !found {
			return
		}
		for _, field := range describe.Fields {
			nameColumns.known[strings.ToLower(field.Name)] = true
			if field.RelationshipName != "" {
				nameColumns.known[strings.ToLower(field.RelationshipName)] = true
			}
		}
	})
	return nameColumns.known[strings.ToLower(name)]
}

var nameColumns struct {
	once  sync.Once
	known map[string]bool
}
