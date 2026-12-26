package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// keptDescribeMachine runs a test as a user of one profile, in an org whose rows
// count their writes, as the org of a test run does.
func keptDescribeMachine(t *testing.T, namespaced bool) *VM {
	t.Helper()
	machine := describeShareUnprimedFor(namespaced)
	if err := machine.RegisterClass(Class{Name: "Asker"}); err != nil {
		t.Fatal(err)
	}
	machine.FreezeClassLookup()
	for _, object := range append(append([]string{}, permissionSourceObjects[:]...), "User", "Profile", "Organization", "FieldPermissions", "ObjectPermissions") {
		state := machine.Org.Objects[object]
		rows := state.Records
		state.Records = nil
		state.SetRecords(map[storage.ID]storage.Record{})
		for id, row := range rows {
			state.PutRecord(id, row)
		}
		if state.Definition.APIName == "" {
			state.Definition.APIName = object
		}
		machine.Org.Objects[object] = state
	}
	for _, profile := range []string{"1", "2"} {
		keptPut(machine, "Profile", "00e00000000000"+profile+"AAA", map[string]storage.Value{"Name": storage.StringValue("Custom " + profile)})
	}
	machine.testContext.CurrentUser = keptDescribeUser(keptUser, "1")
	machine.currentClass = "Asker"
	machine.currentMethod = Method{Name: "Asker.run", ClassName: "Asker", APIVersion: "67.0"}
	machine.typeContextNow = nil
	return machine
}

func keptDescribeUser(id, profile string) Value {
	user := Object("User")
	user.Fields["Id"] = String(id)
	user.Fields["ProfileId"] = String("00e00000000000" + profile + "AAA")
	return user
}

func keptFieldGrant(machine *VM, id, parent, field string, read bool) {
	keptPut(machine, "FieldPermissions", id, map[string]storage.Value{
		"ParentId": storage.IDValue(storage.ID(parent)), "SObjectType": storage.StringValue("Widget__c"),
		"Field": storage.StringValue("Widget__c." + field), "PermissionsRead": storage.BooleanValue(read), "PermissionsEdit": storage.BooleanValue(read),
	})
}

func describeKeptField(t *testing.T, machine *VM, object, field string) Value {
	t.Helper()
	describe, _, _, _, err := machine.callSObjectFieldDescribe(machine.sObjectFieldToken(object, field), nil, &Result{}, false)
	if err != nil {
		t.Fatal(err)
	}
	return describe
}

func describeKeptObject(t *testing.T, machine *VM, object string) Value {
	t.Helper()
	describe, _, _, _, err := machine.callSObjectTypeDescribe(sObjectTypeToken(object), nil, &Result{}, false)
	if err != nil {
		t.Fatal(err)
	}
	return describe
}

func keptDescribeCount(machine *VM) int {
	total := 0
	if machine.keptDescribes != nil {
		for _, answers := range machine.keptDescribes.frames {
			total += len(answers.fields) + len(answers.objects)
		}
	}
	return total
}

func TestDescribeOfTheSameFieldIsFoundOnce(t *testing.T) {
	machine := keptDescribeMachine(t, false)
	defer SetKeptDescribeVerification(false)()
	defer storage.SetRecordsTokenVerification(false)()
	defer withoutPermissionSourceChecks()()
	field, object := machine.sObjectFieldToken("Widget__c", "Status__c"), sObjectTypeToken("Widget__c")
	result := &Result{}
	fieldAllocations := testing.AllocsPerRun(50, func() {
		if _, _, _, _, err := machine.callSObjectFieldDescribe(field, nil, result, false); err != nil {
			t.Fatal(err)
		}
	})
	objectAllocations := testing.AllocsPerRun(50, func() {
		if _, _, _, _, err := machine.callSObjectTypeDescribe(object, nil, result, true); err != nil {
			t.Fatal(err)
		}
	})
	t.Logf("allocations: field %.0f, object %.0f", fieldAllocations, objectAllocations)
	if fieldAllocations != 0 || objectAllocations != 0 {
		t.Fatalf("a describe that was found before allocates %.0f and %.0f times", fieldAllocations, objectAllocations)
	}
}

