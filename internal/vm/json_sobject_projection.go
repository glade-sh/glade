package vm

import (
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// JSON retains the populated query projection, independently of the readable
// field set and Apex's record display order. Text stores canonical field names;
// Fields holds implicit subquery join values without exposing them to getters.
// List names query aliases replaced by a readable relationship key on the wire.
const jsonSObjectQueryProjectionField = "__glade_json_query_projection"

func jsonProjectedSObjectValue(value Value) Value {
	projection := value.Fields[jsonSObjectQueryProjectionField]
	if projection.Kind != ValueString || len(projection.Fields) == 0 {
		return value
	}
	value.Fields = maps.Clone(value.Fields)
	for field, item := range projection.Fields {
		if _, present := value.Fields[field]; !present {
			value.Fields[field] = item
		}
	}
	return value
}

func jsonSerializedSObjectFieldNames(value Value) []string {
	fields := jsonSObjectFieldNames(value)
	projection := value.Fields[jsonSObjectQueryProjectionField]
	if projection.Kind != ValueString {
		return fields
	}
	available := make(map[string]string, len(fields))
	for _, field := range fields {
		if value.Fields[field].Kind != ValueNull || isExplicitSObjectField(value, field) {
			available[strings.ToLower(field)] = field
		}
	}
	ordered := make([]string, 0, len(available))
	appendField := func(name string) {
		key := strings.ToLower(name)
		if field, ok := available[key]; ok {
			ordered = append(ordered, field)
			delete(available, key)
		}
	}
	for _, field := range strings.Split(projection.Text, "\x00") {
		appendField(field)
	}
	// A queried null has no initial JSON slot. Its first explicit assignment,
	// including assignment of null, appends it (queryThenWrite native rows).
	for _, field := range explicitSObjectFieldNamesInInsertionOrder(value) {
		appendField(field)
	}
	for _, alias := range projection.Coll.GetList() {
		delete(available, strings.ToLower(alias.Text))
	}
	for _, field := range fields {
		appendField(field)
	}
	return ordered
}

func (vm *VM) markJSONQueryProjection(value *Value, paths []string, children []soql.ChildQuery, typedParents map[string]bool) {
	var ordered []string
	seen := make(map[string]bool)
	appendField := func(name string) {
		actual, item, present := objectFieldValue(*value, name)
		if present && item.Kind != ValueNull && !seen[actual] {
			ordered = append(ordered, actual)
			seen[actual] = true
		}
	}
	var parents []string
	parentPaths := make(map[string][]string)
	for _, path := range paths {
		parts := splitSOQLRelationshipFieldPath(path)
		if len(parts) > 1 && vm.soqlFieldQualifierMatchesObject(value.Type, parts[0]) {
			parts = parts[1:]
		}
		if len(parts) == 0 {
			continue
		}
		if len(parts) == 1 {
			appendField(parts[0])
			continue
		}
		actual, parent, present := objectFieldValue(*value, parts[0])
		if !present || parent.Kind != ValueObject {
			continue
		}
		if lookup, ok := vm.parentRelationshipField(value.Type, actual); ok {
			appendField(lookup)
		}
		if _, present := parentPaths[actual]; !present {
			parents = append(parents, actual)
		}
		parentPaths[actual] = append(parentPaths[actual], strings.Join(parts[1:], "."))
	}
	appendField("Id")
	for _, name := range parents {
		parent := value.Fields[name]
		vm.markJSONQueryProjection(&parent, append([]string{"Id"}, parentPaths[name]...), nil, nil)
		if relation, ok := vm.parentRelationshipMetadata(value.Type, name); ok && relation.Polymorphic && !typedParents[strings.ToLower(name)] {
			projection := parent.Fields[jsonSObjectQueryProjectionField]
			projection.Runtime = jsonOneTargetNameProjection
			if vm.severalParentTargets(value.Type, relation) {
				projection.Runtime = "Name"
			}
			parent.Fields[jsonSObjectQueryProjectionField] = projection
		}
		value.Fields[name] = parent
		appendField(name)
	}
	projection := String("")
	for _, child := range children {
		name := child.Relationship
		if canonical := vm.canonicalChildRelationshipName(value.Type, name); canonical != "" && !strings.EqualFold(name, canonical) {
			// Keep a declared project lookup under its own name even when
			// the record also exposes a colliding standard relationship.
			lookup := vm.sObjectChildRelationshipLookup(value.Type, name)
			if lookup.OK && vm.Org.Namespace == "" && !vm.jsonAcceptsStandardChildName(value.Type, name, lookup) &&
				vm.jsonAcceptsStandardChildName(value.Type, canonical, lookup) {
				projection.SetList(append(projection.Coll.GetList(), String(name)))
				name = canonical
			}
		}
		appendField(name)
	}
	projection.Text = strings.Join(ordered, "\x00")
	value.Fields[jsonSObjectQueryProjectionField] = projection
}

func (vm *VM) markJSONSubqueryProjection(value *Value, parentObject, relationship string, parentID storage.ID, userMode bool) {
	_, definition, known := vm.sObjectDefinitionForRead(value.Type)
	if !known || parentID == "" {
		return
	}
	// Task.AccountId and Event.AccountId have no child relationship name, and the
	// derived one is that of WhatId. A named relationship comes first.
	earlier := !vm.newRefusals()
	matches := func(relation storage.Relationship, named bool) bool {
		name := relation.ChildRelationship
		if (name != "") != named {
			return false
		}
		if !named {
			name = derivedVMChildRelationshipName(definition, relation.Field, earlier)
		}
		return relation.Field != "" && relationshipTargetsObject(relation, parentObject) && vmRelationshipNameMatches(vm.relationshipNamespace(relationship), name, relationship)
	}
	at := slices.IndexFunc(definition.Relations, func(relation storage.Relationship) bool { return matches(relation, true) })
	if at < 0 {
		at = slices.IndexFunc(definition.Relations, func(relation storage.Relationship) bool { return matches(relation, false) })
	}
	if at < 0 {
		return
	}
	relation := definition.Relations[at]
	// A user-mode row without its lookup is one whose user cannot read it.
	if _, _, held := objectFieldValue(*value, relation.Field); userMode && !held && !vm.currentUserFieldPermission(value.Type, relation.Field, "isAccessible") {
		return
	}
	projection := value.Fields[jsonSObjectQueryProjectionField]
	ordered := []string{relation.Field, "Id"}
	for _, field := range strings.Split(projection.Text, "\x00") {
		if field != "" && !strings.EqualFold(field, relation.Field) && !strings.EqualFold(field, "Id") {
			ordered = append(ordered, field)
		}
	}
	projection.Text = strings.Join(ordered, "\x00")
	projection.Fields = map[string]Value{relation.Field: platformScalar("Id", string(parentID))}
	value.Fields[jsonSObjectQueryProjectionField] = projection
}

// jsonOneTargetNameProjection marks a parent of a polymorphic lookup with one
// target, such as Opportunity.ContactId. JSON names it Name, as for several
// targets; getSObjectType gives the object. What Salesforce writes in that JSON
// is not measured.
const jsonOneTargetNameProjection = "Name:one"

func jsonNameProjected(value Value) bool {
	mark := value.Fields[jsonSObjectQueryProjectionField].Runtime
	return mark == "Name" || mark == jsonOneTargetNameProjection
}

// severalParentTargets reports a lookup to more than one object. A lookup can
// also be split over several relations, as with person accounts.
func (vm *VM) severalParentTargets(objectName string, relation storage.Relationship) bool {
	if len(relation.ParentObjects) > 1 {
		return true
	}
	if canonical, ok := vm.resolveObjectName(objectName); ok {
		objectName = canonical
	}
	return slices.ContainsFunc(vm.Org.Objects[objectName].Definition.Relations, func(other storage.Relationship) bool {
		return len(other.ParentObjects) > 1 && strings.EqualFold(other.Field, relation.Field)
	})
}
