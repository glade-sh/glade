package vm

import (
	"fmt"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestCustomMetadataDescribeInventoryDoesNotChangeOrdinaryObjects(t *testing.T) {
	org := storage.NewOrgState()
	for _, name := range []string{"Owned__mdt", "Owned__c", "Account"} {
		org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: name, Fields: map[string]storage.Field{
			"Flag_Value__c":      {APIName: "Flag_Value__c", Type: storage.FieldString},
			"isEnabled__c":       {APIName: "isEnabled__c", Type: storage.FieldBoolean},
			"isEnabled_After__c": {APIName: "isEnabled_After__c", Type: storage.FieldDate},
		}}}
	}
	machine := New(nil)
	machine.SetOrg(&org)
	for _, name := range []string{"Owned__mdt", "Owned__c", "Account"} {
		t.Run(name, func(t *testing.T) {
			description := machine.describeSObjectValue(name, org.Objects[name].Definition)
			fields := description.Fields["fields"].Fields["map"]
			keys, _ := machine.sObjectFieldMapCanonicalKeySet(fields)
			if name == "Owned__mdt" {
				expected := map[string]Value{
					"developername": String("Test_Flag"), "flag_value__c": String("Test Value"), "id": Null,
					"isenabled__c": Bool(true), "isenabled_after__c": Null, "label": String("Test Flag"),
					"language": Null, "masterlabel": Null, "namespaceprefix": Null, "qualifiedapiname": Null, "systemmodstamp": Null,
				}
				if len(keys.Coll.GetSet()) != len(expected) {
					t.Fatalf("CMT keys=%v", keys)
				}
				row := Object(name)
				row.Fields["DeveloperName"] = String("Test_Flag")
				row.Fields["Label"] = String("Test Flag")
				row.Fields["Flag_Value__c"] = String("Test Value")
				row.Fields["isEnabled__c"] = Bool(true)
				for _, key := range keys.Coll.GetSet() {
					want, exists := expected[key.Text]
					if !exists {
						t.Fatalf("unexpected CMT field %s", key.Text)
					}
					value, handled, err := machine.callSObjectMember(row, "get", []Value{key})
					if !handled || err != nil || !value.Equal(want) {
						t.Errorf("get(%s)=%v, handled %v, error %v; want %v", key.Text, value, handled, err, want)
					}
				}
				if len(row.Fields) != 4 {
					t.Fatalf("dynamic reads populated record: %v", row.Fields)
				}
			} else {
				for _, field := range []string{"Name", "OwnerId", "CreatedDate", "CreatedById", "LastModifiedDate", "LastModifiedById", "SystemModstamp"} {
					if _, ok := fields.Coll.GetMap()[mapKey(String(field))]; !ok {
						t.Errorf("%s lost %s", name, field)
					}
				}
			}
		})
	}
}

func TestCustomMetadataDescribeFieldInventoryBySourceAPI(t *testing.T) {
	const name = "Setting__mdt"
	org := storage.NewOrgState()
	org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: name,
		Fields: map[string]storage.Field{
			"Enabled__c": {APIName: "Enabled__c", Type: storage.FieldBoolean},
		},
	}}
	machine := New(nil)
	machine.SetOrg(&org)
	// Use one VM so a describe cached by an older class is also tested
	// when a newer class describes the same type.
	for _, tc := range []struct {
		api      string
		hasStamp bool
	}{{"50.0", false}, {"56.0", true}, {"55.0", false}, {"68.0", true}} {
		machine.currentMethod = Method{ClassName: "FieldInventory", APIVersion: tc.api}
		fields := describeShareFieldMapOf(t, machine, name)
		keys, ok := machine.sObjectFieldMapCanonicalKeySet(fields)
		if !ok {
			t.Fatal("expected a describe field map")
		}
		var got []string
		for _, key := range keys.Coll.GetSet() {
			got = append(got, key.Text)
		}
		slices.Sort(got)
		want := []string{"developername", "enabled__c", "id", "label", "language", "masterlabel", "namespaceprefix", "qualifiedapiname"}
		if tc.hasStamp {
			want = append(want, "systemmodstamp")
		}
		if !slices.Equal(got, want) {
			t.Errorf("API %s field inventory = %v, want %v", tc.api, got, want)
		}
	}
}

func TestCustomMetadataDescribeSystemModstampLookupBySourceAPI(t *testing.T) {
	org := storage.NewOrgState()
	org.Objects["Setting__mdt"] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "Setting__mdt",
		Fields:  map[string]storage.Field{"Enabled__c": {APIName: "Enabled__c", Type: storage.FieldBoolean}},
	}}
	machine := New(nil)
	machine.SetOrg(&org)
	for _, tc := range []struct {
		api, className string
		hasStamp       bool
	}{{"55.0", "InventoryBefore56", false}, {"56.0", "InventoryAt56", true}} {
		t.Run(tc.api, func(t *testing.T) {
			const fieldMapType = "Map<String,Schema.SObjectField>"
			producer, err := CompileAnonymousWithOptions(`return Setting__mdt.SObjectType.fields.getMap();`, CompileOptions{APIVersion: tc.api})
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterClass(Class{Name: tc.className, APIVersion: tc.api, Methods: map[string]Method{
				"fields": {Name: tc.className + ".fields", ClassName: tc.className, APIVersion: tc.api, IsStatic: true, ReturnType: fieldMapType, Program: producer},
			}}); err != nil {
				t.Fatal(err)
			}
			// Read the same field map from both sides of the source API boundary.
			for _, callerAPI := range []string{"55.0", "56.0"} {
				t.Run("caller"+callerAPI, func(t *testing.T) {
					source := fmt.Sprintf(`
Map<String,Schema.SObjectField> fields = %s.fields();
System.assertEquals(%t, fields.containsKey('SystemModstamp'), 'containsKey');
System.assertEquals(%t, fields.get('SystemModstamp') != null, 'get');
`, tc.className, tc.hasStamp, tc.hasStamp)
					program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: callerAPI})
					if err != nil {
						t.Fatal(err)
					}
					if _, err := machine.Execute(program); err != nil {
						t.Fatal(err)
					}
				})
			}
		})
	}
}

func TestCustomMetadataTokenDescribePreservesConfiguredStamp(t *testing.T) {
	const name = "Setting__mdt"
	const label = "Configured Stamp"
	org := storage.NewOrgState()
	org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: name,
		Fields: map[string]storage.Field{
			"SystemModstamp": {APIName: "SystemModstamp", Label: label, Type: storage.FieldDateTime},
		},
	}}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod = Method{ClassName: "StampProducer", APIVersion: "56.0"}
	fields := describeShareFieldMapOf(t, machine, name)
	token := fields.Coll.GetMap()[mapKey(String("SystemModstamp"))]

	machine.currentMethod = Method{ClassName: "StampConsumer", APIVersion: "55.0"}
	option := Value{Kind: ValueObject, Type: "Schema.FieldDescribeOptions", Text: "DEFAULT"}
	for _, args := range [][]Value{nil, {option}} {
		desc, _, _, _, err := machine.callSObjectFieldDescribe(token, args, &Result{}, false)
		if err != nil || desc.Fields["label"].Text != label {
			t.Errorf("configured SystemModstamp.getDescribe(%v): label %q, error %v", args, desc.Fields["label"].Text, err)
		}
	}
}
