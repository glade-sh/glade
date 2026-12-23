package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func grantOrg(t *testing.T) (*storage.OrgState, map[string]storage.ID) {
	t.Helper()
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	profiles := map[string]storage.ID{}
	for id, record := range org.Objects["Profile"].Records {
		profiles[record.Fields["Name"].String] = id
	}
	return &org, profiles
}

func grantUser(machine *VM, profile storage.ID, runAs bool) {
	machine.SetCurrentUser(storage.Record{ID: "005000000000Z01", Object: "User", Fields: map[string]storage.Value{"ProfileId": storage.IDValue(profile)}})
	if runAs {
		machine.testContext = &TestContext{RunAsDepth: 1, CurrentUser: machine.executionUser}
	}
}

// An answer follows every write to the rows it came from, and clones share the
// index of the rows they have not written.
func TestGrantIndexesFollowWrites(t *testing.T) {
	org, profiles := grantOrg(t)
	org.RuntimeSchemaStamp = "grant-index"
	base := New(nil)
	base.PrimeMetadataSchema(org)
	clone := func() *VM {
		machine, own := base.CloneRuntime(nil), org.CloneRuntimeForApexTest()
		machine.SetRuntimeTemplateOrg(&own)
		return machine
	}
	first, second := clone(), clone()
	set := first.profileOwnedPermissionSetID(string(profiles["Marketing User"]))
	if set == "" || set != second.profileOwnedPermissionSetID(string(profiles["Marketing User"])) {
		t.Fatalf("owned set %q", set)
	}
	ask := func(machine *VM, object string) string {
		allowed, listed := machine.explicitObjectPermission(set, object, "isUpdateable")
		switch {
		case !listed:
			return "none"
		case allowed:
			return "yes"
		}
		return "no"
	}
	if got := ask(first, "Contact") + ask(second, "contact") + ask(first, "Contract"); got != "yesyesnone" {
		t.Fatalf("stock rows: %s", got)
	}
	if first.grants.objects != second.grants.objects || first.grants.owned != second.grants.owned {
		t.Error("two clones without a write built an index each")
	}
	put := func(machine *VM, object string, record storage.Record) {
		record.Object = object
		state, _ := storage.EnsureMutableObjectRecords(machine.Org, object)
		state.PutRecord(record.ID, record)
		machine.Org.Objects[object] = *state
	}
	put(first, "ObjectPermissions", storage.Record{ID: "110000000000Z01", Fields: map[string]storage.Value{
		"ParentId": storage.IDValue(storage.ID(set)), "SobjectType": storage.StringValue("Contract"), "PermissionsEdit": storage.BooleanValue(true)}})
	if got := ask(first, "Contract") + ask(second, "Contract"); got != "yesnone" {
		t.Errorf("after the insert: %s", got)
	}
	state, _ := storage.EnsureMutableObjectRecords(first.Org, "ObjectPermissions")
	state.DeleteRecord("110000000000Z01")
	first.Org.Objects["ObjectPermissions"] = *state
	if got := ask(first, "Contract"); got != "none" {
		t.Errorf("after the delete: %s", got)
	}
	if first.customEntityParents("Conf__c") != nil {
		t.Error("a setting without a grant has one")
	}
	put(first, "SetupEntityAccess", storage.Record{ID: "0J0000000000Z01", Fields: map[string]storage.Value{
		"ParentId": storage.IDValue(storage.ID(set)), "SetupEntityType": storage.StringValue("CustomEntityDefinition"), "SetupEntityId": storage.StringValue("Conf__c")}})
	if len(first.customEntityParents("conf__c")) != 1 || len(second.customEntityParents("Conf__c")) != 0 {
		t.Error("the grant of the setting is not the written one")
	}
	put(first, "PermissionSet", storage.Record{ID: "0PS000000000Z01", Fields: map[string]storage.Value{
		"IsOwnedByProfile": storage.BooleanValue(true), "ProfileId": storage.IDValue("00e000000000Z01")}})
	if got := first.profileOwnedPermissionSetID("00e000000000Z01"); got != "0PS000000000Z01" {
		t.Errorf("owned set after the insert: %q", got)
	}
}

// The stock rows whose effect only istest rows show change nothing for the
// callers those rows do not cover (NATIVE PfObj shipped_profile_access/org.tsv
// istest 50.0-68.0 and GpnPfObj, GpnPfSelf namespaced_profile_access/org.tsv
// istest 50.0, 62.0, 67.0, 68.0; the other answers are those of Glade 0.4.3).
func TestStockProfileRowsCountForCapturedCallers(t *testing.T) {
	for _, tc := range []struct {
		name, namespace, profile, object, method string
		runAs, want                              bool
	}{
		{"captured", "", "Marketing User", "Product2", "isUpdateable", true, false},
		{"namespaced", "myns", "Marketing User", "Product2", "isUpdateable", true, false},
		{"outside a test", "", "Marketing User", "Product2", "isUpdateable", false, true},
		{"captured flag", "", "System Administrator", "Campaign", "isUpdateable", true, false},
		{"namespaced flag", "myns", "System Administrator", "Campaign", "isUpdateable", true, false},
		{"namespaced create flag", "myns", "System Administrator", "Campaign", "isCreateable", true, false},
		{"stored only", "", "Partner Community User", "Product2", "isUpdateable", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org, profiles := grantOrg(t)
			org.Namespace = tc.namespace
			machine := New(nil)
			machine.SetOrg(org)
			grantUser(machine, profiles[tc.profile], tc.runAs)
			machine.currentMethod.APIVersion = "63.0"
			if got := machine.currentUserObjectPermission(tc.object, tc.method); got != tc.want {
				t.Errorf("%s %s %s = %t", tc.profile, tc.object, tc.method, got)
			}
		})
	}
}
