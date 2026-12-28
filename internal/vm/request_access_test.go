package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The captured refusals reach the Apex of a request and the jobs it queues, not
// the administrator or a caller without rows (restricted_user_routes).
func TestRequestAccessFollowsCapturedRules(t *testing.T) {
	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	profiles := map[string]string{}
	for id, row := range org.Objects["Profile"].Records {
		profiles[row.Fields["Name"].String] = string(id)
	}
	for _, row := range []struct {
		name, profile, api, async, namespace string
		request, want                        bool
	}{
		{"request", "Marketing User", "62.0", "", "", true, true},
		{"platform license", "Standard Platform User", "62.0", "", "", true, true},
		{"administrator", "System Administrator", "62.0", "", "", true, false},
		{"other license", "Chatter Free User", "62.0", "", "", true, false},
		{"future", "Marketing User", "62.0", "Future", "", true, true},
		{"queueable", "Marketing User", "62.0", "Queueable", "", true, true},
		{"batch", "Marketing User", "62.0", "BatchApex", "", true, true},
		{"scheduled job", "Marketing User", "62.0", "ScheduledApex", "", true, true},
		{"flow path", "Marketing User", "62.0", "FlowAsyncPath", "", true, false},
		{"namespace", "Marketing User", "62.0", "", "rtns", true, false},
		{"before the captures", "Marketing User", "49.0", "", "", true, false},
		{"other caller", "Marketing User", "62.0", "", "", false, false},
	} {
		machine := New(nil)
		org.Namespace = row.namespace
		machine.SetOrg(&org)
		machine.SetRequestAccess(row.request)
		actor := Object("User")
		actor.Fields["Id"] = String("005000000000091")
		actor.Fields["ProfileId"] = String(profiles[row.profile])
		machine.executionUser = actor
		machine.currentMethod.APIVersion = row.api
		machine.currentAsyncKind = row.async
		if got := machine.grantRuleCaptured("Account"); got != row.want {
			t.Errorf("%s: captured = %v, want %v", row.name, got, row.want)
		}
	}
}

// One VM runs a request and the jobs it queues. A describe of one must not answer
// the other when only one of them has rows, in either order.
func TestDescribeCacheKeepsRequestAndJobApart(t *testing.T) {
	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	profile := ""
	for id, row := range org.Objects["Profile"].Records {
		if row.Fields["Name"].String == "Contract Manager" {
			profile = string(id)
		}
	}
	describe := func(machine *VM) string {
		flags := ""
		for _, object := range []string{"Campaign", "Opportunity", "Contract", "Lead", "Case"} {
			name, definition, ok := machine.describeObjectDefinition(object)
			if !ok {
				t.Fatalf("no object %s", object)
			}
			flags += fmt.Sprint(machine.describeSObjectValue(name, definition).Fields["createable"].Bool, " ")
		}
		return flags
	}
	fresh := func() *VM {
		machine := New(nil)
		machine.SetOrg(&org)
		machine.SetRequestAccess(true)
		actor := Object("User")
		actor.Fields["Id"] = String("005000000000091")
		actor.Fields["ProfileId"] = String(profile)
		machine.executionUser = actor
		machine.currentMethod.APIVersion = "62.0"
		return machine
	}
	kinds := []string{"", "FlowAsyncPath"}
	want := map[string]string{}
	for _, kind := range kinds {
		machine := fresh()
		machine.currentAsyncKind = kind
		want[kind] = describe(machine)
	}
	if want[""] == want["FlowAsyncPath"] {
		t.Fatalf("the request and the flow path describe the same: %s", want[""])
	}
	for _, order := range [][]string{{"", "FlowAsyncPath"}, {"FlowAsyncPath", ""}} {
		machine := fresh()
		for _, kind := range order {
			machine.currentAsyncKind = kind
			if got := describe(machine); got != want[kind] {
				t.Errorf("%q after %q describes %s, want %s", kind, order[0], got, want[kind])
			}
		}
	}
}

