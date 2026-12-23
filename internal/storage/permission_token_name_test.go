package storage

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// PermissionTokenName decides before anything else is looked at. It may let a
// name through that no org has, but it must not turn away a permission field
// that one of them has, in any spelling.
func TestPermissionTokenNameCoversEveryField(t *testing.T) {
	profiles := map[string]bool{}
	for _, features := range [][]string{
		{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape},
		{project.StandardFieldEditionDeveloper, "Communities"},
		{project.StandardFieldEditionEnterprise},
	} {
		if profile, known := PermissionCaptureProfile(features); known {
			profiles[profile] = true
		}
	}
	if len(profiles) == 0 {
		t.Fatal("no shape has captured permission rows")
	}
	names := map[string]bool{}
	for profile := range profiles {
		for _, object := range []string{"Profile", "PermissionSet"} {
			for api := 50; api <= 68; api++ {
				for key, field := range ApexPermissionFields(profile, object, api) {
					names[key], names[field.APIName] = true, true
				}
			}
		}
	}
	if len(names) < 100 {
		t.Fatalf("only %d permission fields were captured", len(names))
	}
	for name := range names {
		for _, object := range []string{"Profile", "PermissionSet", "permissionset"} {
			for _, spelling := range []string{name, strings.ToUpper(name), strings.ToLower(name)} {
				if !PermissionTokenName(object, spelling) {
					t.Errorf("%s.%s is turned away", object, spelling)
				}
			}
		}
		if PermissionTokenName("User", name) {
			t.Errorf("User.%s is let through, although only profiles and permission sets have such fields", name)
		}
	}
	for _, name := range []string{"", "Name", "Permission__c", "UserLicenseId"} {
		if PermissionTokenName("Profile", name) {
			t.Errorf("Profile.%s is let through", name)
		}
	}
}
