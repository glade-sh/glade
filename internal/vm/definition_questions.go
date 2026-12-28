package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Questions about a name on an object definition. The storage layer keeps the
// answers per definition, because the same few names are asked for every row.
const (
	askParentRelation uint8 = iota + 1
	askReferenceField
	askLookupField
	askParentName
)

// firstParentRelation returns the index of the first relationship of the
// definition that name can follow to a parent, or the number of relationships.
func (vm *VM) firstParentRelation(definition *storage.ObjectDefinition, name string) int {
	namespace := vm.relationshipNamespace(name)
	return storage.AskDefinition(definition, askParentRelation, namespace, name, func() storage.DefinitionAnswer {
		for i := range definition.Relations {
			if relation := &definition.Relations[i]; vmRelationshipNameMatches(namespace, relation.ParentRelationship, name) ||
				vmParentRelationshipNameMatches(namespace, relation.Field, name) {
				return storage.DefinitionAnswer{Index: i}
			}
		}
		return storage.DefinitionAnswer{Index: len(definition.Relations)}
	}).Index
}

// referenceFieldFor returns the key of the first reference field, in the order
// of the keys, whose name gives the relationship name.
func (vm *VM) referenceFieldFor(definition *storage.ObjectDefinition, name string) (string, bool) {
	namespace := vm.relationshipNamespace(name)
	answer := storage.AskDefinition(definition, askReferenceField, namespace, name, func() storage.DefinitionAnswer {
		var first storage.DefinitionAnswer
		for key, field := range definition.Fields {
			if (!first.OK || key < first.Name) && field.Type == storage.FieldReference && len(field.ReferenceTo) != 0 &&
				vmParentRelationshipNameMatches(namespace, fieldAPIName(key, &field), name) {
				first = storage.DefinitionAnswer{Name: key, OK: true}
			}
		}
		return first
	})
	return answer.Name, answer.OK
}

func fieldAPIName(key string, field *storage.Field) string {
	if field.APIName != "" {
		return field.APIName
	}
	return key
}

// lookupFieldFor returns the lookup field behind a parent relationship name.
func (vm *VM) lookupFieldFor(definition *storage.ObjectDefinition, name string) (string, bool) {
	namespace := vm.relationshipNamespace(name)
	answer := storage.AskDefinition(definition, askLookupField, namespace, name, func() storage.DefinitionAnswer {
		for i := range definition.Relations {
			if relation := &definition.Relations[i]; vmRelationshipNameMatches(namespace, relation.ParentRelationship, name) && strings.TrimSpace(relation.Field) != "" {
				return storage.DefinitionAnswer{Name: relation.Field, OK: true}
			}
		}
		apiName, ok := lookupNamedLike(definition, namespace, name)
		return storage.DefinitionAnswer{Name: apiName, OK: ok}
	})
	return answer.Name, answer.OK
}

func lookupNamedLike(definition *storage.ObjectDefinition, namespace, name string) (string, bool) {
	first, apiName := "", ""
	for key, field := range definition.Fields {
		if (first == "" || key < first) && vmFieldIsReference(field) && vmParentRelationshipNameMatches(namespace, fieldAPIName(key, &field), name) {
			first, apiName = key, fieldAPIName(key, &field)
		}
	}
	return apiName, first != ""
}

// namesParent reports whether name can follow a relationship of the definition
// to a parent.
func (vm *VM) namesParent(definition *storage.ObjectDefinition, name string) bool {
	if vm.firstParentRelation(definition, name) < len(definition.Relations) {
		return true
	}
	namespace := vm.relationshipNamespace(name)
	return storage.AskDefinition(definition, askParentName, namespace, name, func() storage.DefinitionAnswer {
		_, ok := lookupNamedLike(definition, namespace, name)
		return storage.DefinitionAnswer{OK: ok}
	}).OK
}