// A request keeps the assigned sets between the flags of a describe: an
// assignment, an activation and their removal still count at once, and a job
// has no session for an activation.
func TestRequestPermissionSourcesFollowWrites(t *testing.T) {
	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	const user = "005000000000091"
	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetRequestAccess(true)
	put := func(object, id string, fields map[string]storage.Value) {
		t.Helper()
		state := org.Objects[object]
		if fields == nil {
			state.DeleteRecord(storage.ID(id))
		} else {
			state.PutRecord(storage.ID(id), storage.Record{ID: storage.ID(id), Object: object, Fields: fields})
		}
		org.Objects[object] = state
	}
	check := func(step, kind string, want int) {
		t.Helper()
		machine.currentAsyncKind = kind
		if got := machine.assignedPermissionSetIDs(user); len(got) != want {
			t.Errorf("%s: %d assigned sets, want %d", step, len(got), want)
		}
	}
	set := map[string]storage.Value{"Name": storage.StringValue("Plain"), "HasActivationRequired": storage.BooleanValue(false)}
	needs := map[string]storage.Value{"Name": storage.StringValue("Session"), "HasActivationRequired": storage.BooleanValue(true)}
	put("PermissionSet", "0PS000000000091", set)
	put("PermissionSet", "0PS000000000092", needs)
	assign := func(id string) map[string]storage.Value {
		return map[string]storage.Value{"AssigneeId": storage.IDValue(user), "PermissionSetId": storage.IDValue(storage.ID(id))}
	}
	check("nothing assigned", "", 0)
	put("PermissionSetAssignment", "0Pa000000000091", assign("0PS000000000091"))
	check("assigned", "", 1)
	put("PermissionSetAssignment", "0Pa000000000092", assign("0PS000000000092"))
	check("not activated", "", 1)
	put("SessionPermSetActivation", "5Pa000000000091", map[string]storage.Value{"UserId": storage.IDValue(user), "PermissionSetId": storage.IDValue("0PS000000000092")})
	check("activated", "", 2)
	check("activated, in a job", "Queueable", 1)
	check("activated, after the job", "", 2)
	put("SessionPermSetActivation", "5Pa000000000091", nil)
	check("deactivated", "", 1)
	put("PermissionSetAssignment", "0Pa000000000091", nil)
	check("removed", "", 0)
}

// A job keeps whether rows cover the code that queued it: a flow path and an
// event subscriber have none, and neither has what their jobs queue.
func TestJobKeepsRequestAccessOfItsSubmitter(t *testing.T) {
	org := testDataOrg()
	machine := New(nil)
	machine.SetOrg(&org)
	for _, row := range []struct {
		name, kind       string
		request, trigger bool
		want             bool
	}{
		{"request", "", true, false, true},
		{"queueable", "Queueable", true, false, true},
		{"scheduled job", "ScheduledApex", true, false, true},
		{"flow path", "FlowAsyncPath", true, false, false},
		{"event subscriber", "", true, true, false},
		{"job of a flow path", "Queueable", false, false, false},
	} {
		machine.SetRequestAccess(row.request)
		machine.currentAsyncKind, machine.eventSubscriberTriggerDepth = row.kind, 0
		if row.trigger {
			machine.eventSubscriberTriggerDepth = 1
		}
		job := AsyncJob{Kind: "Queueable"}
		machine.setEventSubscriberJobContext(&job)
		if job.requestAccess != row.want {
			t.Errorf("%s: covered = %v, want %v", row.name, job.requestAccess, row.want)
		}
	}
}

// NATIVE restricted_user_routes/more.tsv:2-4,25-27,48-50,71-73.
// A legacy describe does not grant the request permission to read a setting.
func TestRequestSettingDescribe(t *testing.T) {
	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	sets := org.Objects["PermissionSet"]
	sets.Definition.Metadata = map[string]string{storage.ProjectPermissionFiles: "true"}
	org.Objects["PermissionSet"] = sets
	for _, kind := range []string{"Hierarchy", "List"} {
		name := kind + "Flags__c"
		org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{
			APIName: name, Metadata: map[string]string{"customSettingsType": kind},
		}}
	}
	profiles := map[string]string{}
	for id, row := range org.Objects["Profile"].Records {
		profiles[row.Fields["Name"].String] = string(id)
	}
	for _, profile := range []string{"Marketing User", "Standard User", "Minimum Access - Salesforce", "Standard Platform User"} {
		t.Run(profile, func(t *testing.T) {
			machine := New(nil)
			machine.SetOrg(&org)
			machine.SetRequestAccess(true)
			machine.executionUser = Object("User")
			machine.executionUser.Fields["ProfileId"] = String(profiles[profile])
			if !machine.restrictedRequestUser() {
				t.Fatal("missing restricted principal")
			}
			for _, name := range []string{"HierarchyFlags__c", "ListFlags__c"} {
				for _, api := range []string{"50.0", "53.0", "54.0", "62.0", "67.0", "68.0"} {
					machine.currentMethod.APIVersion = api
					t.Run(name+"/"+api+"/describe", func(t *testing.T) {
						for _, kind := range []string{"", "Queueable"} {
							machine.currentAsyncKind = kind
							desc := machine.describeSObjectValue(name, org.Objects[name].Definition)
							got, ok, err := machine.callDescribeMember(desc, "isAccessible", nil, &Result{})
							want := api == "50.0" || api == "53.0"
							if err != nil || !ok || got.Kind != ValueBool || got.Bool != want {
								t.Errorf("%q accessible = %v, want %v (%v)", kind, got, want, err)
							}
						}
					})
					t.Run(name+"/"+api+"/read", func(t *testing.T) {
						for _, kind := range []string{"", "Queueable"} {
							machine.currentAsyncKind = kind
							if machine.currentUserObjectPermission(name, "isAccessible") {
								t.Errorf("%q setting read granted", kind)
							}
						}
					})
				}
			}
		})
	}
}