func TestDescribesOfOneFieldAreSeparateObjects(t *testing.T) {
	machine := keptDescribeMachine(t, false)
	first := describeKeptField(t, machine, "Widget__c", "Status__c")
	second := describeKeptField(t, machine, "Widget__c", "Status__c")
	if first.Ref == second.Ref || first.Ref == 0 {
		t.Fatalf("two describes share the identity %d", first.Ref)
	}
	for _, name := range []string{"getPicklistValues", "getReferenceTo", "getControllerValues"} {
		one, _, _, _, err := machine.callPlatformObjectMember(first, name, nil, &Result{})
		if err != nil {
			t.Fatal(err)
		}
		other, _, _, _, _ := machine.callPlatformObjectMember(second, name, nil, &Result{})
		if one.Ref == other.Ref {
			t.Fatalf("%s returned one collection twice", name)
		}
	}
	list, _, _, _, _ := machine.callPlatformObjectMember(first, "getPicklistValues", nil, &Result{})
	if _, handled, err := machine.callListValueMember("", list, "set", []Value{Int(0), Null}, &Result{}); err != nil || !handled {
		t.Fatalf("set: %v", err)
	}
	again, _, _, _, _ := machine.callPlatformObjectMember(first, "getPicklistValues", nil, &Result{})
	other, _, _, _, _ := machine.callPlatformObjectMember(second, "getPicklistValues", nil, &Result{})
	if again.Coll.GetList()[0].Kind != ValueNull || other.Coll.GetList()[0].Fields["value"].Text != "Open" {
		t.Fatal("a picklist write must stay with the first describe")
	}
	// Code that sets a field of the object takes its own copy.
	machine.setGraphFieldValue(&first, "label", String("changed"))
	if got := describeKeptField(t, machine, "Widget__c", "Status__c").Fields["label"].Text; got != "Status" || second.Fields["label"].Text != "Status" {
		t.Fatalf("a write to one describe reached another: %q", got)
	}
}

// Each step changes one thing that decides a describe. Every describe is asked
// for twice; the second answer is a kept one, and the package tests also find it
// the long way.
func TestKeptDescribesFollowWhatDecidesThem(t *testing.T) {
	machine := keptDescribeMachine(t, false)
	ask := func(step, label string, read, objectRead bool) {
		t.Helper()
		for round := range 2 {
			field := describeKeptField(t, machine, "Widget__c", "Status__c")
			if field.Fields["label"].Text != label || field.Fields["accessible"].Bool != read {
				t.Fatalf("%s, round %d: label %q accessible %v, want %q %v", step, round, field.Fields["label"].Text, field.Fields["accessible"].Bool, label, read)
			}
			object := describeKeptObject(t, machine, "Widget__c")
			if object.Fields["accessible"].Bool != objectRead {
				t.Fatalf("%s, round %d: object accessible %v, want %v", step, round, object.Fields["accessible"].Bool, objectRead)
			}
		}
		if keptDescribeCount(machine) == 0 {
			t.Fatalf("%s: nothing is kept", step)
		}
	}
	const set = "0PS000000000001AAA"
	keptPut(machine, "PermissionSet", set, nil)
	keptPut(machine, "ObjectPermissions", "110000000000001AAA", map[string]storage.Value{
		"ParentId": storage.IDValue(set), "SObjectType": storage.StringValue("Widget__c"), "PermissionsRead": storage.BooleanValue(true),
	})
	keptPut(machine, "ObjectPermissions", "110000000000002AAA", map[string]storage.Value{
		"ParentId": storage.IDValue("00e000000000001AAA"), "SObjectType": storage.StringValue("Widget__c"), "PermissionsRead": storage.BooleanValue(false),
	})
	keptFieldGrant(machine, "01k000000000001AAA", "00e000000000001AAA", "Status__c", false)
	ask("a profile without the grant", "Status", false, false)

	keptFieldGrant(machine, "01k000000000002AAA", set, "Status__c", true)
	keptPut(machine, "PermissionSetAssignment", "0Pa000000000001AAA", keptAssignment(keptUser, set, ""))
	ask("a permission set assigned to the user", "Status", true, true)

	state := machine.Org.Objects["PermissionSetAssignment"]
	state.DeleteRecord("0Pa000000000001AAA")
	machine.Org.Objects["PermissionSetAssignment"] = state
	ask("the assignment deleted", "Status", false, false)

	machine.testContext.CurrentUser.Fields["ProfileId"] = String("00e000000000002AAA")
	ask("another profile", "Status", true, true)

	machine.testContext.CurrentUser.Fields["ProfileId"] = String("00e000000000001AAA")
	ask("the first profile", "Status", false, false)

	machine.testContext.CurrentUser = keptDescribeUser(keptOther, "2")
	ask("another user", "Status", true, true)
	machine.testContext.CurrentUser = keptDescribeUser(keptUser, "1")
	ask("the first user", "Status", false, false)

	definition, ok := storage.EnsureMutableObjectDefinition(machine.Org, "Widget__c")
	if !ok {
		t.Fatal("no definition")
	}
	field := definition.Fields["Status__c"]
	field.Label = "Deployed"
	definition.Fields["Status__c"] = field
	definition.Fields["Late__c"] = storage.Field{APIName: "Late__c", Label: "Late", Type: storage.FieldString}
	ask("a deployed field", "Deployed", false, false)
	if got := describeKeptField(t, machine, "Widget__c", "Late__c").Fields["label"].Text; got != "Late" {
		t.Fatalf("the new field has the label %q", got)
	}
}

