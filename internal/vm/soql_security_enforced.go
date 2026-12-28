package vm

import (
	"fmt"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// WITH SECURITY_ENFORCED checks the fields of the select list, aggregate and
// date function arguments included. WHERE, ORDER BY and GROUP BY check only
// that the user can traverse a relationship they name, not the fields.
// The polymorphic relationships of securityEnforcedPolymorphicPaths are
// refused, and those of securityEnforcedChildPaths in a child query. For the
// rest a child query keeps the shared checks: its other rows cover only a
// selected own field (Ag7Se kid_ses), Owner.Name (Ag7Or q26) and an object
// without access. Rows: apextest/testdata/conformance/
// user_mode_access_modes (Ag7Dot, Ag7SeB, Ag7SeAd, Ag7Poly), APIs 50.0-62.0,
// and security_enforced_paths (Ag7Rt), APIs 50.0 and 62.0.

func securityEnforcedSystemRelationship(name string) bool {
	return strings.EqualFold(name, "Owner") || strings.EqualFold(name, "CreatedBy") || strings.EqualFold(name, "LastModifiedBy")
}

func securityEnforcedDenied() error {
	return newExceptionError("QueryException", "Insufficient permissions: secure query included inaccessible field")
}

// securityEnforcedPolymorphic returns the refusal for a Name or Type read
// through a polymorphic relationship in one place of a root or child query.
// WHERE refuses its Id too (security_enforced_lookups sweep.tsv), and so does
// the select list of a child query (security_enforced_child_polymorphic
// tasks_who_id). Other leaves have no row.
func (vm *VM) securityEnforcedPolymorphic(objectName, path, place string, child bool) error {
	parts := vm.securityEnforcedPathParts(objectName, path)
	if len(parts) != 2 {
		return nil
	}
	switch strings.ToLower(parts[1]) {
	case "name", "type":
	case "id":
		if place != securityEnforcedInWhere && !(child && place == securityEnforcedInSelect) {
			return nil
		}
	default:
		return nil
	}
	refusal, ok := securityEnforcedRefusalFor(objectName, parts[0], child)
	if !ok || !slices.Contains(refusal.places, place) {
		return nil
	}
	return newExceptionError("QueryException", fmt.Sprintf("Polymorphic field %s is not supported in query using WITH SECURITY_ENFORCED", refusal.relationship))
}

// securityEnforcedPolymorphicQuery returns the polymorphic refusal of any
// clause. It wins over an object the user cannot read (security_enforced_paths,
// ContactPointEmail.Parent, PermissionSet.License).
func (vm *VM) securityEnforcedPolymorphicQuery(objectName string, query soql.Query, child bool) error {
	check := func(expression, place string) error {
		name, argument, function := userModeSelectExpression(expression)
		if !function {
			return vm.securityEnforcedPolymorphic(objectName, name, place, child)
		}
		if place == securityEnforcedInSelect {
			place = securityEnforcedInAggregate
		}
		return vm.securityEnforcedPolymorphic(objectName, argument, place, child)
	}
	for _, clause := range []struct {
		place string
		paths []string
	}{
		{securityEnforcedInSelect, query.Fields},
		{securityEnforcedInWhere, soqlConditionFields(query.Where)},
		{securityEnforcedInGroup, query.GroupBy},
	} {
		for _, path := range clause.paths {
			if err := check(path, clause.place); err != nil {
				return err
			}
		}
	}
	for _, order := range query.Order {
		if err := check(order.Field, securityEnforcedInOrder); err != nil {
			return err
		}
	}
	return nil
}

func (vm *VM) securityEnforcedPathParts(objectName, path string) []string {
	parts := strings.Split(strings.TrimSpace(path), ".")
	if len(parts) > 1 && vm.soqlFieldQualifierMatchesObject(objectName, parts[0]) {
		parts = parts[1:]
	}
	return parts
}

// securityEnforcedStep is one relationship of a path. target is empty when the
// name is unknown or has several targets. shared reports that the general relationship checks
// know the same single target.
func (vm *VM) securityEnforcedStep(objectName, part, next string) (relation storage.Relationship, target string, shared bool) {
	relation, ok := vm.parentRelationshipMetadata(objectName, part)
	if !ok || len(relation.ParentObjects) == 0 {
		return relation, "", false
	}
	target, shared = relation.ParentObjects[0], len(relation.ParentObjects) == 1
	switch {
	case shared:
	case strings.EqualFold(part, "Folder"):
		target = "Folder"
	case strings.EqualFold(part, "Owner") && (strings.EqualFold(next, "Profile") || strings.EqualFold(next, "UserRole")):
		// The entity Name has the two relationships of a user.
		target = "User"
	default:
		return relation, "", false
	}
	if target, ok = vm.resolveObjectName(target); !ok {
		return relation, "", false
	}
	return relation, target, shared
}

// securityEnforcedSeveralTargets reports a path that starts with a polymorphic
// relationship, such as Parent.Name on Note.
func (vm *VM) securityEnforcedSeveralTargets(objectName, path string) bool {
	parts := vm.securityEnforcedPathParts(objectName, path)
	relation, ok := vm.parentRelationshipMetadata(objectName, parts[0])
	return ok && len(parts) > 1 && len(relation.ParentObjects) > 1
}

// securityEnforcedPath walks a field path. exists reports that every step
// names a relationship with a known target, or Owner as the last one, and the
// leaf is a known field; traversable that the user can read each lookup and
// parent object. leafObject names the leaf's object, "Name" for an owner, when
// the general checks cannot follow the path.
func (vm *VM) securityEnforcedPath(objectName, path string) (exists, traversable bool, leafObject string) {
	parts := vm.securityEnforcedPathParts(objectName, path)
	leaf := parts[len(parts)-1]
	current, traversable, shared := objectName, true, true
	for i, part := range parts[:len(parts)-1] {
		relation, target, single := vm.securityEnforcedStep(current, part, parts[i+1])
		if target == "" {
			if i == len(parts)-2 && len(relation.ParentObjects) > 1 && strings.EqualFold(part, "Owner") {
				return securityEnforcedOwnerField(leaf), traversable, "Name"
			}
			return false, false, ""
		}
		shared = shared && single
		// The record's own audit and owner relationships are always open.
		if !securityEnforcedSystemRelationship(part) {
			// RecordTypeId has no field permission on any object.
			if lookup, found := vm.soqlRelationshipReferenceFieldName(current, relation); found && !strings.EqualFold(target, "RecordType") &&
				!vm.currentUserFieldPermissionWithScope(current, lookup, "isAccessible", "") {
				traversable = false
			}
			if !vm.currentUserObjectPermissionWithScope(target, "isAccessible", "") {
				traversable = false
			}
		}
		current = target
	}
	if !strings.EqualFold(leaf, "Id") {
		if _, known := vm.queryFieldName(vm.Org.Objects[current].Definition, leaf); !known {
			return false, false, ""
		}
	}
	if !shared {
		leafObject = current
	}
	return true, traversable, leafObject
}

// securityEnforcedOwnerField reports a field that Salesforce reads through a
// user or queue owner. The parent is then the entity Name, not User
// (security_enforced_paths, and security_enforced_lookups Ag7Ow and Ag7Nm).
func securityEnforcedOwnerField(leaf string) bool {
	switch strings.ToLower(leaf) {
	case "id", "name", "type", "email", "alias", "firstname", "lastname", "username", "isactive", "title", "phone", "profileid", "userroleid":
		return true
	}
	return false
}

// securityEnforcedOwnerMissing returns the answer for a path that leaves the
// entity Name: a field other than those above, or a relationship other than
// Profile, UserRole and RecordType. NameOrAlias and RecordTypeId exist there,
// but Salesforce does not always return them; the shared checks judge them.
func (vm *VM) securityEnforcedOwnerMissing(objectName, path string, function bool) error {
	parts := vm.securityEnforcedPathParts(objectName, path)
	owner := slices.IndexFunc(parts, func(part string) bool { return strings.EqualFold(part, "Owner") })
	if owner < 0 || owner == len(parts)-1 || !vm.securityEnforcedOwnerPath(objectName, parts[:owner+2]) {
		return nil
	}
	next := parts[owner+1]
	if owner+2 == len(parts) {
		if securityEnforcedOwnerField(next) || strings.EqualFold(next, "NameOrAlias") || strings.EqualFold(next, "RecordTypeId") {
			return nil
		}
		if function {
			return newExceptionError("QueryException", fmt.Sprintf("Invalid field: '%s'", path))
		}
		return newExceptionError("QueryException", soql.MissingColumnMessage(next, "Name"))
	}
	if function || strings.EqualFold(next, "Profile") || strings.EqualFold(next, "UserRole") || strings.EqualFold(next, "RecordType") {
		return nil
	}
	return newExceptionError("QueryException", soql.MissingRelationshipMessage(next, "field path"))
}

// securityEnforcedOwnerProblem applies securityEnforcedOwnerMissing to every
// clause. It wins over an object that the user cannot read. Where the clause is
// removed (67.0 and later), Salesforce reports that first, except for the
// select list and a missing relationship in WHERE (Ag7Ow and Ag7Nm, 68.0).
func (vm *VM) securityEnforcedOwnerProblem(objectName string, query soql.Query) error {
	if err := vm.securityEnforcedMemberType(objectName, query); err != nil {
		return err
	}
	for _, field := range query.Fields {
		name, argument, function := userModeSelectExpression(field)
		if function && !userModeValueFunction(name) {
			continue
		}
		if !function {
			argument = name
		}
		if err := vm.securityEnforcedOwnerMissing(objectName, argument, function); err != nil {
			return err
		}
	}
	removed := apexversion.Enabled(vm.currentMethod.APIVersion, apexversion.SecureDefaults)
	paths := soqlConditionFields(query.Where)
	if !removed {
		paths = append(paths, query.GroupBy...)
		for _, order := range query.Order {
			paths = append(paths, order.Field)
		}
	}
	for _, path := range paths {
		if parts := vm.securityEnforcedPathParts(objectName, path); strings.Contains(path, "(") ||
			removed && len(parts) > 1 && strings.EqualFold(parts[len(parts)-2], "Owner") {
			continue
		}
		if err := vm.securityEnforcedOwnerMissing(objectName, path, false); err != nil {
			return err
		}
	}
	return nil
}

// securityEnforcedClause checks a WHERE, ORDER BY or GROUP BY entry. handled
// is false for paths without a row, which keep the shared checks.
func (vm *VM) securityEnforcedClause(objectName, expression, place string) (handled bool, err error) {
	if name, argument, function := userModeSelectExpression(expression); function {
		expression = argument
	} else {
		expression = name
	}
	parts := vm.securityEnforcedPathParts(objectName, expression)
	if len(parts) < 2 {
		return true, nil
	}
	if err := vm.securityEnforcedPolymorphic(objectName, expression, place, false); err != nil {
		return true, err
	}
	if place == securityEnforcedInOrder && vm.securityEnforcedOrderAnswers(objectName, parts) {
		return true, nil
	}
	exists, traversable, _ := vm.securityEnforcedPath(objectName, expression)
	if !exists {
		return false, nil
	}
	if !traversable {
		return true, securityEnforcedDenied()
	}
	return true, nil
}

// securityEnforcedOrderAnswers reports an ORDER BY of the Name behind two
// polymorphic lookups that Salesforce answers, for an administrator and a
// Standard User (security_enforced_child_polymorphic order_record, order_setup).
func (vm *VM) securityEnforcedOrderAnswers(objectName string, parts []string) bool {
	if len(parts) != 2 || !strings.EqualFold(parts[1], "Name") {
		return false
	}
	switch strings.ToLower(objectName + "." + parts[0]) {
	case "recordaction.record":
		return vm.currentUserFieldPermissionWithScope(objectName, "RecordId", "isAccessible", "")
	case "setupentityaccess.setupentity":
		return vm.currentUserFieldPermissionWithScope(objectName, "SetupEntityId", "isAccessible", "")
	}
	return false
}

// securityEnforcedSelected judges a selected field without a function. done
// means that no further check applies: a custom field that does not exist,
// whose own error wins (Ag7SeB np_sel_eq), and a field of a user or queue
// owner. A relationship that the user cannot go through refuses its Id too.
func (vm *VM) securityEnforcedSelected(objectName, name string) (done bool, err error) {
	parts := vm.securityEnforcedPathParts(objectName, name)
	if len(parts) == 1 {
		if _, qualified := namespaceTokenPrefix(parts[0]); qualified {
			return false, nil
		}
		exists, _, _ := vm.securityEnforcedPath(objectName, parts[0])
		return !exists && isCustomSchemaName(parts[0]), nil
	}
	exists, traversable, leafObject := vm.securityEnforcedPath(objectName, name)
	if !exists {
		return false, nil
	}
	if !traversable {
		return true, securityEnforcedDenied()
	}
	leaf := parts[len(parts)-1]
	switch {
	case leafObject == "":
		return false, nil
	case leafObject != "Name":
		if !strings.EqualFold(leaf, "Id") && !vm.currentUserFieldPermissionWithScope(leafObject, leaf, "isAccessible", "") {
			return true, securityEnforcedDenied()
		}
	case strings.EqualFold(leaf, "ProfileId") || strings.EqualFold(leaf, "UserRoleId"):
		// The owner's profile and role follow the user's access when selected,
		// but not in a clause (Ag7Ow reader Owner.ProfileId, Owner.UserRoleId).
		if !vm.currentUserFieldPermissionWithScope("User", leaf, "isAccessible", "") || !vm.currentUserObjectPermissionWithScope(leaf[:len(leaf)-2], "isAccessible", "") {
			return true, securityEnforcedDenied()
		}
	}
	return true, nil
}

// securityEnforcedOwnerName reports a selected Owner.Name of a user or queue.
func (vm *VM) securityEnforcedOwnerName(objectName, field string) bool {
	path, _, function := userModeSelectExpression(field)
	parts := vm.securityEnforcedPathParts(objectName, path)
	return !function && len(parts) == 2 && strings.EqualFold(parts[1], "Name") && vm.securityEnforcedOwnerPath(objectName, parts)
}

// securityEnforcedOwnerPath reports an existing path whose last relationship
// is an owner that can be a user or a queue.
func (vm *VM) securityEnforcedOwnerPath(objectName string, parts []string) bool {
	if !strings.EqualFold(parts[len(parts)-2], "Owner") {
		return false
	}
	current := objectName
	for _, part := range parts[:len(parts)-1] {
		relation, ok := vm.parentRelationshipMetadata(current, part)
		if !ok {
			return false
		}
		if len(relation.ParentObjects) > 1 {
			return true
		}
		if current, ok = vm.resolveObjectName(relation.ParentObjects[0]); !ok {
			return false
		}
	}
	return false
}

// securityEnforcedChildLookup refuses a child query whose lookup to its parent,
// custom or standard, the user cannot read. It comes before the checks of the
// child's clauses. A required or master-detail field, and a standard field that
// cannot be empty, have no field permission. An unreadable child object keeps
// its own answer.
// NATIVE security_enforced_lookups/org.tsv Ag7Or q22 q23, Ag7Ck, APIs 50.0 and 62.0.
func (vm *VM) securityEnforcedChildLookup(parent string, query soql.Query, relationship string) error {
	if !vm.newRefusals() {
		return nil
	}
	child := query.Object
	denied := false
	for _, target := range vm.lazyChildRelationshipLookup(parent, relationship).Targets {
		if !strings.EqualFold(target.ChildName, child) {
			continue
		}
		lookup := target.LookupField
		_, field, known := vm.sObjectFieldDefinition(child, lookup)
		custom := isCustomSchemaName(lookup)
		if !known || field.Required || field.MasterDetail ||
			!storage.FieldFlagValue(field.Permissionable, custom) || !custom && !storage.FieldFlagValue(field.Nillable, false) ||
			vm.currentUserFieldPermissionWithScope(child, lookup, "isAccessible", "") {
			return nil
		}
		denied = true
	}
	if !denied || !vm.currentUserObjectPermissionWithScope(child, "isAccessible", "") {
		return nil
	}
	if err := vm.securityEnforcedPolymorphicQuery(child, query, true); err != nil {
		return err
	}
	return securityEnforcedDenied()
}

// securityEnforcedMemberType refuses the Type of a lookup to a user or a group,
// which Salesforce reads as a User; Owner is the entity Name and has one. Name
// and Id answer. Where the clause is removed (67.0 and later), Salesforce
// reports that first outside the select list.
// NATIVE security_enforced_lookups/org.tsv Ag7Px GroupMember.UserOrGroup.Type
func (vm *VM) securityEnforcedMemberType(objectName string, query soql.Query) error {
	if !vm.newRefusals() {
		return nil
	}
	check := func(expression string) error {
		name, argument, function := userModeSelectExpression(expression)
		if !function {
			argument = name
		}
		parts := vm.securityEnforcedPathParts(objectName, argument)
		if len(parts) != 2 || strings.EqualFold(parts[0], "Owner") || !strings.EqualFold(parts[1], "Type") {
			return nil
		}
		// A lookup refused as polymorphic keeps that answer.
		if _, refused := securityEnforcedRefusalFor(objectName, parts[0], false); refused {
			return nil
		}
		relation, ok := vm.parentRelationshipMetadata(objectName, parts[0])
		if !ok || len(relation.ParentObjects) != 2 || !slices.ContainsFunc(relation.ParentObjects, func(target string) bool { return strings.EqualFold(target, "User") }) ||
			!slices.ContainsFunc(relation.ParentObjects, func(target string) bool { return strings.EqualFold(target, "Group") }) {
			return nil
		}
		if function {
			return newExceptionError("QueryException", fmt.Sprintf("Invalid field: '%s'", argument))
		}
		return newExceptionError("QueryException", soql.MissingColumnMessage(parts[1], "User"))
	}
	paths := query.Fields
	if !apexversion.Enabled(vm.currentMethod.APIVersion, apexversion.SecureDefaults) {
		paths = append(append(slices.Clone(paths), soqlConditionFields(query.Where)...), query.GroupBy...)
		for _, order := range query.Order {
			paths = append(paths, order.Field)
		}
	}
	for _, path := range paths {
		if err := check(path); err != nil {
			return err
		}
	}
	return nil
}
