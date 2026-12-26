package vm

import (
	"runtime"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// describeRunTemplate is an org as a test run freezes it: grants for one profile
// and a stored running user. Each call of the result starts another test.
func describeRunTemplate(t *testing.T) func() *VM {
	t.Helper()
	org := describeShareOrg()
	put := func(object, id string, fields map[string]storage.Value) {
		state := org.Objects[object]
		if state.Definition.APIName == "" {
			state.Definition.APIName = object
		}
		state.PutRecord(storage.ID(id), storage.Record{ID: storage.ID(id), Object: object, Fields: fields})
		org.Objects[object] = state
	}
	put("User", keptUser, map[string]storage.Value{"Username": storage.StringValue("one"), "ProfileId": storage.IDValue("00e000000000001AAA"), "LocaleSidKey": storage.StringValue("en_US")})
	put("Profile", "00e000000000001AAA", map[string]storage.Value{"Name": storage.StringValue("Custom 1")})
	put("PermissionSet", "0PS000000000001AAA", map[string]storage.Value{"Name": storage.StringValue("Set")})
	put("FieldPermissions", "01k000000000001AAA", map[string]storage.Value{
		"ParentId": storage.IDValue("00e000000000001AAA"), "SObjectType": storage.StringValue("Widget__c"),
		"Field": storage.StringValue("Widget__c.Status__c"), "PermissionsRead": storage.BooleanValue(true), "PermissionsEdit": storage.BooleanValue(false),
	})
	put("ObjectPermissions", "110000000000009AAA", map[string]storage.Value{
		"ParentId": storage.IDValue("00e000000000009AAA"), "SObjectType": storage.StringValue("Widget__c"), "PermissionsRead": storage.BooleanValue(true)})
	put("PermissionSetAssignment", "0Pa000000000009AAA", keptAssignment("005000000000009AAA", "0PS000000000001AAA", ""))
	// A test that writes the first row of a table does not bring a new object,
	// which would end the sharing whatever the row says.
	for _, object := range []string{"ObjectPermissions", "SetupEntityAccess", "UserLicense", "PermissionSetAssignment", "PermissionSetGroup", "PermissionSetGroupComponent", "MutingPermissionSet"} {
		if state := org.Objects[object]; state.Definition.APIName == "" {
			state.Definition.APIName = object
			org.Objects[object] = state
		}
	}
	base, template := describeSharePrimedBaseWithOrg(t, org)
	if err := base.RegisterClass(Class{Name: "Asker"}); err != nil {
		t.Fatal(err)
	}
	base.FreezeClassLookup()
	return func() *VM {
		machine := base.CloneRuntimeFrozenShared(nil)
		own := template.Org.CloneRuntimeForApexTest()
		own.RuntimeSchemaStamp = template.RuntimeSchemaStamp
		machine.SetRuntimeTemplateOrg(&own)
		machine.EnableTestContext()
		user := Object("User")
		user.Fields["Id"], user.Fields["ProfileId"] = String(keptUser), String("00e000000000001AAA")
		machine.testContext.CurrentUser = user
		machine.currentClass = "Asker"
		machine.currentMethod = Method{Name: "Asker.run", ClassName: "Asker", APIVersion: "67.0"}
		machine.typeContextNow = nil
		return machine
	}
}

// describeTestPut writes a row as a test does: a table the clones share is copied
// first.
func describeTestPut(machine *VM, object, id string, fields map[string]storage.Value) {
	storage.EnsureMutableObjectRecords(machine.Org, object)
	keptPut(machine, object, id, fields)
}

// builtFieldDescribes counts the field describes run builds.
func builtFieldDescribes(run func()) uint64 {
	before := fieldDescribeBuilds.Load()
	run()
	return fieldDescribeBuilds.Load() - before
}

// sameSharedDescribe reports that two describes come from one build. Each test
// has fields and collections of its own.
func sameSharedDescribe(a, b Value) bool {
	return heapMapAddr(a.Fields["sObjectField"].Fields) == heapMapAddr(b.Fields["sObjectField"].Fields)
}

func TestTestsOfOneRunShareFieldDescribes(t *testing.T) {
	defer SetKeptDescribeVerification(false)()
	start := describeRunTemplate(t)
	first, second := start(), start()
	var one, other Value
	if built := builtFieldDescribes(func() { one = describeKeptField(t, first, "Widget__c", "Status__c") }); built != 1 {
		t.Fatalf("the first test built %d describes", built)
	}
	if built := builtFieldDescribes(func() { other = describeKeptField(t, second, "Widget__c", "Status__c") }); built != 0 {
		t.Fatalf("the second test built %d describes", built)
	}
	if !sameSharedDescribe(one, other) || one.Ref == other.Ref {
		t.Fatal("the two describes are not two views of one result")
	}
	if one.Fields["label"].Text != "Status" || !one.Fields["accessible"].Bool || one.Fields["updateable"].Bool {
		t.Fatalf("label %q accessible %v updateable %v", one.Fields["label"].Text, one.Fields["accessible"].Bool, one.Fields["updateable"].Bool)
	}
	runtime.KeepAlive(first)
}

// A test that saves a grant loses its describes. The next describe of a field is
// a new one, whose picklist entries are not the ones from before, also where the
// rights to the field stay the same. The other tests keep the shared result.
func TestADescribeAfterASavedGrantHasEntriesOfItsOwn(t *testing.T) {
	defer SetKeptDescribeVerification(false)()
	start := describeRunTemplate(t)
	entry := func(describe Value) Value { return describe.Fields["picklistValues"].Coll.GetList()[0] }
	built, took := start(), start()
	shared := describeKeptField(t, built, "Widget__c", "Status__c")
	for name, machine := range map[string]*VM{"the test that built it": built, "a test that took it": took} {
		before := describeKeptField(t, machine, "Widget__c", "Status__c")
		if !sameSharedDescribe(before, shared) || !valueIdentityEqual(entry(before), entry(describeKeptField(t, machine, "Widget__c", "Status__c"))) {
			t.Fatalf("%s: two describes without a change hold different entries", name)
		}
		for grant := range 2 {
			machine.expirePermissionDescribes()
			after := describeKeptField(t, machine, "Widget__c", "Status__c")
			if describeRights(after) != describeRights(before) || !sameDescribeValue(after, before) {
				t.Fatalf("%s, grant %d: another describe", name, grant+1)
			}
			if valueIdentityEqual(entry(before), entry(after)) {
				t.Errorf("%s, grant %d: the describe holds the entries from before", name, grant+1)
			}
			before = after
		}
	}
	var next Value
	if count := builtFieldDescribes(func() { next = describeKeptField(t, start(), "Widget__c", "Status__c") }); count != 0 || !sameSharedDescribe(next, shared) {
		t.Errorf("the next test built %d describes", count)
	}
	runtime.KeepAlive(built)
}

func describeRights(describe Value) [3]bool {
	return [3]bool{describe.Fields["accessible"].Bool, describe.Fields["createable"].Bool, describe.Fields["updateable"].Bool}
}

// withoutShare makes a test build every describe itself.
func withoutShare(machine *VM) *VM {
	machine.ensureMetadataCacheGeneration()
	machine.describeShare = nil
	return machine
}

// A test that changes something gets what it would build itself, whether it had
// described another field before the change or not. It shares a result only in the
// same context and with the same rights, and no test gets another one's rights.
func TestATestThatChangesAnAnswerBuildsItsOwn(t *testing.T) {
	defer SetKeptDescribeVerification(false)()
	start := describeRunTemplate(t)
	holder := start()
	want := map[string]Value{}
	for _, name := range []string{"Status__c", "Name", "Id"} {
		want[name] = describeKeptField(t, holder, "Widget__c", name)
	}
	grant := func(read bool) map[string]storage.Value {
		return map[string]storage.Value{
			"ParentId": storage.IDValue("00e000000000001AAA"), "SObjectType": storage.StringValue("Widget__c"),
			"Field": storage.StringValue("Widget__c.Status__c"), "PermissionsRead": storage.BooleanValue(read), "PermissionsEdit": storage.BooleanValue(false),
		}
	}
	changedRights := 0
	for _, change := range []struct {
		name  string
		apply func(*VM)
		own   bool // another context, so nothing is shared
	}{
		{"nothing", func(*VM) {}, false},
		{"another user is inserted", func(machine *VM) {
			describeTestPut(machine, "User", keptOther, map[string]storage.Value{"Username": storage.StringValue("two")})
		}, false},
		{"an account is inserted", func(machine *VM) {
			describeTestPut(machine, "Account", "001000000000001AAA", map[string]storage.Value{"Name": storage.StringValue("one")})
		}, false},
		{"the row of the user changes", func(machine *VM) {
			describeTestPut(machine, "User", keptUser, map[string]storage.Value{"Username": storage.StringValue("one"), "ProfileId": storage.IDValue("00e000000000001AAA"), "LocaleSidKey": storage.StringValue("de_DE")})
		}, true},
		{"a field grant changes", func(machine *VM) { describeTestPut(machine, "FieldPermissions", "01k000000000001AAA", grant(false)) }, false},
		{"an object grant is added with all rights", func(machine *VM) {
			describeTestPut(machine, "ObjectPermissions", "110000000000001AAA", map[string]storage.Value{
				"ParentId": storage.IDValue("00e000000000001AAA"), "SObjectType": storage.StringValue("Widget__c"), "PermissionsRead": storage.BooleanValue(true), "PermissionsCreate": storage.BooleanValue(true), "PermissionsEdit": storage.BooleanValue(true)})
		}, false},
		{"an object grant is added", func(machine *VM) {
			describeTestPut(machine, "ObjectPermissions", "110000000000001AAA", map[string]storage.Value{
				"ParentId": storage.IDValue("00e000000000001AAA"), "SObjectType": storage.StringValue("Widget__c"), "PermissionsRead": storage.BooleanValue(false)})
		}, false},
		{"a permission set is assigned", func(machine *VM) {
			describeTestPut(machine, "PermissionSetAssignment", "0Pa000000000001AAA", keptAssignment(keptUser, "0PS000000000001AAA", ""))
		}, true},
		{"the profile gets another name", func(machine *VM) {
			describeTestPut(machine, "Profile", "00e000000000001AAA", map[string]storage.Value{"Name": storage.StringValue("Standard User")})
		}, false},
		{"another field of the row of the user changes", func(machine *VM) {
			describeTestPut(machine, "User", keptUser, map[string]storage.Value{"Username": storage.StringValue("one"), "ProfileId": storage.IDValue("00e000000000001AAA"), "LocaleSidKey": storage.StringValue("en_US"), "UserPermissionsMarketingUser": storage.BooleanValue(true)})
		}, false},
		{"another field of the user object changes", func(machine *VM) {
			machine.testContext.CurrentUser.Fields["UserPermissionsMarketingUser"] = Bool(true)
		}, false},
		{"access to an entity is granted", func(machine *VM) {
			describeTestPut(machine, "SetupEntityAccess", "0J0000000000001AAA", map[string]storage.Value{"ParentId": storage.IDValue("00e000000000001AAA")})
		}, false},
		{"a license is added", func(machine *VM) {
			describeTestPut(machine, "UserLicense", "100000000000001AAA", map[string]storage.Value{"Name": storage.StringValue("Salesforce")})
		}, false},
		{"another user runs", func(machine *VM) { machine.testContext.CurrentUser = keptDescribeUser(keptOther, "1") }, true},
		{"a runAs block", func(machine *VM) { machine.testContext.RunAsDepth++ }, true},
		{"a job", func(machine *VM) { machine.currentAsyncKind = "Queueable" }, true},
		{"another API version", func(machine *VM) { machine.currentMethod.APIVersion, machine.typeContextNow = "50.0", nil }, true},
		{"the test sees all data", func(machine *VM) { machine.testContext.SeeAllData = true }, true},
		{"the schema changes", func(machine *VM) {
			definition, _ := storage.EnsureMutableObjectDefinition(machine.Org, "Widget__c")
			field := definition.Fields["Status__c"]
			field.Label = "Deployed"
			definition.Fields["Status__c"] = field
		}, true},
	} {
		for _, looked := range []bool{false, true} {
			name, machine, alone := change.name, start(), withoutShare(start())
			if looked {
				name += " after a describe"
				describeKeptField(t, machine, "Widget__c", "Name")
				describeKeptField(t, alone, "Widget__c", "Name")
			}
			change.apply(machine)
			change.apply(alone)
			for _, field := range []string{"Status__c", "Id"} {
				var got Value
				built := builtFieldDescribes(func() { got = describeKeptField(t, machine, "Widget__c", field) })
				if expected := describeKeptField(t, alone, "Widget__c", field); !sameDescribeValue(got, expected) {
					t.Errorf("%s: %s has the rights %v and the label %q, alone %v and %q", name, field, describeRights(got), got.Fields["label"].Text, describeRights(expected), expected.Fields["label"].Text)
				}
				same := describeRights(got) == describeRights(want[field])
				if !same {
					changedRights++
				}
				// Without the result of the others it can still use one that a test
				// with the same change has built.
				if shares := !change.own && same; shares != sameSharedDescribe(got, want[field]) || shares && built != 0 {
					t.Errorf("%s: %s built %d describes, expected the result of the others %v", name, field, built, shares)
				}
				if again := describeKeptField(t, start(), "Widget__c", field); !sameSharedDescribe(again, want[field]) {
					t.Errorf("%s: the other tests lost the result of %s", name, field)
				}
			}
		}
	}
	if changedRights == 0 {
		t.Error("no change changed a right")
	}
	runtime.KeepAlive(holder)
}

// A write to a token or an entry of a shared describe stays in its test.
func TestWritesToASharedDescribeStayInTheTest(t *testing.T) {
	start := describeRunTemplate(t)
	first, second := start(), start()
	describe := describeKeptField(t, first, "Widget__c", "Status__c")
	token := describe.Fields["sObjectField"]
	entry := describe.Fields["picklistValues"].Coll.GetList()[0]
	first.setGraphFieldValue(&token, "label", String("changed"))
	first.setGraphFieldValue(&entry, "label", String("changed"))
	first.setGraphFieldValue(&describe, "label", String("changed"))
	// Apex can name a collection of the result and change it in place.
	changed := describeKeptField(t, first, "Widget__c", "Status__c")
	list, err := first.lookupPathFromHop(changed, []string{"picklistValues"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, handled, err := first.callListValueMember("", list, "set", []Value{Int(0), Null}, &Result{}); err != nil || !handled {
		t.Fatalf("set: %v", err)
	}
	changed.Fields["controllerValues"].Coll.GetMap()["x"] = Int(1)
	same, _, _, _, err := first.callPlatformObjectMember(changed, "getPicklistValues", nil, nil)
	if err != nil || same.Coll.GetList()[0].Kind != ValueNull {
		t.Fatal("the result lost its own change")
	}
	if again := describeKeptField(t, first, "Widget__c", "Status__c"); len(again.Fields["controllerValues"].Coll.GetMap()) != 1 || again.Fields["picklistValues"].Coll.GetList()[0].Kind != ValueObject {
		t.Fatal("a later describe should keep only the controller change")
	}
	describeKeptField(t, first, "Widget__c", "Owner__c").Fields["referenceTo"].Coll.GetList()[0] = Null
	if target := describeKeptField(t, second, "Widget__c", "Owner__c").Fields["referenceTo"].Coll.GetList()[0]; target.Kind != ValueObject {
		t.Fatalf("a changed list reached another test: %v", target)
	}
	other := describeKeptField(t, second, "Widget__c", "Status__c")
	if other.Fields["picklistValues"].Coll.GetList()[0].Kind != ValueObject || len(other.Fields["controllerValues"].Coll.GetMap()) != 0 {
		t.Fatalf("a changed collection reached another test: %v", other)
	}
	if other.Fields["label"].Text != "Status" || other.Fields["sObjectField"].Fields["label"].Text != "Status" || other.Fields["picklistValues"].Coll.GetList()[0].Fields["label"].Text != "Open" {
		t.Fatalf("a write reached another test: %v", other)
	}
}

// Tests that run at the same time ask for the same fields. The race detector
// runs over this one.
func TestTestsAtTheSameTimeShareFieldDescribes(t *testing.T) {
	start := describeRunTemplate(t)
	machines := make([]*VM, 8)
	for i := range machines {
		machines[i] = start()
	}
	var group sync.WaitGroup
	labels := make([]string, len(machines))
	for i, machine := range machines {
		group.Add(1)
		go func() {
			defer group.Done()
			for range 20 {
				for _, field := range []string{"Status__c", "Owner__c", "Id", "CreatedById", "Name"} {
					describe, _, _, _, err := machine.callSObjectFieldDescribe(machine.sObjectFieldToken("Widget__c", field), nil, &Result{}, false)
					if err != nil {
						labels[i] = err.Error()
						return
					}
					list, _, _, _, _ := machine.callPlatformObjectMember(describe, "getReferenceTo", nil, nil)
					for j := range list.Coll.GetList() {
						machine.setGraphFieldValue(&list.Coll.GetList()[j], "label", String("mine"))
					}
					labels[i] = describe.Fields["name"].Text
				}
				machine.dropKeptDescribes()
				machine.fieldDescribeCache = make(map[describeCacheKey]Value)
			}
		}()
	}
	group.Wait()
	for i, label := range labels {
		if label != "Name" {
			t.Fatalf("test %d ended with %q", i, label)
		}
	}
}
