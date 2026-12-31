package vm

import (
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

const (
	routeUser  = "005000000000071AAA"
	routeOwner = "005000000000072AAA"
	routeGrant = "0PS000000000071AAA"
	routeGroup = "0PG000000000071AAA"
	routeMute  = "0QM000000000071AAA"
	routeRow   = "a0Z000000000071AAA"
)

// grantRoutes lists the questions about a grant with the place that answers
// each. A new route belongs here: it gets the same grants as the others.
var grantRoutes = []struct {
	name string
	// muted names the part of the muting set that has this right.
	muted string
	ask   func(*VM) bool
}{
	{"describe object", "", func(m *VM) bool { return m.currentUserObjectPermission("Secret__c", "isAccessible") }},
	{"object in user mode", "", func(m *VM) bool { return m.currentUserObjectPermissionWithScope("Secret__c", "isAccessible", "") }},
	{"describe field", "field", func(m *VM) bool { return m.currentUserDescribeFieldPermission("Secret__c", "Note__c", "isAccessible") }},
	{"field in user mode", "field", func(m *VM) bool {
		return m.currentUserFieldPermissionWithScope("Secret__c", "Note__c", "isAccessible", "")
	}},
	{"View All Records", "object", func(m *VM) bool { return m.currentUserObjectRecordGrant("Secret__c", "PermissionsViewAllRecords") }},
	{"Modify All Records", "object", func(m *VM) bool { return m.currentUserWritesEveryRecord("Secret__c") }},
	{"UserRecordAccess", "object", func(m *VM) bool {
		return m.userRecordAccessForRecord("Secret__c", m.Org.Objects["Secret__c"].Records[routeRow]).Fields["HasEditAccess"].Boolean
	}},
	{"user permission", "user", func(m *VM) bool { return m.currentUserHasAnyPermission("PermissionsEditTask") }},
	{"custom settings", "user", func(m *VM) bool { return m.viewsAllCustomSettings(m.executionUser, "") }},
	{"checkPermission", "custom", func(m *VM) bool { return m.currentUserHasPermission("Ops") }},
	{"$Permission in a page", "custom", func(m *VM) bool {
		return m.UserHoldsCustomPermission(m.Org.Objects["User"].Records[routeUser], "Ops")
	}},
	{"$Permission in a formula", "custom", func(m *VM) bool {
		value, _, ok := dml.EvaluateRecordFormulaValueInOrgWithOptions("$Permission.Ops", storage.Field{APIName: "F__c", Type: storage.FieldBoolean}, m.Org, storage.ObjectDefinition{}, storage.Record{}, m.formulaEvaluationOptions())
		return ok && value.Boolean
	}},
	{"request object", "", func(m *VM) bool { return routeRequest(m).Object("Secret__c", "isAccessible") }},
	{"request field", "field", func(m *VM) bool { return routeRequest(m).ReadField("Secret__c", "Note__c") }},
	{"request user permission", "user", func(m *VM) bool { return routeRequest(m).UserPermission("EditTask") }},
	{"request read of the record", "object", func(m *VM) bool {
		return routeRequest(m).Visible("Secret__c", m.Org.Objects["Secret__c"].Records[routeRow])
	}},
	{"request write of the record", "object", func(m *VM) bool {
		return routeRequest(m).Writable("Secret__c", m.Org.Objects["Secret__c"].Records[routeRow], "update")
	}},
}

func routeRequest(m *VM) *DataAccess {
	return new(DataAccessIndexes).ForUser(*m.Org, m.Org.Objects["User"].Records[routeUser], "62.0")
}

func grantRoutesMachine(api string) *VM {
	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	now := time.Date(2030, 1, 2, 12, 0, 0, 0, time.UTC)
	org.Now = func() time.Time { return now }
	machine := New(nil)
	put := func(object, id string, fields map[string]storage.Value) {
		state := org.Objects[object]
		if state.Records == nil {
			state.SetRecords(make(map[storage.ID]storage.Record))
		}
		state.PutRecord(storage.ID(id), storage.Record{ID: storage.ID(id), Object: object, Fields: fields})
		org.Objects[object] = state
	}
	yes, text := storage.BooleanValue(true), storage.StringValue
	org.Objects["Secret__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "Secret__c", KeyPrefix: "a0Z", SharingModel: "Private",
		Fields: map[string]storage.Field{"Note__c": {APIName: "Note__c", Type: storage.FieldString}},
	}}
	put("Secret__c", routeRow, map[string]storage.Value{"Note__c": text("x")})
	row := org.Objects["Secret__c"].Records[routeRow]
	row.System.OwnerID, row.System.CreatedByID = routeOwner, routeOwner
	org.Objects["Secret__c"].Records[routeRow] = row
	sets := org.Objects["PermissionSet"]
	sets.Definition.Metadata = map[string]string{storage.ProjectPermissionFiles: "true"}
	org.Objects["PermissionSet"] = sets
	put("Profile", "00e000000000071AAA", map[string]storage.Value{"Name": text("Minimum Access - Salesforce")})
	for _, id := range []string{routeUser, routeOwner} {
		put("User", id, map[string]storage.Value{"ProfileId": storage.IDValue("00e000000000071AAA"), "UserType": text("Standard"), "IsActive": yes})
	}
	put("PermissionSet", routeGrant, map[string]storage.Value{
		"Name": text("Grant"), "PermissionsEditTask": yes, "PermissionsViewAllCustomSettings": yes, "CustomPermissions": storage.ListValue(text("Ops")),
	})
	put("PermissionSetGroup", routeGroup, map[string]storage.Value{"DeveloperName": text("G")})
	put("PermissionSetGroupComponent", "0PC000000000071AAA", map[string]storage.Value{"PermissionSetGroupId": storage.IDValue(routeGroup), "PermissionSetId": storage.IDValue(routeGrant)})
	rights := map[string]storage.Value{"SObjectType": text("Secret__c")}
	for _, field := range []string{"PermissionsRead", "PermissionsCreate", "PermissionsEdit", "PermissionsDelete", "PermissionsViewAllRecords", "PermissionsModifyAllRecords"} {
		rights[field] = yes
	}
	rights["ParentId"] = storage.IDValue(routeGrant)
	put("ObjectPermissions", "110000000000071AAA", rights)
	put("FieldPermissions", "0FP000000000071AAA", map[string]storage.Value{
		"ParentId": storage.IDValue(routeGrant), "SObjectType": text("Secret__c"), "Field": text("Secret__c.Note__c"), "PermissionsRead": yes, "PermissionsEdit": yes,
	})
	machine.SetOrg(&org)
	machine.SetCurrentUser(org.Objects["User"].Records[routeUser])
	machine.fakeNow = now
	machine.currentMethod.APIVersion, machine.currentMethod.SavedAPIVersion = api, api
	return machine
}

