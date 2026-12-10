package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Contact.HasOptedOutOfEmail and Contact.DoNotCall in anonymous Apex and in a
// named test, for a running user without a field grant and with a permission
// set that grants both fields.
func TestContactPreferenceFieldsNativeConformance(t *testing.T) {
	for _, grant := range []string{"ungranted", "granted"} {
		t.Run(grant, func(t *testing.T) {
			behavior := "contact_preference_fields_" + grant
			compareRouteRows(t, behavior, []string{"62.0", "67.0"}, func(root string) {
				if grant == "granted" {
					writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [CapContactPreferenceR2]\n")
				}
			})
		})
	}
}

func TestContactPreferenceFieldMapAPIOrder(t *testing.T) {
	const dir = "testdata/conformance/contact_preference_fields_ungranted"
	for _, order := range [][]string{{"62.0", "63.0"}, {"63.0", "62.0"}} {
		t.Run(order[0]+"_first", func(t *testing.T) {
			machine := newRouteRowsFixture(t, dir, "67.0").machine()
			machine.SetAssumeDeployedPermissionSets(true)
			for _, api := range order {
				source := fmt.Sprintf("System.assertEquals(%t, Schema.SObjectType.Contact.fields.getMap().containsKey('donotcall'));", api == "63.0")
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.Execute(program); err != nil {
					t.Errorf("DoNotCall membership at API %s: %v", api, err)
				}
			}
		})
	}
}
