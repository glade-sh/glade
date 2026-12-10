package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPermissionSetAssignmentIsActiveDynamicPut(t *testing.T) {
	// g2p_application_menu/org.tsv:299 records the string put before insert.
	program, err := CompileAnonymousWithOptions(`
PermissionSetAssignment fresh = new PermissionSetAssignment();
try {
    fresh.put('IsActive', false);
    System.assert(false, 'Uninserted assignment accepted IsActive');
} catch (SObjectException e) {
    System.assertEquals('Field IsActive is not editable', e.getMessage());
}
PermissionSetAssignment saved = [SELECT Id, IsActive FROM PermissionSetAssignment
    WHERE AssigneeId = :UserInfo.getUserId() LIMIT 1];
try {
    saved.put('IsActive', false);
    System.assert(false, 'Persisted assignment accepted IsActive');
} catch (SObjectException e) {
    System.assertEquals('Field IsActive is not editable', e.getMessage());
}
System.assertEquals(true, saved.IsActive);
`, CompileOptions{APIVersion: "62.0"})
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.APIVersion = "62.0"
	storage.EnsureDeterministicPlatformData(&org)
	storage.EnsureStandardObject(&org, "PermissionSetAssignment")
	machine := New(nil)
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestPermissionSetAssignmentDescribeReferenceTargets(t *testing.T) {
	// standard_describe_profiles/P0/api{62,67}/granted/describes.json.gz
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(`
Schema.DescribeFieldResult active = PermissionSetAssignment.IsActive.getDescribe();
System.assertEquals(Schema.DisplayType.Boolean, active.getType());
System.assertEquals(false, active.isCreateable());
System.assertEquals(false, active.isUpdateable());
System.assertEquals(false, active.isNillable());
System.assertEquals(0, active.getReferenceTo().size());
System.assertEquals(new List<Schema.SObjectType>{User.SObjectType},
    PermissionSetAssignment.AssigneeId.getDescribe().getReferenceTo());
System.assertEquals(new List<Schema.SObjectType>{PermissionSet.SObjectType},
    PermissionSetAssignment.PermissionSetId.getDescribe().getReferenceTo());
System.assertEquals(new List<Schema.SObjectType>{PermissionSetGroup.SObjectType},
    PermissionSetAssignment.PermissionSetGroupId.getDescribe().getReferenceTo());
`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.EnsureDeterministicPlatformData(&org)
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