func routePut(machine *VM, object, id string, fields map[string]storage.Value) {
	state := machine.Org.Objects[object]
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	state.PutRecord(storage.ID(id), storage.Record{ID: storage.ID(id), Object: object, Fields: fields})
	machine.Org.Objects[object] = state
}

func routeAssign(machine *VM, id, set, group, ends string) {
	fields := map[string]storage.Value{"AssigneeId": storage.IDValue(routeUser)}
	if set != "" {
		fields["PermissionSetId"] = storage.IDValue(storage.ID(set))
	}
	if group != "" {
		fields["PermissionSetGroupId"] = storage.IDValue(storage.ID(group))
	}
	if ends != "" {
		fields["ExpirationDate"] = storage.DateTimeValue(ends)
	}
	routePut(machine, "PermissionSetAssignment", id, fields)
}

// routeMutes makes the group mute one part of what its set gives.
func routeMutes(machine *VM, part string) {
	fields := map[string]storage.Value{}
	switch part {
	case "user":
		fields["PermissionsEditTask"], fields["PermissionsViewAllCustomSettings"] = storage.BooleanValue(true), storage.BooleanValue(true)
	case "custom":
		fields["CustomPermissions"] = storage.ListValue(storage.StringValue("Ops"))
	}
	routePut(machine, "MutingPermissionSet", routeMute, fields)
	routePut(machine, "PermissionSetGroupComponent", "0PC000000000072AAA", map[string]storage.Value{"PermissionSetGroupId": storage.IDValue(routeGroup), "PermissionSetId": storage.IDValue(routeMute)})
	if part == "field" {
		routePut(machine, "FieldPermissions", "0FP000000000072AAA", map[string]storage.Value{
			"ParentId": storage.IDValue(routeMute), "SObjectType": storage.StringValue("Secret__c"), "Field": storage.StringValue("Secret__c.Note__c"),
			"PermissionsRead": storage.BooleanValue(true), "PermissionsEdit": storage.BooleanValue(true),
		})
	}
	if part != "object" {
		return
	}
	routePut(machine, "ObjectPermissions", "110000000000072AAA", map[string]storage.Value{
		"ParentId": storage.IDValue(routeMute), "SObjectType": storage.StringValue("Secret__c"),
		"PermissionsViewAllRecords": storage.BooleanValue(true), "PermissionsModifyAllRecords": storage.BooleanValue(true),
	})
}

