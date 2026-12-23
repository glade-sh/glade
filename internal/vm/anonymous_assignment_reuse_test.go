package vm

import (
	"errors"
	"os"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const revocationTestPermissionID = "0PS000000000701"

func TestAnonymousRecreatedRevocationAfterLocalHelper(t *testing.T) {
	body, err := os.ReadFile("../apextest/testdata/conformance/g2p_assignment_update/recreatedRevoke.apex")
	if err != nil {
		t.Fatal(err)
	}
	options := CompileOptions{APIVersion: "67.0"}
	first, err := CompileAnonymousWithOptions("void unrelated() {} unrelated();", options)
	if err != nil {
		t.Fatal(err)
	}
	second, err := CompileAnonymousWithOptions(string(body), options)
	if err != nil {
		t.Fatal(err)
	}

	machine := anonymousRevocationVM()
	if _, err := machine.Execute(first); err != nil {
		t.Fatal(err)
	}
	if _, found := machine.lookupClassRaw("anon"); found {
		t.Fatal("anonymous helper owner still registered after Execute")
	}
	// g2p_assignment_update/org.tsv, recreatedRevoke at API 67.0.
	_, err = machine.Execute(second)
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type != "System.AssertException" || runtimeErr.Message != "Assertion Failed: OBS|ok" {
		t.Fatalf("recreated revocation = %v, want assertion observation OBS|ok", err)
	}
}

func TestAnonymousRecreatedRevocationIgnoresTransientOwner(t *testing.T) {
	body, err := os.ReadFile("../apextest/testdata/conformance/g2p_assignment_update/recreatedRevoke.apex")
	if err != nil {
		t.Fatal(err)
	}
	// The undelete refusal is NATIVE permission_set_assignment_duplicate/org.tsv
	// psa2_anon undelete, anonymous 50.0, 62.0, 67.0, 68.0.
	visibility, err := CompileAnonymousWithOptions(`
        System.assertEquals(0, [SELECT COUNT() FROM PermissionSetAssignment WHERE Id=:a.Id]);
        System.assertEquals(1, [SELECT COUNT() FROM PermissionSetAssignment WHERE Id=:a.Id ALL ROWS]);
        Database.EmptyRecycleBinResult purge = Database.emptyRecycleBin(a, false);
        System.assertEquals('ENTITY_IS_NOT_IN_RECYCLE_BIN', String.valueOf(purge.getErrors()[0].getStatusCode()));
        Database.UndeleteResult restore = Database.undelete(a, false);
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', String.valueOf(restore.getErrors()[0].getStatusCode()));
        System.assertEquals('Entity type is not undeletable', restore.getErrors()[0].getMessage());
        System.assertEquals(1, [SELECT COUNT() FROM PermissionSetAssignment WHERE Id=:a.Id ALL ROWS]);
    `, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	for _, owner := range []Class{
		{Name: "Anon", EnumValues: []string{"One"}, Modifiers: []string{AnonymousClassModifier}},
		{Name: "anon", EnumValues: []string{"One"}, Modifiers: []string{AnonymousClassModifier}},
		{Name: "Anon", Namespace: "pkg", Dependency: true},
		{Name: "anon", Namespace: "pkg", Dependency: true},
	} {
		helper := "void unrelated() {}\n"
		if owner.Namespace == "" {
			helper += "unrelated();\n"
		}
		for _, block := range []struct{ name, prefix string }{
			{"plain", ""},
			{"helper", helper},
		} {
			t.Run(runtimeClassName(owner)+"/"+block.name, func(t *testing.T) {
				machine := anonymousRevocationVM()
				if err := machine.RegisterClass(owner); err != nil {
					t.Fatal(err)
				}
				program, err := CompileAnonymousWithOptions(block.prefix+string(body), CompileOptions{APIVersion: "67.0"})
				if err != nil {
					t.Fatal(err)
				}
				_, err = machine.Execute(program)
				var runtimeErr *RuntimeError
				if !errors.As(err, &runtimeErr) || runtimeErr.Type != "System.AssertException" || runtimeErr.Message != "Assertion Failed: OBS|ok" {
					t.Fatalf("recreated revocation = %v, want assertion observation OBS|ok", err)
				}
				if _, err := machine.Execute(visibility); err != nil {
					t.Fatalf("visibility of revoked assignment: %v", err)
				}
			})
		}
	}
}

func anonymousRevocationVM() *VM {
	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	org.Objects["PermissionSet"].Records[revocationTestPermissionID] = storage.Record{
		ID: revocationTestPermissionID, Object: "PermissionSet",
		Fields: map[string]storage.Value{"Name": storage.StringValue("ProbeA"), "Label": storage.StringValue("Probe A")},
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetToolingExecuteAnonymous(true)
	return machine
}

func TestAnonymousAssignmentByIDWithSparseSchema(t *testing.T) {
	t.Log("NATIVE revocationAllRows internal/apextest/testdata/conformance/g2p_assignment_update/org.tsv:188 anonymous 62.0")
	t.Log("NATIVE revocationRows internal/apextest/testdata/conformance/g2p_assignment_update/org.tsv:189 anonymous 62.0")
	const activeID = "0Pa000000000001"
	const revokedID = "0Pa000000000002"
	org := testDataOrg()
	org.Objects["PermissionSetAssignment"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "PermissionSetAssignment",
			Fields:  map[string]storage.Field{"Id": {APIName: "Id", Type: storage.FieldID}},
		},
		Records: map[storage.ID]storage.Record{
			activeID:  {ID: activeID, Object: "PermissionSetAssignment"},
			revokedID: {ID: revokedID, Object: "PermissionSetAssignment", Fields: map[string]storage.Value{"IsRevoked": storage.BooleanValue(true)}},
		},
	}
	program, err := CompileAnonymousWithOptions(`
		Id active = '`+activeID+`';
		Id revoked = '`+revokedID+`';
		System.assertEquals(active, [SELECT Id FROM PermissionSetAssignment WHERE Id=:active].Id);
		System.assertEquals(0, [SELECT COUNT() FROM PermissionSetAssignment WHERE Id=:revoked]);
		System.assertEquals(1, [SELECT COUNT() FROM PermissionSetAssignment WHERE Id=:revoked ALL ROWS]);
		System.assertEquals(0, [SELECT COUNT() FROM PermissionSetAssignment WHERE Id='0pa000000000002']);
		System.assertEquals(1, [SELECT COUNT() FROM PermissionSetAssignment WHERE Id='0pa000000000002' ALL ROWS]);
	`, CompileOptions{APIVersion: "62.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetToolingExecuteAnonymous(true)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
