package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// nameColumn asks soql.NameColumn for a lookup of an object.
func (vm *VM) nameColumn(source string, relation storage.Relationship, name string) bool {
	if canonical, ok := vm.resolveObjectName(source); ok {
		source = canonical
	}
	return soql.NameColumn(vm.Org.Objects[source].Definition, relation, name)
}

// nameColumnAccess judges, in user mode, what stands behind a lookup to several
// objects. The objects are not asked one by one: the user needs the lookup, View
// Roles for a role, and View Setup for a profile or record type. handled is
// false for any other lookup, and where the objects have to be asked after all.
//
// NATIVE owner_name_fields/org.tsv OfpTestA to OfpTestG istest 62.0, 67.0, 68.0
func (vm *VM) nameColumnAccess(source, relationship string, relation storage.Relationship, rest []string, permissionSetID string) (handled bool, err error) {
	if !vm.newRefusals() || len(relation.ParentObjects) < 2 || !vm.pointsToName(source, relation) {
		return false, nil
	}
	next := rest[0]
	refused := func() error {
		if len(rest) == 1 {
			return newExceptionError("QueryException", soql.MissingColumnMessage(next, "Name"))
		}
		return newExceptionError("QueryException", soql.MissingRelationshipMessage(next, "field path"))
	}
	if !vm.nameColumn(source, relation, next) {
		return true, refused()
	}
	lookup, found := vm.soqlRelationshipReferenceFieldName(source, relation)
	if !found || !vm.currentUserFieldPermissionWithScope(source, lookup, "isAccessible", permissionSetID) {
		return true, newExceptionError("QueryException", userModeMissingRelationMessage(relationship, source))
	}
	switch strings.ToLower(next) {
	case "userrole", "userroleid":
		if !vm.currentUserViews("PermissionsViewRoles") {
			return true, refused()
		}
	case "profile", "profileid", "recordtype", "recordtypeid":
		if !vm.currentUserViews("PermissionsViewSetup") {
			return true, refused()
		}
	}
	onlyOwners := !slices.ContainsFunc(relation.ParentObjects, func(parent string) bool {
		return !strings.EqualFold(parent, "User") && !strings.EqualFold(parent, "Group")
	})
	switch {
	case strings.EqualFold(next, "Id"), strings.EqualFold(next, "Name"), strings.EqualFold(next, "Type"):
		return true, nil
	case soql.NameColumnOfUser(relation, next):
		// The query gives null behind any record but a user. Where it does not,
		// the user needs the right to the column on every object that it may
		// come from.
		// A queue has an e-mail address, which stays the value of the queue: no
		// row has one with an address.
		if strings.EqualFold(next, "Email") && slices.ContainsFunc(relation.ParentObjects, func(parent string) bool { return strings.EqualFold(parent, "Group") }) {
			return false, nil
		}
		return vm.nullNameColumns || onlyOwners, nil
	}
	// The value of the record itself, such as the first name of a contact.
	return onlyOwners, nil
}

// currentUserViews reports View Roles or View Setup. The profile Standard User
// has both, and Glade keeps no user permissions for it.
func (vm *VM) currentUserViews(permission string) bool {
	return vm.currentUserHasAnyPermission(permission) || vm.currentUserProfileName(vm.permissionHolder()) == "Standard User"
}

// nameRelationship reports a relationship of the entity Name. It is null behind
// a record that is no user.
func nameRelationship(name string) bool {
	switch strings.ToLower(name) {
	case "profile", "userrole", "recordtype":
		return true
	}
	return false
}