// A describe in a runAs block belongs to that block: a grant a block makes shows
// after the block (runas_describe_frames).
func TestKeptDescribesBelongToTheRunAsBlock(t *testing.T) {
	machine := keptDescribeMachine(t, false)
	accessible := func() bool {
		t.Helper()
		first := describeKeptObject(t, machine, "Widget__c").Fields["accessible"].Bool
		if again := describeKeptObject(t, machine, "Widget__c").Fields["accessible"].Bool; again != first {
			t.Fatal("two describes differ")
		}
		return first
	}
	runAs := func(run func()) {
		leave := machine.beginRunAsDescribeFrame()
		leaveSets := machine.beginRunAsPermissionFrame(keptUser)
		machine.testContext.RunAsDepth++
		run()
		machine.testContext.RunAsDepth--
		leaveSets()
		leave()
	}
	row := func(read bool) {
		keptPut(machine, "ObjectPermissions", "110000000000001AAA", map[string]storage.Value{
			"ParentId": storage.IDValue("00e000000000001AAA"), "SObjectType": storage.StringValue("Widget__c"), "PermissionsRead": storage.BooleanValue(read),
		})
		machine.expirePermissionDescribes()
	}
	row(false)
	if accessible() {
		t.Fatal("accessible without a grant")
	}
	runAs(func() {
		if accessible() {
			t.Fatal("accessible in the block without a grant")
		}
		row(true)
		if accessible() {
			t.Fatal("a block sees the grant it made after its first describe")
		}
		runAs(func() {
			if !accessible() {
				t.Fatal("a later block does not see the grant")
			}
		})
	})
	if !accessible() {
		t.Fatal("the grant does not show after the block")
	}
}

// A request can hold its user to the grants of the profile (restricted_user_routes).
// One VM runs such a request and work without that rule.
func TestKeptDescribesFollowTheAccessOfTheRequest(t *testing.T) {
	machine := keptDescribeMachine(t, false)
	keptPut(machine, "UserLicense", "100000000000001AAA", map[string]storage.Value{"Name": storage.StringValue("Salesforce")})
	keptPut(machine, "Profile", "00e000000000001AAA", map[string]storage.Value{
		"Name": storage.StringValue("Custom 1"), "UserLicenseId": storage.IDValue("100000000000001AAA"),
	})
	machine.executionUser, machine.testContext = machine.testContext.CurrentUser, nil
	for round := range 2 {
		for _, restricted := range []bool{false, true} {
			machine.SetRequestAccess(restricted)
			if machine.restrictedRequestUser() != restricted {
				t.Fatalf("the request is not held to its grants: %v", restricted)
			}
			for range 2 {
				object, field := describeKeptObject(t, machine, "Widget__c"), describeKeptField(t, machine, "Widget__c", "Status__c")
				if object.Fields["accessible"].Bool == restricted || field.Fields["accessible"].Bool == restricted {
					t.Fatalf("round %d, restricted %v: object accessible %v, field %v", round, restricted, object.Fields["accessible"].Bool, field.Fields["accessible"].Bool)
				}
			}
		}
	}
	if len(machine.keptDescribes.frames) != 2 {
		t.Fatalf("%d frames, want one for each kind of request", len(machine.keptDescribes.frames))
	}
}

