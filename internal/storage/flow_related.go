package storage

import "strings"

// A flow names related records by a path from the record that started it:
// "$Record.Account" is its parent, "$Record.Contacts" its children, and
// "$Record.Account.Contacts" the children of its parent.

// FlowRelatedPath splits such a reference. It is empty for every other reference.
func FlowRelatedPath(reference string) []string {
	reference = strings.TrimSpace(reference)
	for _, prefix := range []string{"$Record.", "Record."} {
		if len(reference) > len(prefix) && strings.EqualFold(reference[:len(prefix)], prefix) {
			return strings.Split(reference[len(prefix):], ".")
		}
	}
	return nil
}

// ParentLookup is the lookup field of a relationship to one parent object.
func ParentLookup(definition ObjectDefinition, relationship string) (Field, bool) {
	for name, field := range definition.Fields {
		if field.Type == FieldReference && len(field.ReferenceTo) == 1 && strings.EqualFold(ParentRelationshipName(field), strings.TrimSpace(relationship)) {
			if field.APIName == "" {
				field.APIName = name
			}
			return field, true
		}
	}
	return Field{}, false
}

// ChildLookup is the lookup field of a child object that gives a parent object the child
// relationship of that name.
func ChildLookup(child ObjectDefinition, parent, relationship string) (Field, bool) {
	plain := func(name string) string {
		name = strings.ToLower(strings.TrimSpace(name))
		return strings.TrimSuffix(name, "__r")
	}
	for name, field := range child.Fields {
		if field.Type != FieldReference || ChildRelationshipName(field) == "" || plain(ChildRelationshipName(field)) != plain(relationship) {
			continue
		}
		for _, target := range field.ReferenceTo {
			if strings.EqualFold(target, parent) {
				if field.APIName == "" {
					field.APIName = name
				}
				return field, true
			}
		}
	}
	return Field{}, false
}
