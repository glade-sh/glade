package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The anonymous and saved-test rows are in the REST route capture ledger.
func TestAutomatedProcessProfileProjectionNativeConformance(t *testing.T) {
	const api = "65.0"
	const source = `
User row = [SELECT ProfileId, Profile.Name FROM User WHERE UserType = 'AutomatedProcess' LIMIT 1];
System.assertNotEquals(null, row.ProfileId);
System.assertEquals(null, row.Profile);
`
	for _, route := range []string{"anonymous", "test"} {
		t.Run(route, func(t *testing.T) {
			org := testDataOrg()
			org.APIVersion = api
			storage.EnsureStandardObject(&org, "Profile")
			storage.EnsureStandardObject(&org, "User")
			const profileID = storage.ID("00e000000000005")
			const userID = storage.ID("005000000000003")
			org.Objects["Profile"].Records[profileID] = storage.Record{
				ID: profileID, Object: "Profile", Fields: map[string]storage.Value{"Name": storage.StringValue("Standard User")},
			}
			org.Objects["User"].Records[userID] = storage.Record{
				ID: userID, Object: "User", Fields: map[string]storage.Value{
					"UserType": storage.StringValue("AutomatedProcess"), "ProfileId": storage.IDValue(profileID),
				},
			}
			machine := New(nil)
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if route == "test" {
				const class = "AutomatedProcessProfileProbe"
				machine.EnableTestContext()
				if err := machine.RegisterMethod(Method{ClassName: class, Name: class + ".probe", APIVersion: api, IsStatic: true, Access: "public", ReturnType: "void", Program: program}); err != nil {
					t.Fatal(err)
				}
				program, err = CompileAnonymous(class + ".probe();")
				if err == nil {
					_, err = machine.ExecuteInClass(program, class)
				}
			} else {
				_, err = machine.Execute(program)
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
