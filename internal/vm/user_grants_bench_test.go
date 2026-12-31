package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// BenchmarkGrantQuestions asks what a query, a save and a describe ask, in an
// org with many users and rights.
func BenchmarkGrantQuestions(b *testing.B) {
	defer func(sources, activation bool) { verifyPermissionSources, verifyActivationAbsent = sources, activation }(verifyPermissionSources, verifyActivationAbsent)
	verifyPermissionSources, verifyActivationAbsent = false, false
	const user, set = "005000000000071AAA", "0PS000000000071AAA"
	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	put := func(object, id string, fields map[string]storage.Value) {
		state := org.Objects[object]
		if state.Records == nil {
			state.SetRecords(make(map[storage.ID]storage.Record))
		}
		state.PutRecord(storage.ID(id), storage.Record{ID: storage.ID(id), Object: object, Fields: fields})
		org.Objects[object] = state
	}
	yes := storage.BooleanValue(true)
	org.Objects["Secret__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Secret__c", KeyPrefix: "a0Z", SharingModel: "Private", Fields: map[string]storage.Field{"Note__c": {APIName: "Note__c", Type: storage.FieldString}}}}
	put("Profile", "00e000000000071AAA", map[string]storage.Value{"Name": storage.StringValue("Minimum Access - Salesforce")})
	put("User", user, map[string]storage.Value{"ProfileId": storage.IDValue("00e000000000071AAA"), "UserType": storage.StringValue("Standard")})
	put("PermissionSet", set, map[string]storage.Value{"Name": storage.StringValue("Grant")})
	put("PermissionSetAssignment", "0Pa000000000071AAA", map[string]storage.Value{"AssigneeId": storage.IDValue(user), "PermissionSetId": storage.IDValue(set)})
	for i := range 300 {
		put("PermissionSetAssignment", fmt.Sprintf("0Pa000000001%03dAAA", i), map[string]storage.Value{"AssigneeId": storage.IDValue(storage.ID(fmt.Sprintf("005000000001%03dAAA", i))), "PermissionSetId": storage.IDValue(set)})
	}
	for i := range 1000 {
		put("ObjectPermissions", fmt.Sprintf("11000000000%04dAAA", i), map[string]storage.Value{"ParentId": storage.IDValue(storage.ID(fmt.Sprintf("0PS00000000%04dAAA", i))), "SObjectType": storage.StringValue(fmt.Sprintf("Other%d__c", i)), "PermissionsRead": yes})
	}
	put("ObjectPermissions", "110000000009999AAA", map[string]storage.Value{"ParentId": storage.IDValue(set), "SObjectType": storage.StringValue("Secret__c"), "PermissionsRead": yes, "PermissionsEdit": yes})
	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetCurrentUser(org.Objects["User"].Records[user])
	for _, question := range []struct {
		name string
		ask  func()
	}{
		{"object", func() { machine.currentUserObjectPermission("Secret__c", "isAccessible") }},
		{"field", func() { machine.currentUserFieldPermission("Secret__c", "Note__c", "isAccessible") }},
		{"viewAll", func() { machine.currentUserObjectRecordGrant("Secret__c", "PermissionsViewAllRecords") }},
		{"viewAllData", func() { machine.currentUserBypassesRecordSharing() }},
		{"checkPermission", func() { machine.currentUserHasPermission("Ops") }},
		{"describeKey", func() { machine.describeSObjectCacheKey("Secret__c") }},
	} {
		b.Run(question.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				question.ask()
			}
		})
	}
}
