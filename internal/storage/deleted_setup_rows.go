package storage

// KeepsNoDeletedRow reports the setup objects whose rows are gone at once when they are
// deleted: ALL ROWS does not find them, nothing brings them back but a rollback, and no
// reader may count them.
//
// NATIVE apextest/testdata/conformance/deleted_setup_rows/org.tsv del_* istest 49.0, 50.0, 67.0
func KeepsNoDeletedRow(object string) bool {
	switch object {
	case "FieldPermissions", "Group", "GroupMember", "ObjectPermissions", "PermissionSet", "PermissionSetAssignment",
		"PermissionSetGroup", "PermissionSetGroupComponent", "QueueSobject", "SetupEntityAccess", "UserRole":
		return true
	}
	return false
}

// RemovesDeletedRow reports that the delete takes the row out of the org. A permission set
// group and its members stay, marked as deleted, for UserGrantsAt: an assignment of a
// deleted group gives nothing, and a member that was taken out counts in a test until the
// group is calculated.
func RemovesDeletedRow(object string) bool {
	return KeepsNoDeletedRow(object) && object != "PermissionSetGroup" && object != "PermissionSetGroupComponent"
}
