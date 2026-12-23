package vm

import (
	"maps"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// orgWithReadableMetadataTargets removes the custom metadata records a user
// mode query does not see: a record is hidden when one of its metadata
// relationship fields points to an object or a field the user cannot read.
// The selected columns do not matter, and the removal comes before WHERE,
// LIMIT, OFFSET and COUNT(). A record that points to a hidden record stays, with
// an empty parent. Child rows and the rows of a semi-join follow the same rule.
// System mode sees every record. Top-level anonymous Apex reads in user mode at
// every API version.
func (vm *VM) orgWithReadableMetadataTargets(org *storage.OrgState, query soql.Query) *storage.OrgState {
	if org == nil || !hasSuffixFold(query.Object, "__mdt") ||
		!strings.EqualFold(query.SecurityMode, "USER_MODE") && !vm.inTopLevelAnonymousSource() {
		return org
	}
	readable := map[string]bool{}
	seen := map[string]bool{}
	view := org
	for pending := vm.queriedMetadataObjects(query.Object, query); len(pending) > 0; pending = pending[1:] {
		name, ok := storage.ResolveObjectName(*org, pending[0])
		if !ok || seen[name] {
			continue
		}
		seen[name] = true
		state := org.Objects[name]
		if !storage.IsCustomMetadataDefinition(state.Definition) {
			continue
		}
		for _, field := range state.Definition.Fields {
			for _, target := range field.ReferenceTo {
				if hasSuffixFold(target, "__mdt") {
					pending = append(pending, target)
				}
			}
		}
		visible := vm.readableMetadataRecords(org, state, readable)
		if len(visible) == len(state.Records) {
			continue
		}
		if view == org {
			filtered := *org
			filtered.Objects = maps.Clone(org.Objects)
			view = &filtered
		}
		state.SetRecords(visible)
		view.Objects[name] = state
	}
	return view
}

// queriedMetadataObjects lists the object of a query, of its child queries and
// of its semi-joins.
func (vm *VM) queriedMetadataObjects(object string, query soql.Query) []string {
	objects := []string{object}
	for _, child := range query.ChildQueries {
		if name, ok := vm.soqlChildRelationshipObject(object, child.Relationship); ok {
			objects = append(objects, vm.queriedMetadataObjects(name, child.Query)...)
		}
	}
	var semiJoins func(*soql.Condition)
	semiJoins = func(condition *soql.Condition) {
		if condition == nil {
			return
		}
		if inner := condition.Subquery; inner != nil {
			objects = append(objects, vm.queriedMetadataObjects(inner.Object, *inner)...)
		}
		for i := range condition.And {
			semiJoins(&condition.And[i])
		}
		for i := range condition.Or {
			semiJoins(&condition.Or[i])
		}
	}
	semiJoins(query.Where)
	return objects
}

func (vm *VM) readableMetadataRecords(org *storage.OrgState, state storage.ObjectState, readable map[string]bool) map[storage.ID]storage.Record {
	var relationships []storage.Field
	for _, field := range state.Definition.Fields {
		if len(field.ReferenceTo) == 1 && metadataSchemaTarget(field.ReferenceTo[0]) {
			relationships = append(relationships, field)
		}
	}
	if len(relationships) == 0 {
		return state.Records
	}
	visible := make(map[storage.ID]storage.Record, len(state.Records))
records:
	for id, record := range state.Records {
		for _, field := range relationships {
			object, name := soql.MetadataRelationshipTarget(*org, state.Definition, record, field)
			if object == "" {
				continue
			}
			key := strings.ToLower(object + "." + name)
			allowed, known := readable[key]
			if !known {
				allowed = vm.metadataTargetReadable(object, name)
				readable[key] = allowed
			}
			if !allowed {
				continue records
			}
		}
		visible[id] = record
	}
	return visible
}

func metadataSchemaTarget(object string) bool {
	return strings.EqualFold(object, "EntityDefinition") || strings.EqualFold(object, "FieldDefinition") || strings.EqualFold(object, "EntityParticle")
}

// metadataTargetReadable reports whether the user can read an object (empty
// field name) or a field. A target the org does not know stays readable.
func (vm *VM) metadataTargetReadable(objectName, fieldName string) bool {
	object, _, ok := vm.describeObjectDefinition(objectName)
	if !ok {
		return true
	}
	if !vm.currentUserObjectPermission(object, "isAccessible") {
		return false
	}
	if fieldName == "" {
		return true
	}
	_, field, ok := vm.sObjectFieldDefinition(object, fieldName)
	if !ok {
		return true
	}
	if !vm.currentUserFieldPermission(object, field.APIName, "isAccessible") {
		return false
	}
	// The administrator owes an optional custom field to a field grant at
	// every API version on this route.
	user := vm.fieldPermissionPrincipal()
	if vm.currentUserProfileName(user) == "System Administrator" && isCustomSchemaName(field.APIName) &&
		!vm.customFieldHasIntrinsicAccess(object, field.APIName) && !vm.installedManagedPackageObject(object) {
		return vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), object, field.APIName, "isAccessible")
	}
	return true
}
