package vm

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

// Native field token outcomes: ../sema/testdata/schema_shorthand/org.tsv:2-5,11-14.
func TestSObjectTypeFieldShorthandNative(t *testing.T) {
	fixture := filepath.Join("..", "sema", "testdata", "schema_shorthand")
	inventory, err := os.ReadFile(filepath.Join(fixture, "inventory.apex"))
	if err != nil {
		t.Fatal(err)
	}
	rows := testutil.ReadCaptureTSV(t, filepath.Join(fixture, "org.tsv"))
	wantInventory := make(map[[2]string]string)
	for _, row := range rows[1:] {
		if row[1] == "custom_object_inventory" || row[1] == "probe_fieldset_inventory" {
			wantInventory[[2]string{row[0], row[1]}] = row[4]
		}
	}
	for _, api := range testutil.ApexCaptureAPIs() {
		t.Run(api, func(t *testing.T) {
			org := testDataOrg()
			org.APIVersion = api
			org.Objects["Probe__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Probe__c", Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}}}, Records: map[storage.ID]storage.Record{}}
			// The Schema.SObjectType.Account.Name assertion below preserves prior
			// local describe-property behavior; no native row is claimed for it.
			program, err := CompileAnonymousWithOptions(`
System.assertEquals('Name', Account.SObjectType.Name.getDescribe().getName());
System.assertEquals('Id', Account.SObjectType.Id.getDescribe().getName());
System.assertEquals('Name', Probe__c.SObjectType.Name.getDescribe().getName());
System.assertEquals(Account.Name, Account.SObjectType.Name);
System.assertEquals('Account', Schema.SObjectType.Account.Name);
`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			org.Metadata.FieldSets = []storage.FieldSetMetadata{
				{ObjectName: "Probe__c", Name: "Main", Fields: []storage.FieldSetMemberMetadata{{Field: "Name"}}},
				{ObjectName: "Probe__c", Name: "MainList", Fields: []storage.FieldSetMemberMetadata{{Field: "Name"}}},
			}
			machine.SetOrg(&org)
			program, err = CompileAnonymousWithOptions(string(inventory), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Debug) != 2 {
				t.Fatalf("expected both native inventory markers, got %v", result.Debug)
			}
			for i, probe := range []struct{ prefix, name string }{
				{"CAPTURE_OBJECTS=", "custom_object_inventory"},
				{"CAPTURE_FIELDSETS=", "probe_fieldset_inventory"},
			} {
				var keys []string
				if err := json.Unmarshal([]byte(strings.TrimPrefix(result.Debug[i], probe.prefix)), &keys); err != nil {
					t.Fatal(err)
				}
				if got, want := "["+strings.Join(keys, ",")+"]", wantInventory[[2]string{api, probe.name}]; got != want {
					t.Errorf("%s = %s, native %s", probe.name, got, want)
				}
			}
		})
	}
}
