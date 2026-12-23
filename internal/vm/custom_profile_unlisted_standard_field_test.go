package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A profile deployed with an object grant and no field rows loses optional
// standard fields, but a shipped profile with the same shape keeps them: the
// native field permission rows list their Account and Contact fields.
func TestCustomProfileUnlistedStandardFieldSkipsShippedProfiles(t *testing.T) {
	org := storage.NewOrgState()
	org.APIVersion = "62.0"
	for _, name := range []string{"Account", "Contact", "ObjectPermissions", "FieldPermissions"} {
		storage.EnsureStandardObject(&org, name)
	}
	const profile = "00e000000000099"
	for id, object := range map[storage.ID]string{"110000000000090": "Account", "110000000000091": "Contact"} {
		org.Objects["ObjectPermissions"].Records[id] = storage.Record{ID: id, Object: "ObjectPermissions", Fields: map[string]storage.Value{
			"ParentId": storage.IDValue(profile), "SObjectType": storage.StringValue(object),
			"PermissionsRead": storage.BooleanValue(true),
		}}
	}
	machine := New(nil)
	machine.SetOrg(&org)
	for _, tc := range []struct {
		name, object, field string
		denied              bool
	}{
		{"Deployed Custom Profile", "Account", "Description", true},
		{"Deployed Custom Profile", "Contact", "Phone", true},
		{"Contract Manager", "Account", "Description", false},
		{"Contract Manager", "Contact", "Phone", false},
		{"Solution Manager", "Account", "Phone", false},
		{"Marketing User", "Contact", "Phone", false},
	} {
		if got := machine.customProfileUnlistedStandardField(tc.name, profile, "", tc.object, tc.field, "isAccessible"); got != tc.denied {
			t.Errorf("%s %s.%s denied = %v, want %v", tc.name, tc.object, tc.field, got, tc.denied)
		}
	}
}
