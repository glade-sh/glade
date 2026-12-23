package storage

import "testing"

// MERGE-BASE PIN: the describe map of PermissionSet holds PermissionSetGroupId
// next to the permission fields. The native counts of Boolean permission fields
// (profile_permissions_system_administrator/tier2) leave it out.
func TestPermissionSetGroupIDIsALookup(t *testing.T) {
	for api := 50; api <= 68; api++ {
		field, ok := ApexPermissionFields("P0", "PermissionSet", api)["permissionsetgroupid"]
		if !ok || field.Type != FieldReference || field.DisplayType != "REFERENCE" {
			t.Errorf("API %d: present=%t type=%q display=%q", api, ok, field.Type, field.DisplayType)
		}
		token, ok, _ := PermissionToken("P0", "PermissionSet", "PermissionSetGroupId", api)
		if !ok || token.Type != FieldReference || token.DisplayType != "REFERENCE" {
			t.Errorf("API %d token: present=%t type=%q display=%q", api, ok, token.Type, token.DisplayType)
		}
	}
}
