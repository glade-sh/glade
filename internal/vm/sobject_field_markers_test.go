package vm

import (
	"slices"
	"testing"
)

func TestSObjectFieldMarkerRoundTrip(t *testing.T) {
	program, err := CompileAnonymous(`
Account row = new Account(Name = 'Original');
System.assertEquals(false, row.isSet('Phone'));
System.assertEquals(false, row.isSet(Account.Description));
System.assertEquals(null, row.put('Phone', null));
System.assertEquals(true, row.isSet(Account.Phone));
System.assertEquals(null, row.Phone);
System.assertEquals(true, row.getPopulatedFieldsAsMap().containsKey('Phone'));
System.assertEquals(false, row.getPopulatedFieldsAsMap().containsKey('Description'));

Account shallow = row.clone(false, false, false, false);
Account deep = row.clone(false, true, false, false);
System.assertEquals(true, shallow.isSet('Phone'));
System.assertEquals(true, deep.isSet(Account.Phone));
System.assertEquals(null, shallow.Phone);
System.assertEquals(null, deep.Phone);
System.assertEquals(false, shallow.isSet('Description'));
System.assertEquals(false, deep.isSet('Description'));
shallow.put('Phone', '555-0100');
deep.put(Account.Description, null);
System.assertEquals(null, row.Phone);
System.assertEquals(false, row.isSet('Description'));
System.assertEquals(false, shallow.isSet(Account.Description));

Account decoded = (Account)JSON.deserialize(JSON.serialize(row), Account.class);
System.assertEquals(true, decoded.isSet('Phone'));
System.assertEquals(null, decoded.Phone);
Account sparse = (Account)JSON.deserialize('{"Name":"Decoded","Phone":null}', Account.class);
System.assertEquals(true, sparse.isSet(Account.Phone));
System.assertEquals(null, sparse.Phone);
System.assertEquals(true, sparse.isSet('Description'));
System.assertEquals(null, sparse.Description);
System.assertEquals(false, sparse.getPopulatedFieldsAsMap().containsKey('Description'));

row.clear();
System.assertEquals(false, row.isSet('Phone'));
System.assertEquals(false, row.getPopulatedFieldsAsMap().containsKey('Phone'));
System.assertEquals(true, deep.isSet(Account.Phone));
System.assertEquals(null, deep.Phone);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"shallow", "deep", "decoded", "sparse"} {
		assertCompactPhoneFieldMarkers(t, name, result.Vars[name])
	}
}

func TestSObjectFieldMarkersInTriggerMaps(t *testing.T) {
	before, err := CompileAnonymous(`
Account oldRow = Trigger.oldMap.get(Trigger.new[0].Id);
Account newRow = Trigger.newMap.get(oldRow.Id);
System.assertEquals('555-0100', oldRow.Phone);
System.assertEquals(true, oldRow.isSet(Account.Phone));
newRow.put('Phone', null);
System.assertEquals(true, newRow.isSet('Phone'));
System.assertEquals(null, newRow.Phone);
System.assertEquals(true, Trigger.new[0].isSet(Account.Phone));
System.assertEquals('555-0100', Trigger.old[0].Phone);
FieldMarkerCapture.updated = newRow;
`)
	if err != nil {
		t.Fatal(err)
	}
	after, err := CompileAnonymous(`
Account oldRow = Trigger.oldMap.get(Trigger.new[0].Id);
Account newRow = Trigger.newMap.get(oldRow.Id);
System.assertEquals('555-0100', oldRow.Phone);
System.assertEquals(true, oldRow.isSet('Phone'));
System.assertEquals(null, newRow.Phone);
System.assertEquals(true, newRow.isSet(Account.Phone));
System.assertEquals(false, newRow.isSet('Website'));
System.assertEquals(true, newRow.getPopulatedFieldsAsMap().containsKey('Phone'));
System.assertEquals(false, newRow.getPopulatedFieldsAsMap().containsKey('Website'));
`)
	if err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymous(`
Account row = new Account(Name = 'Before', Phone = '555-0100');
insert row;
update new Account(Id = row.Id, Name = 'After');
System.assertEquals(2, Limits.getDMLStatements());
System.assertEquals(2, Limits.getDMLRows());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if err := machine.RegisterClass(Class{
		Name: "FieldMarkerCapture",
		StaticFields: map[string]Field{
			"updated": {Name: "updated", Type: "Account", Static: true, Access: "public"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	for _, trigger := range []Trigger{
		{Name: "FieldMarkersBeforeUpdate", Object: "Account", Timing: triggerTimingBefore, Operation: "update", Program: before},
		{Name: "FieldMarkersAfterUpdate", Object: "Account", Timing: triggerTimingAfter, Operation: "update", Program: after},
	} {
		if err := machine.RegisterTrigger(trigger); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	captured, _, ok := machine.lookupStaticField("FieldMarkerCapture", "updated")
	if !ok {
		t.Fatal("missing trigger capture field")
	}
	assertCompactPhoneFieldMarkers(t, "before-update Trigger.newMap row", captured.Value)
}

func assertCompactPhoneFieldMarkers(t *testing.T, route string, record Value) {
	t.Helper()
	for _, name := range []string{sobjectExplicitFieldsField, sobjectSetFieldsField} {
		marker := record.Fields[name]
		if marker.Kind != ValueMap || marker.Coll.GetMap()[mapKey(String("phone"))].Kind != ValueBool {
			t.Errorf("%s: missing Phone in marker %s", route, name)
		}
		if marker.Coll.GetMapKeys() != nil {
			t.Errorf("%s: marker %s allocated duplicate MapKeys (%d entries)", route, name, len(marker.Coll.GetMapKeys()))
		}
	}
}

func TestSObjectFieldMarkerLegacyLayout(t *testing.T) {
	current := Object("Account")
	legacy := Object("Account")
	markers := []struct {
		name string
		keys []string
	}{
		{sobjectExplicitFieldsField, []string{"website", "phone"}},
		{sobjectSetFieldsField, []string{"phone"}},
		{sobjectDefaultedFieldsField, []string{"copyfromprimaryaffiliationbilling__c"}},
	}
	for _, marker := range markers {
		value := Map()
		value.Type = "Map<String,Boolean>"
		legacy.Fields[marker.name] = value
	}
	for _, record := range []*Value{&current, &legacy} {
		markDefaultedSObjectField(record, "CopyFromPrimaryAffiliationBilling__c")
		setExplicitSObjectField(record, "Website", String("example.test"))
		setExplicitSObjectField(record, "Phone", Null)
		setExplicitSObjectField(record, "Website", Null)
		markSetSObjectField(record, "pHoNe")
	}
	for _, marker := range markers {
		fresh := current.Fields[marker.name]
		if fresh.Kind != ValueMap || fresh.Coll.GetMapKeys() != nil {
			t.Errorf("fresh %s: want a map marker with nil MapKeys, got kind %v and %d keys", marker.name, fresh.Kind, len(fresh.Coll.GetMapKeys()))
		}
		keys := legacy.Fields[marker.name].Coll.GetMapKeys()
		if len(keys) != len(marker.keys) {
			t.Errorf("legacy %s: got %d MapKeys, want %d", marker.name, len(keys), len(marker.keys))
		}
		for _, name := range marker.keys {
			key := keys[mapKey(String(name))]
			if key.Kind != ValueString || key.Text != name {
				t.Errorf("legacy %s: missing string key %q in MapKeys", marker.name, name)
			}
		}
	}
	for _, record := range []Value{current, legacy} {
		clone := cloneSObjectValue(record, false)
		unmarkExplicitSObjectField(&clone, "Website")
		if names := explicitSObjectFieldNamesInInsertionOrder(record); !slices.Equal(names, []string{"website", "phone"}) {
			t.Fatalf("source explicit order = %v", names)
		}
		if names := explicitSObjectFieldNamesInInsertionOrder(clone); !slices.Equal(names, []string{"phone"}) {
			t.Fatalf("clone explicit order = %v", names)
		}
		if !isSetSObjectField(clone, "PHONE") || !isDefaultedSObjectField(clone, "copyfromprimaryaffiliationbilling__c") {
			t.Fatal("clone lost set or defaulted field state")
		}
	}
	if got, want := approxValueSize(current), approxValueSize(legacy); got != want {
		t.Fatalf("heap size = %d, legacy heap size = %d", got, want)
	}
}

func BenchmarkSObjectFieldMarkers(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		record := Object("Account")
		markDefaultedSObjectField(&record, "CopyFromPrimaryAffiliationBilling__c")
		for _, field := range [...]string{"Name", "Phone", "Website", "Description"} {
			markExplicitSObjectField(&record, field)
			markSetSObjectField(&record, field)
			markUserSetSObjectField(&record, field)
		}
		cloned := cloneSObjectValue(record, false)
		if !isSetSObjectField(cloned, "PHONE") || !isExplicitSObjectField(cloned, "Website") {
			b.Fatal("clone lost field markers")
		}
	}
}
