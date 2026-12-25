package soql

import (
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/storage"
)

// A child relationship is searched through every object of the org. Nearly all
// of them have no relationship of that name, and a few words per object
// decide that without looking at its fields.

// askChildNames is this package's question for storage.AskDefinition; the VM
// counts from 1.
const askChildNames uint8 = 100

const (
	childNameSeparator = "\x00"
	childNamesUnknown  = "\x01" // some name of the object is not ASCII
)

// childNameWord returns what all spellings share that can match one another:
// the last part of the name in lower case, without a namespace and "__r". It
// returns "" for a name that no word can stand for. With more underscores than
// Salesforce allows, the parts of a name depend on where one starts to read.
func childNameWord(name string) string {
	for i := range len(name) {
		if name[i] >= 0x80 || name[i] < ' ' {
			return ""
		}
	}
	name = strings.ToLower(name)
	if strings.Contains(name, "___") || strings.HasSuffix(name, "__r__r") {
		return ""
	}
	name = strings.TrimSuffix(name, "__r")
	if at := strings.LastIndex(name, "__"); at >= 0 {
		name = name[at+2:]
	}
	return name
}

// queriedChildWord is childNameWord for the name in a query. A name that is
// all namespace, or a relationship called r, can match names with other words.
func queriedChildWord(namespace, name string) string {
	word := childNameWord(name)
	if word == "r" || strings.EqualFold(word, namespace) {
		return ""
	}
	return word
}

// childNameWords lists the words of all relationships that the search finds
// on an object: declared ones, those of the standard catalog, and the names
// derived from the object.
func childNameWords(definition *storage.ObjectDefinition) string {
	// The derived name follows from the labels, which may be translated.
	return storage.AskDefinition(definition, askChildNames, "", childRelationshipNameSource(*definition), func() storage.DefinitionAnswer {
		words := map[string]bool{}
		var out strings.Builder
		out.WriteString(childNameSeparator)
		add := func(name string) {
			if name == "" {
				return
			}
			word := childNameWord(name)
			if word == "" {
				word = childNamesUnknown
			}
			if !words[word] {
				words[word] = true
				out.WriteString(word + childNameSeparator)
			}
		}
		for i := range definition.Relations {
			add(definition.Relations[i].ChildRelationship)
		}
		add(derivedChildRelationshipName(*definition))
		if canonical, known := storage.ResolveKnownStandardObjectName(definition.APIName); known {
			for _, name := range standardChildNames().byChild[canonical] {
				add(name)
			}
		} else {
			storage.VisitStandardObjectRelationships(definition.APIName, nil, func(relation storage.Relationship) { add(relation.ChildRelationship) })
		}
		for _, relation := range syntheticContentDocumentLinkRelationship(*definition) {
			add(relation.ChildRelationship)
		}
		return storage.DefinitionAnswer{Name: out.String(), OK: true}
	}).Name
}

// mayNameChild reports whether the search has to look at the relationships of
// an object. word is the queried name's, not empty.
func mayNameChild(definition *storage.ObjectDefinition, word string) bool {
	if !storage.KeepsDefinitionNames(definition) {
		return true
	}
	words := childNameWords(definition)
	return strings.Contains(words, childNameSeparator+word+childNameSeparator) ||
		strings.Contains(words, childNameSeparator+childNamesUnknown+childNameSeparator)
}

type standardChildNameIndex struct {
	byChild map[string][]string
	byWord  map[string][]storage.StandardChildRelationship
	unknown []storage.StandardChildRelationship
}

var standardChildNames = sync.OnceValue(func() standardChildNameIndex {
	index := standardChildNameIndex{byChild: map[string][]string{}, byWord: map[string][]storage.StandardChildRelationship{}}
	for _, edge := range storage.StandardChildRelationships() {
		index.byChild[edge.Child] = append(index.byChild[edge.Child], edge.Name)
		if word := childNameWord(edge.Name); word != "" {
			index.byWord[word] = append(index.byWord[word], edge)
		} else {
			index.unknown = append(index.unknown, edge)
		}
	}
	return index
})

// standardEdgesLike returns the catalog relationships whose name can match a
// queried name with this word, or all of them for a name without a word.
func standardEdgesLike(word string) [2][]storage.StandardChildRelationship {
	if word == "" {
		return [2][]storage.StandardChildRelationship{storage.StandardChildRelationships()}
	}
	index := standardChildNames()
	return [2][]storage.StandardChildRelationship{index.byWord[word], index.unknown}
}
