package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestDescribeListsBelongToTheResultOrField(t *testing.T) {
	start := describeRunTemplate(t)
	machine := start()
	for _, tc := range []struct{ field, name, getter string }{
		{"Status__c", "picklistValues", "getPicklistValues"},
		{"Owner__c", "referenceTo", "getReferenceTo"},
		{"", "recordTypeInfos", "getRecordTypeInfos"},
		{"", "childRelationships", "getChildRelationships"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			describe := func(m *VM) Value {
				if tc.field == "" {
					return describeKeptObject(t, m, "Account")
				}
				return describeKeptField(t, m, "Widget__c", tc.field)
			}
			read := func(m *VM, d Value) Value {
				v, err := m.lookupPathFromHop(d, []string{tc.name}, 0)
				if err != nil {
					t.Fatal(err)
				}
				return v
			}
			d := describe(machine)
			one := read(machine, d)
			if len(one.Coll.GetList()) == 0 {
				t.Fatal("empty property")
			}
			getter, _, _, _, err := machine.callPlatformObjectMember(d, tc.getter, nil, &Result{})
			if err != nil || one.Ref != getter.Ref {
				t.Errorf("property and getter disagree: %v", err)
			}
			if _, handled, err := machine.callListValueMember("", one, "clear", nil, &Result{}); err != nil || !handled {
				t.Fatalf("clear: %v", err)
			}
			if len(read(machine, d).Coll.GetList()) != 0 {
				t.Error("same result lost clear")
			}
			next := read(machine, describe(machine))
			if shared := tc.name == "referenceTo"; (next.Ref == one.Ref) != shared || (len(next.Coll.GetList()) == 0) != shared {
				t.Error("wrong list on later describe")
			}
			other := start()
			if len(read(other, describe(other)).Coll.GetList()) == 0 {
				t.Error("clear reached another test")
			}
		})
	}
}

func TestDescribeListOfFieldGrantsAtFirstRead(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			m := keptDescribeMachine(t, false)
			m.currentMethod.APIVersion = api
			profile := stringField(m.testContext.CurrentUser, "ProfileId")
			keptPut(m, "Profile", profile, map[string]storage.Value{"Name": storage.StringValue("Minimum Access - Salesforce")})
			keptPut(m, "ObjectPermissions", "object", map[string]storage.Value{"ParentId": storage.IDValue(storage.ID(profile)), "SObjectType": storage.StringValue("Widget__c"), "PermissionsRead": storage.BooleanValue(true)})
			enter := func() func() {
				restore := m.beginRunAsDescribeFrame()
				m.testContext.RunAsDepth++
				return func() { m.testContext.RunAsDepth--; restore() }
			}
			outer := enter()
			defer outer()
			read := func(field string) bool { return describeKeptField(t, m, "Widget__c", field).Fields["accessible"].Bool }
			if read("Status__c") {
				t.Fatal("field readable before grant")
			}
			inner := enter()
			keptFieldGrant(m, "grant", profile, "Owner__c", true)
			m.expirePermissionDescribes()
			inner()
			if read("Owner__c") != (api == "67.0") {
				t.Error("wrong outer read after grant")
			}
			nested := enter()
			if !read("Owner__c") {
				t.Error("nested block missed grant")
			}
			nested()
			if read("Owner__c") != (api == "67.0") {
				t.Error("wrong read after leaving nested block")
			}
		})
	}
}

// A read needs a list identity, not a copy of every entry.
func TestDescribeListSharesEntriesUntilTheFirstWrite(t *testing.T) {
	m := keptDescribeMachine(t, false)
	first := describeKeptField(t, m, "Widget__c", "Status__c")
	second := describeKeptField(t, m, "Widget__c", "Status__c")
	read := func(d Value) Value {
		l, err := m.lookupPathFromHop(d, []string{"picklistValues"}, 0)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	a, b := read(first), read(second)
	if a.Ref == b.Ref || &a.Coll.GetList()[0] != &b.Coll.GetList()[0] ||
		&a.Coll.GetList()[0] != &first.Fields["picklistValues"].Coll.GetList()[0] {
		t.Fatal("read copied the backing or reused the list identity")
	}
	if _, handled, err := m.callListValueMember("", a, "set", []Value{Int(0), Null}, &Result{}); err != nil || !handled {
		t.Fatalf("set: %v", err)
	}
	if read(first).Coll.GetList()[0].Kind != ValueNull || read(second).Coll.GetList()[0].Kind != ValueObject {
		t.Fatal("write did not detach the first list")
	}
}

// The block owns the snapshot even when a helper reads at another API.
func TestRunAsFieldReadsAcrossVersionsAndProfiles(t *testing.T) {
	for _, api := range []string{"49.0", "50.0", "57.0", "62.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			m := keptDescribeMachine(t, false)
			m.currentMethod.APIVersion = api
			profile := stringField(m.testContext.CurrentUser, "ProfileId")
			keptPut(m, "ObjectPermissions", "object", map[string]storage.Value{"ParentId": storage.IDValue(storage.ID(profile)), "SObjectType": storage.StringValue("Widget__c"), "PermissionsRead": storage.BooleanValue(true)})
			keptFieldGrant(m, "initial", profile, "Status__c", false)
			keptFieldGrant(m, "grant", profile, "Owner__c", false)
			enter := func() func() {
				leave := m.beginRunAsDescribeFrame()
				m.testContext.RunAsDepth++
				return func() { m.testContext.RunAsDepth--; leave() }
			}
			defer enter()()
			read := func(name string) bool { return describeKeptField(t, m, "Widget__c", name).Fields["accessible"].Bool }
			if read("Status__c") {
				t.Fatal("field readable before grant")
			}
			keptFieldGrant(m, "grant", profile, "Owner__c", true)
			m.expirePermissionDescribes()
			m.currentMethod.APIVersion = "61.0"
			live := api == "49.0" || api == "67.0" || api == "68.0"
			if read("Owner__c") != live {
				t.Error("helper saw the wrong outer grant")
			}
			leave := enter()
			if !read("Owner__c") {
				t.Error("nested block missed grant")
			}
			leave()
			if read("Owner__c") != live {
				t.Error("outer grant lost on return")
			}
		})
	}
}