func TestKeptDescribesFollowTheCaller(t *testing.T) {
	machine := keptDescribeMachine(t, true)
	names := map[string]bool{}
	for range 2 {
		for _, api := range []string{"50.0", "67.0"} {
			machine.currentMethod = Method{Name: "Asker.run", ClassName: "Asker", APIVersion: api}
			machine.typeContextNow = nil
			describe := describeKeptField(t, machine, "Account", "Name")
			names[api+describe.Fields["name"].Text] = true
			key := machine.fieldDescribeCacheKey("Account", "Name")
			if got := machine.fieldDescribeCache[key]; heapMapAddr(got.Fields) != heapMapAddr(describe.Fields) {
				t.Fatalf("API %s: the kept describe is not the one of its key", api)
			}
		}
	}
	if len(names) != 2 {
		t.Fatalf("names %v", names)
	}
}

// Fields whose key asks for more than the frame are found the long way.
func TestSomeDescribesAreNotKept(t *testing.T) {
	for _, field := range []string{"User.LocaleSidKey", "Task.WhatId", "AccountShare.RowCause", "Network.Name", "Promotion.Name", "FinanceTransaction.LegalEntityId", "Name.Type"} {
		object, name, _ := strings.Cut(field, ".")
		if keepsFieldDescribe("", object, name) || keepsFieldDescribe("ns", strings.ToUpper(object), object+".ns__"+name) {
			t.Errorf("%s is kept", field)
		}
	}
	if !keepsFieldDescribe("", "Account", "Name") || !keepsFieldDescribe("", "Widget__c", "Status__c") {
		t.Error("an ordinary field is not kept")
	}
	if keepsObjectDescribe("Rule__mdt", storage.ObjectDefinition{APIName: "Rule__mdt"}) || !keepsObjectDescribe("Widget__c", storage.ObjectDefinition{APIName: "Widget__c"}) {
		t.Error("a metadata type is kept or a custom object is not")
	}
}

// A user object that spells a field in another way is read the long way.
func TestKeptDescribesNeedAPlainUser(t *testing.T) {
	machine := keptDescribeMachine(t, false)
	if machine.describeAnswersNow() == nil {
		t.Fatal("a plain user is refused")
	}
	machine.testContext.CurrentUser.Fields["localesidkey"] = String("de_DE")
	if machine.describeAnswersNow() != nil {
		t.Fatal("a locale in another spelling is not seen")
	}
	machine.testContext.CurrentUser = keptDescribeUser(keptUser, "1")
	before := machine.describeAnswersNow()
	machine.testContext.CurrentUser.Fields["LocaleSidKey"] = Null
	if machine.describeAnswersNow() != before {
		t.Fatal("a null counts as a locale")
	}
	machine.testContext.CurrentUser.Fields["LocaleSidKey"] = String("de_DE")
	if after := machine.describeAnswersNow(); after == nil || after == before {
		t.Fatal("a new locale keeps the frame")
	}
}

// A project can declare fields of User, and its tests write users. Of all their
// rows only that of the user counts, and of that row the locale and language.
func TestKeptDescribesReadTheStoredUser(t *testing.T) {
	machine := keptDescribeMachine(t, false)
	put := func(id, name, locale string) {
		keptPut(machine, "User", id, map[string]storage.Value{"Username": storage.StringValue(name), "LocaleSidKey": storage.StringValue(locale)})
	}
	machine.Org.Objects["User"] = storage.ProjectObjectState(machine.Org.Objects["User"].Definition)
	put(keptUser, "one", "en_US")
	first := machine.describeAnswersNow()
	if first == nil {
		t.Fatal("no describe is kept")
	}
	put(keptOther, "two", "fr_FR")
	put(keptOther, "two", "it_IT")
	if machine.describeAnswersNow() != first {
		t.Fatal("the row of another user changes the frame")
	}
	put(keptUser, "renamed", "en_US")
	if machine.describeAnswersNow() != first {
		t.Fatal("a new name in the stored row changes the frame")
	}
	put(keptUser, "renamed", "de_DE")
	second := machine.describeAnswersNow()
	if second == nil || second == first {
		t.Fatal("a new locale in the stored row keeps the frame")
	}
	put(keptUser, "renamed", "en_US")
	if machine.describeAnswersNow() == second {
		t.Fatal("the old locale in the stored row keeps the frame of the new one")
	}
}
