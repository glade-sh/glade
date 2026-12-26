package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func addSOQLNamespaceCollision(org *storage.OrgState, namespace string) {
	account := org.Objects["Account"]
	for _, field := range []string{"ReleaseFlag__c", namespace + "__ReleaseFlag__c"} {
		account.Definition.Fields[field] = storage.Field{APIName: field, Type: storage.FieldString}
	}
	account.Records["001000000000901AAA"] = storage.Record{
		ID: "001000000000901AAA", Object: "Account",
		Fields: map[string]storage.Value{
			"ReleaseFlag__c": storage.StringValue("local"), namespace + "__ReleaseFlag__c": storage.StringValue("packaged"),
		},
	}
	org.Objects["Account"] = account
}

func TestSOQLUserModeAuthorizesExecutionNamespace(t *testing.T) {
	for _, orgNamespace := range []string{"subscriber", "pkg"} {
		for _, grantedField := range []string{"ReleaseFlag__c", "pkg__ReleaseFlag__c"} {
			t.Run(orgNamespace+"/"+grantedField, func(t *testing.T) {
				org, user := permissionAugmentOrg(t)
				org.Namespace = orgNamespace
				addSOQLNamespaceCollision(&org, "pkg")
				profileID := storage.ID(stringField(user, "ProfileId"))
				org.Objects["ObjectPermissions"].Records["110000000000901"] = storage.Record{
					ID: "110000000000901", Object: "ObjectPermissions",
					Fields: map[string]storage.Value{
						"ParentId": storage.IDValue(profileID), "SObjectType": storage.StringValue("Account"),
						"PermissionsRead": storage.BooleanValue(true),
					},
				}
				org.Objects["FieldPermissions"].Records["0FP000000000901"] = storage.Record{
					ID: "0FP000000000901", Object: "FieldPermissions",
					Fields: map[string]storage.Value{
						"ParentId": storage.IDValue(profileID), "SObjectType": storage.StringValue("Account"),
						"Field": storage.StringValue("Account." + grantedField), "PermissionsRead": storage.BooleanValue(true),
					},
				}
				machine := New(nil)
				machine.SetOrg(&org)
				machine.currentMethod = Method{APIVersion: "67.0", SourceContextBound: true, Namespace: "pkg"}
				machine.executionUser = user
				if !machine.currentUserObjectPermission("Account", "isAccessible") {
					t.Fatal("fixture requires Account read access")
				}
				rows, err := machine.executeSOQL("SELECT ReleaseFlag__c FROM Account WITH USER_MODE", &Result{})
				if grantedField == "ReleaseFlag__c" {
					if err == nil || !strings.Contains(err.Error(), "ReleaseFlag__c") {
						t.Fatalf("expected a field denial for the packaged projection, got %v", err)
					}
					return
				}
				if err != nil || len(rows.Coll.GetList()) != 1 || rows.Coll.GetList()[0].Fields["pkg__ReleaseFlag__c"].Text != "packaged" {
					t.Fatalf("packaged grant should permit the packaged field, got %v, %v", rows, err)
				}
			})
		}
	}
}

func TestSOQLDefaultKeyLookupAuthorizesExecutionNamespace(t *testing.T) {
	const api = "67.0"
	org := testDataOrg()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
	storage.EnsureDeterministicPlatformData(&org)
	addSOQLNamespaceCollision(&org, "pkg")
	account := org.Objects["Account"]
	for _, name := range []string{"ReleaseFlag__c", "pkg__ReleaseFlag__c"} {
		field := account.Definition.Fields[name]
		field.DisplayType = "STRING"
		field.Length = 255
		account.Definition.Fields[name] = field
	}

	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	user := machine.fieldPermissionPrincipal()
	if machine.currentUserProfileName(user) != "System Administrator" {
		t.Fatal("fixture requires the test administrator")
	}
	org.Objects["FieldPermissions"].Records["0FP000000000901"] = storage.Record{
		ID: "0FP000000000901", Object: "FieldPermissions",
		Fields: map[string]storage.Value{
			"ParentId":        storage.IDValue(storage.ID(stringField(user, "ProfileId"))),
			"SObjectType":     storage.StringValue("Account"),
			"Field":           storage.StringValue("Account.pkg__ReleaseFlag__c"),
			"PermissionsRead": storage.BooleanValue(true),
		},
	}
	body, err := CompileAnonymousWithOptions(`
		return [SELECT ReleaseFlag__c FROM Account WHERE ReleaseFlag__c = 'packaged'];
	`, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{
		Name: "ReleaseFlagProbe", Namespace: "pkg", IsTest: true,
		Methods: map[string]Method{
			"probe": {
				Name: "ReleaseFlagProbe.probe", ClassName: "ReleaseFlagProbe",
				IsStatic: true, APIVersion: api, ReturnType: "List<Account>", Program: body,
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	rows, err := machine.CallStatic("pkg.ReleaseFlagProbe.probe", nil)
	if err != nil || len(rows.Coll.GetList()) != 1 || rows.Coll.GetList()[0].Fields["pkg__ReleaseFlag__c"].Text != "packaged" {
		t.Fatalf("packaged grant should permit the keyed lookup, got %v, %v", rows, err)
	}
}

func TestSOQLAnonymousAndTriggerKeepOrgNamespace(t *testing.T) {
	for _, trigger := range []bool{false, true} {
		label := "anonymous"
		if trigger {
			label = "trigger"
		}
		t.Run(label, func(t *testing.T) {
			org := testDataOrg()
			org.Namespace = "orgpkg"
			addSOQLNamespaceCollision(&org, "orgpkg")
			machine := New(nil)
			machine.SetOrg(&org)
			machine.currentMethod = Method{APIVersion: "62.0", SourceContextBound: true}
			machine.currentTrigger = trigger
			if trigger {
				machine.activeTriggerNamespaces = []string{"dependency"}
			}
			rows, err := machine.executeSOQL("SELECT ReleaseFlag__c FROM Account", &Result{})
			if err != nil || len(rows.Coll.GetList()) != 1 || rows.Coll.GetList()[0].Fields["orgpkg__ReleaseFlag__c"].Text != "packaged" {
				t.Fatalf("expected field from the org namespace, got %v, %v", rows, err)
			}
		})
	}
}
