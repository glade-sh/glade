package storage

import (
	_ "embed"
	"strings"
	"sync"
)

// One row per object that global describe lists in a Developer Edition scratch
// org at API 50.0 to 68.0. No value differs between those versions.
//
//go:embed seeddata/standard_object_describe_identity.tsv
var standardObjectDescribeIdentityRows string

// StandardObjectDescribeIdentity holds the texts that identify a standard
// object in its describe result. An empty text is null in Salesforce.
type StandardObjectDescribeIdentity struct {
	Label                 string
	PluralLabel           string
	KeyPrefix             string
	AssociateEntityType   string
	AssociateParentEntity string
	ImplementsInterfaces  string
}

var standardObjectDescribeIdentities = sync.OnceValue(func() map[string]StandardObjectDescribeIdentity {
	_, rows, _ := strings.Cut(standardObjectDescribeIdentityRows, "\n")
	result := make(map[string]StandardObjectDescribeIdentity, strings.Count(rows, "\n"))
	for line := range strings.SplitSeq(strings.TrimSuffix(rows, "\n"), "\n") {
		cells := strings.Split(line, "\t")
		if len(cells) != 7 {
			panic("invalid object describe identity row")
		}
		result[cells[0]] = StandardObjectDescribeIdentity{cells[1], cells[2], cells[3], cells[4], cells[5], cells[6]}
	}
	return result
})

// StandardObjectDescribeIdentityFor returns the captured identity of a
// standard object.
func StandardObjectDescribeIdentityFor(objectName string) (StandardObjectDescribeIdentity, bool) {
	identity, ok := standardObjectDescribeIdentities()[strings.ToLower(objectName)]
	return identity, ok
}

// StandardObjectOwnLabels reports whether an object's label and plural label
// are the ones Glade gives the standard object, not ones the project set.
func StandardObjectOwnLabels(objectName, label, pluralLabel string) (own, ownPlural bool) {
	own = label == "" || stringsEqualFold(label, objectName)
	ownPlural = pluralLabel == "" || stringsEqualFold(pluralLabel, objectName+"s")
	match := func(standard, standardPlural string) {
		own = own || strings.TrimSpace(label) == strings.TrimSpace(standard)
		ownPlural = ownPlural || strings.TrimSpace(pluralLabel) == strings.TrimSpace(standardPlural)
	}
	if standard, plural, ok := standardObjectCatalogLabels(objectName); ok {
		match(standard, plural)
	}
	if own && ownPlural {
		return own, ownPlural
	}
	if info, ok := standardSObjectStubObjectInfoFor(objectName); ok {
		match(info.Label, info.PluralLabel)
	}
	return own, ownPlural
}
