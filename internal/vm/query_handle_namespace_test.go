package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestQueryHandlesRetainCreationNamespace(t *testing.T) {
	for _, cursor := range []bool{false, true} {
		name := "locator"
		if cursor {
			name = "cursor"
		}
		t.Run(name, func(t *testing.T) {
			org := testDataOrg()
			addSOQLNamespaceCollision(&org, "pkg")
			machine := New(nil)
			machine.SetOrg(&org)
			machine.currentMethod = Method{APIVersion: "67.0", SourceContextBound: true, Namespace: "pkg"}
			handle, err := machine.databaseQueryHandle(
				String("SELECT ReleaseFlag__c FROM Account WHERE ReleaseFlag__c = 'packaged'"),
				Null, accessLevelValue("SYSTEM_MODE"), cursor, &Result{},
			)
			if err != nil {
				t.Fatal(err)
			}
			if count := len(handle.Fields["Records"].Coll.GetList()); count != 1 {
				t.Fatalf("construction got %d records, want 1", count)
			}

			// Fetch from a subscriber frame after updating the live packaged field.
			machine.currentMethod.Namespace = ""
			account := machine.Org.Objects["Account"]
			const accountID = "001000000000901AAA"
			record := account.Records[accountID]
			record.Fields = map[string]storage.Value{
				"ReleaseFlag__c": storage.StringValue("local"), "pkg__ReleaseFlag__c": storage.StringValue("updated"),
			}
			account.PutRecord(accountID, record)
			machine.Org.Objects["Account"] = account

			var row Value
			if cursor {
				page, _, _, _, err := machine.databaseCursorFetch(handle, "fetch", []Value{Int(0), Int(1)}, false)
				if err != nil || len(page.Coll.GetList()) != 1 {
					t.Fatalf("cursor fetch got %v, %v", page, err)
				}
				row = page.Coll.GetList()[0]
			} else {
				iterator, _, _, _, err := machine.databaseQueryLocatorIterator(handle)
				if err != nil {
					t.Fatal(err)
				}
				row, _, _, _, err = machine.callQueryLocatorIterator(iterator, "next", nil)
				if err != nil {
					t.Fatal(err)
				}
			}
			if got := row.Fields["pkg__ReleaseFlag__c"].Text; got != "updated" {
				t.Fatalf("refresh got packaged value %q and local value %q", got, row.Fields["ReleaseFlag__c"].Text)
			}
		})
	}
}
