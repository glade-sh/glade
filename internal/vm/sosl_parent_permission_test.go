package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/sosl"
	"github.com/glade-sh/glade/internal/storage"
)

func TestSOSLUserModeParentProjection(t *testing.T) {
	for _, tc := range []struct {
		name        string
		readAccount bool
		readName    bool
	}{
		{name: "denied object"},
		{name: "denied field", readAccount: true},
		{name: "allowed field beside denied field", readAccount: true, readName: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org, user := permissionAugmentOrg(t)
			const (
				profileID = "00e000000000998"
				contactID = "003000000000901AAA"
				accountID = "001000000000901AAA"
			)
			user.Fields["profileId"] = String(profileID)
			storage.EnsureStandardObject(&org, "Contact")
			org.Objects["Contact"].Records[contactID] = storage.Record{
				ID: contactID, Object: "Contact",
				System: storage.SystemFields{OwnerID: storage.ID(stringField(user, "Id"))},
				Fields: map[string]storage.Value{
					"LastName": storage.StringValue("Probe"), "AccountId": storage.IDValue(accountID),
				},
			}
			org.Objects["ObjectPermissions"].Records["110000000000901"] = storage.Record{
				ID: "110000000000901", Object: "ObjectPermissions",
				Fields: map[string]storage.Value{
					"ParentId": storage.IDValue(profileID), "SObjectType": storage.StringValue("Account"),
					"PermissionsRead": storage.BooleanValue(tc.readAccount),
				},
			}
			org.Objects["Account"].Records[accountID].Fields["Industry"] = storage.StringValue("Technology")
			org.Objects["FieldPermissions"].Records["0FP000000000901"] = storage.Record{
				ID: "0FP000000000901", Object: "FieldPermissions",
				Fields: map[string]storage.Value{
					"ParentId": storage.IDValue(profileID), "SObjectType": storage.StringValue("Account"),
					"Field": storage.StringValue("Account.Name"), "PermissionsRead": storage.BooleanValue(tc.readName),
				},
			}

			org.Objects["FieldPermissions"].Records["0FP000000000902"] = storage.Record{
				ID: "0FP000000000902", Object: "FieldPermissions",
				Fields: map[string]storage.Value{
					"ParentId": storage.IDValue(profileID), "SObjectType": storage.StringValue("Account"),
					"Field": storage.StringValue("Account.Industry"), "PermissionsRead": storage.BooleanValue(false),
				},
			}

			org.Objects["FieldPermissions"].Records["0FP000000000903"] = storage.Record{
				ID: "0FP000000000903", Object: "FieldPermissions",
				Fields: map[string]storage.Value{
					"ParentId": storage.IDValue(profileID), "SObjectType": storage.StringValue("Contact"),
					"Field": storage.StringValue("Contact.AccountId"), "PermissionsRead": storage.BooleanValue(true),
				},
			}

			machine := New(nil)
			machine.SetOrg(&org)
			machine.executionUser = user
			machine.fixedSearchResultsSet = true
			machine.fixedSearchResults = []Value{String(contactID)}
			if machine.currentUserObjectPermission("Account", "isAccessible") != tc.readAccount ||
				machine.currentUserFieldPermission("Account", "Name", "isAccessible") != tc.readName ||
				machine.currentUserFieldPermission("Account", "Industry", "isAccessible") {
				t.Fatal("unexpected parent permissions in fixture")
			}

			query, err := sosl.Parse("FIND {Probe} IN ALL FIELDS RETURNING Contact(Id, Account.Name, Account.Industry)")
			if err != nil {
				t.Fatal(err)
			}
			readParent := func(mode string) Value {
				t.Helper()
				groups, err := machine.executeSOSLQuery(query, accessLevelValue(mode))
				if err != nil || len(groups) != 1 || len(groups[0].Rows.Coll.GetList()) != 1 {
					t.Fatalf("%s search lost its Contact result: %v, %v", mode, groups, err)
				}
				return groups[0].Rows.Coll.GetList()[0].Fields["Account"]
			}
			systemParent := readParent("SYSTEM_MODE")
			if systemParent.Fields["Name"].Text != "Acme" || systemParent.Fields["Industry"].Text != "Technology" {
				t.Fatalf("system mode did not materialize both parent fields: %v", systemParent)
			}
			userParent := readParent("USER_MODE")
			if name, present := userParent.Fields["Name"]; present != tc.readName || tc.readName && name.Text != "Acme" {
				t.Fatalf("unexpected user mode parent Name: %v, present=%t", name, present)
			}
			if industry, present := userParent.Fields["Industry"]; present {
				t.Fatalf("user mode materialized denied parent Industry: %v", industry)
			}
		})
	}
}