// Every route gives the same grants for the same assignment.
//
// NATIVE apextest/testdata/conformance/muted_and_expired_grants/org.tsv istest 50.0, 62.0
// NATIVE apextest/testdata/conformance/muted_and_expired_grants/access-org.tsv rest 50.0, 62.0
func TestEveryRouteCountsTheSameGrants(t *testing.T) {
	const past, future = "2030-01-01T00:00:00Z", "2030-01-04T00:00:00Z"
	const first, second = "0Pa000000000071AAA", "0Pa000000000072AAA"
	type state struct {
		name        string
		assign      func(*VM)
		want, muted bool // muted is the answer for the right that part names.
		part        string
	}
	states := []state{
		{"nothing", func(*VM) {}, false, false, ""},
		{"direct", func(m *VM) { routeAssign(m, first, routeGrant, "", "") }, true, true, ""},
		{"direct, still to end", func(m *VM) { routeAssign(m, first, routeGrant, "", future) }, true, true, ""},
		{"direct, ended", func(m *VM) { routeAssign(m, first, routeGrant, "", past) }, false, false, ""},
		{"group", func(m *VM) { routeAssign(m, first, "", routeGroup, "") }, true, true, ""},
		{"group, ended", func(m *VM) { routeAssign(m, first, "", routeGroup, past) }, false, false, ""},
	}
	for _, part := range []string{"object", "field", "user", "custom"} {
		states = append(states,
			state{"group that mutes", func(m *VM) { routeMutes(m, part); routeAssign(m, first, "", routeGroup, "") }, true, false, part},
			state{"group that mutes, and direct", func(m *VM) {
				routeMutes(m, part)
				routeAssign(m, first, "", routeGroup, "")
				routeAssign(m, second, routeGrant, "", "")
			}, true, true, part},
			state{"group that mutes, and direct ended", func(m *VM) {
				routeMutes(m, part)
				routeAssign(m, first, "", routeGroup, "")
				routeAssign(m, second, routeGrant, "", past)
			}, true, false, part})
	}
	for _, tc := range states {
		t.Run(tc.name+"/"+tc.part, func(t *testing.T) {
			for _, route := range grantRoutes {
				for _, api := range []string{"49.0", "62.0"} {
					machine := grantRoutesMachine(api)
					tc.assign(machine)
					want := tc.want
					if route.muted != "" && route.muted == tc.part {
						want = tc.muted
					}
					if got := route.ask(machine); got != want {
						t.Errorf("%s at %s: %t, want %t", route.name, api, got, want)
					}
				}
			}
		})
	}
}

// The answer is kept, and follows the clock over the end of an assignment.
func TestGrantsFollowTheClockOnEveryRoute(t *testing.T) {
	for _, route := range grantRoutes {
		machine := grantRoutesMachine("62.0")
		routeAssign(machine, "0Pa000000000071AAA", routeGrant, "", "2030-01-04T00:00:00Z")
		for _, step := range []struct {
			day  int
			want bool
		}{{2, true}, {5, false}, {3, true}, {6, false}} {
			machine.fakeNow = time.Date(2030, 1, step.day, 12, 0, 0, 0, time.UTC)
			now := machine.fakeNow
			machine.Org.Now = func() time.Time { return now }
			for range 2 {
				if got := route.ask(machine); got != step.want {
					t.Errorf("%s on day %d: %t, want %t", route.name, step.day, got, step.want)
				}
			}
		}
	}
}

// A right that is taken away by deleting its row and given anew by another row, or the
// other way round: only the row that is there counts.
// NATIVE apextest/testdata/conformance/object_permissions_deleted/org.tsv istest 62.0 67.0
func TestObjectGrantIsReadFromTheRowThatIsThere(t *testing.T) {
	const old, now = "110000000000071AAA", "110000000000070AAA"
	for _, given := range []bool{true, false} {
		for range 20 {
			machine := grantRoutesMachine("62.0")
			routeAssign(machine, "0Pa000000000071AAA", routeGrant, "", "")
			fields := map[string]storage.Value{}
			for name, value := range machine.Org.Objects["ObjectPermissions"].Records[old].Fields {
				fields[name] = value
			}
			fields["PermissionsViewAllRecords"], fields["PermissionsModifyAllRecords"] = storage.BooleanValue(given), storage.BooleanValue(given)
			routePut(machine, "ObjectPermissions", now, fields)
			state := machine.Org.Objects["ObjectPermissions"]
			deleted := state.Records[old].Clone()
			deleted.System.IsDeleted = true
			deleted.Fields["PermissionsViewAllRecords"], deleted.Fields["PermissionsModifyAllRecords"] = storage.BooleanValue(!given), storage.BooleanValue(!given)
			state.PutRecord(old, deleted)
			machine.Org.Objects["ObjectPermissions"] = state
			for _, field := range []string{"PermissionsViewAllRecords", "PermissionsModifyAllRecords"} {
				if got := machine.currentUserObjectRecordGrant("Secret__c", field); got != given {
					t.Fatalf("%s: %t, want %t", field, got, given)
				}
			}
		}
	}
}
