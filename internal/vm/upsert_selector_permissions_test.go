package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestNamedUserModeUpsertRejectsInvalidCustomSelector(t *testing.T) {
	for _, api := range []string{"57.0", "58.0", "61.0"} {
		for _, selector := range []string{"Missing__c", "Text__c"} {
			for route, source := range map[string]string{
				"statement": "upsert as user row " + selector + ";",
				"Database":  "Database.upsert(row, key, false, AccessLevel.USER_MODE);",
			} {
				t.Run(api+"/"+selector+"/"+route, func(t *testing.T) {
					org := testDataOrg()
					storage.EnsureDeterministicPlatformData(&org)
					org.Objects["Item__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{
						APIName: "Item__c", KeyPrefix: "a00",
						Fields: map[string]storage.Field{
							"Text__c": {APIName: "Text__c", Type: storage.FieldString},
						},
					}}
					machine := New(nil)
					machine.SetOrg(&org)
					machine.EnableTestContext()
					if machine.currentUserProfileName(machine.fieldPermissionPrincipal()) != "System Administrator" {
						t.Fatal("probe requires the standard administrator")
					}
					machine.currentMethod = Method{ClassName: "SelectorProbe", APIVersion: api}
					machine.Globals["row"] = Object("Item__c")
					machine.Globals["key"] = sObjectFieldToken("Item__c", selector)
					program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					_, err = machine.Execute(program)
					if err == nil || !strings.Contains(err.Error(), "System.SObjectException: Invalid field for upsert, must be an External Id custom or standard indexed field: "+selector) {
						t.Fatalf("unexpected selector result: %v", err)
					}
				})
			}
		}
	}
}
