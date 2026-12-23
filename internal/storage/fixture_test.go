package storage

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestApplyFixtureResolvesAliasesAndRelationshipRefs(t *testing.T) {
	org := fixtureRelationshipOrg()

	err := ApplyFixture(&org, Fixture{
		Version: FixtureVersion,
		Objects: []FixtureObject{
			{Name: "Account", Records: []FixtureRecord{{Alias: "acme", Fields: map[string]Value{"Name": StringValue("Acme")}}}},
			{Name: "Contact", Records: []FixtureRecord{{Alias: "smith", FieldRefs: map[string]string{"AccountId": "acme"}}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(org.Objects["Account"].Records) != 1 || len(org.Objects["Contact"].Records) != 1 {
		t.Fatalf("records = %#v", org.Objects)
	}
	var accountID ID
	for id := range org.Objects["Account"].Records {
		accountID = id
	}
	for _, contact := range org.Objects["Contact"].Records {
		if got := contact.Fields["AccountId"].ID; got != accountID {
			t.Fatalf("AccountId = %q, want %q", got, accountID)
		}
	}
}

func TestApplyAndDiscardMatchesApplyFixture(t *testing.T) {
	const input = `{"objects":[
		{"name":"Account","records":[{"alias":"acme","fields":{
			"name":{"kind":"string","string":"Acme"},
			"Description":{"kind":"string","string":"overridden"}},"explicitNulls":["description"]}]},
		{"name":"Contact","records":[{"fieldRefs":{"AccountId":"Account.acme"}}]}
	]}`
	fixture, err := ReadFixture(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	want := fixtureRelationshipOrg()
	if err := ApplyFixture(&want, fixture); err != nil {
		t.Fatal(err)
	}
	got := fixtureRelationshipOrg()
	if err := fixture.ApplyAndDiscard(&got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fixture, Fixture{}) {
		t.Fatal("fixture retained input after application")
	}
	if !reflect.DeepEqual(FixtureFromOrg(got), FixtureFromOrg(want)) {
		t.Fatal("applied fixture differs from copying path")
	}
}

func TestEnsureStandardObjectFieldsUsesCustomRelationshipNameAsChildRelationship(t *testing.T) {
	definition := ObjectDefinition{
		APIName: "EducationDegree__c",
		Fields: map[string]Field{
			"Education__c": {APIName: "Education__c", Type: FieldReference, ReferenceTo: []string{"Education__c"}, RelationshipName: "EducationDegrees"},
		},
	}

	EnsureStandardObjectFields(&definition)
	relations := definition.Relations
	var childRelationship string
	for _, relation := range relations {
		if relation.Field == "Education__c" {
			childRelationship = relation.ChildRelationship
			break
		}
	}
	if got := childRelationship; got != "EducationDegrees__r" {
		t.Fatalf("ChildRelationship = %q, want EducationDegrees__r", got)
	}
}

func TestApplyMultiCurrencyDoesNotAddCurrencyFieldToGroup(t *testing.T) {
	org := NewOrgState()
	EnsureStandardObject(&org, "Group")

	applyMultiCurrency(&org)

	if _, ok := org.Objects["Group"].Definition.Fields["CurrencyIsoCode"]; ok {
		t.Fatalf("Group should not have CurrencyIsoCode: %#v", org.Objects["Group"].Definition.Fields["CurrencyIsoCode"])
	}
}

func TestReadFixtureReportsUnsupportedVersionAsTypedError(t *testing.T) {
	_, err := ReadFixture(strings.NewReader(`{"version":"glade.storage.v0"}`))
	var versionErr UnsupportedFixtureVersionError
	if !errors.As(err, &versionErr) {
		t.Fatalf("error = %T %v, want UnsupportedFixtureVersionError", err, err)
	}
	if versionErr.Version != "glade.storage.v0" {
		t.Fatalf("version = %q", versionErr.Version)
	}
}

func TestWriteFixtureRejectsUnsupportedVersion(t *testing.T) {
	var out strings.Builder
	err := WriteFixture(&out, Fixture{Version: "glade.storage.v0"})
	var versionErr UnsupportedFixtureVersionError
	if !errors.As(err, &versionErr) || versionErr.Version != "glade.storage.v0" {
		t.Fatalf("WriteFixture error = %v", err)
	}
	if out.Len() != 0 {
		t.Fatal("WriteFixture emitted an unsupported fixture")
	}
	if err := WriteFixture(&out, Fixture{}); err != nil {
		t.Fatal(err)
	}
	if fixture, err := ReadFixture(strings.NewReader(out.String())); err != nil || fixture.Version != FixtureVersion {
		t.Fatalf("unversioned fixture round trip: version=%q, error=%v", fixture.Version, err)
	}
}

func TestApplyFixtureResolvesQualifiedAndPolymorphicAliases(t *testing.T) {
	org := fixtureRelationshipOrg()
	err := ApplyFixture(&org, Fixture{
		Version: FixtureVersion,
		Objects: []FixtureObject{
			{Name: "Account", Records: []FixtureRecord{{Alias: "shared", Fields: map[string]Value{"Name": StringValue("Acme")}}}},
			{Name: "Contact", Records: []FixtureRecord{{Alias: "shared", Fields: map[string]Value{"LastName": StringValue("Smith")}, FieldRefs: map[string]string{"AccountId": "Account.shared"}}}},
			{Name: "Task", Records: []FixtureRecord{{Alias: "task", FieldRefs: map[string]string{"WhatId": "Account.shared", "WhoId": "Contact.shared"}}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var accountID, contactID ID
	for id := range org.Objects["Account"].Records {
		accountID = id
	}
	for id := range org.Objects["Contact"].Records {
		contactID = id
	}
	for _, task := range org.Objects["Task"].Records {
		if got := task.Fields["WhatId"].ID; got != accountID {
			t.Fatalf("WhatId = %q, want %q", got, accountID)
		}
		if got := task.Fields["WhoId"].ID; got != contactID {
			t.Fatalf("WhoId = %q, want %q", got, contactID)
		}
	}
}

func TestApplyFixtureRejectsAmbiguousAndInvalidRelationshipAliases(t *testing.T) {
	ambiguous := fixtureRelationshipOrg()
	err := ApplyFixture(&ambiguous, Fixture{
		Version: FixtureVersion,
		Objects: []FixtureObject{
			{Name: "Account", Records: []FixtureRecord{{Alias: "shared", Fields: map[string]Value{"Name": StringValue("Acme")}}}},
			{Name: "Contact", Records: []FixtureRecord{{Alias: "shared", Fields: map[string]Value{"LastName": StringValue("Smith")}}}},
			{Name: "Task", Records: []FixtureRecord{{FieldRefs: map[string]string{"WhatId": "shared"}}}},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "ambiguous fixture alias") {
		t.Fatalf("ambiguous error = %v", err)
	}

	duplicateSameObject := fixtureRelationshipOrg()
	err = ApplyFixture(&duplicateSameObject, Fixture{
		Version: FixtureVersion,
		Objects: []FixtureObject{
			{Name: "Account", Records: []FixtureRecord{
				{Alias: "shared", Fields: map[string]Value{"Name": StringValue("Acme")}},
				{Alias: "shared", Fields: map[string]Value{"Name": StringValue("GloboCorp")}},
			}},
			{Name: "Contact", Records: []FixtureRecord{{FieldRefs: map[string]string{"AccountId": "shared"}}}},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "ambiguous fixture alias") {
		t.Fatalf("same-object duplicate error = %v", err)
	}

	wrongTarget := fixtureRelationshipOrg()
	err = ApplyFixture(&wrongTarget, Fixture{
		Version: FixtureVersion,
		Objects: []FixtureObject{
			{Name: "Contact", Records: []FixtureRecord{{Alias: "smith", Fields: map[string]Value{"LastName": StringValue("Smith")}}}},
			{Name: "Contact", Records: []FixtureRecord{{Alias: "jones", Fields: map[string]Value{"LastName": StringValue("Jones")}, FieldRefs: map[string]string{"AccountId": "Contact.smith"}}}},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "cannot populate Contact.AccountId") {
		t.Fatalf("wrong target error = %v", err)
	}
}

func TestApplyFixtureInitializesNilExistingRecordMaps(t *testing.T) {
	org := NewOrgState()
	org.Objects["Account"] = ObjectState{
		Definition: ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]Field{"Name": {APIName: "Name", Type: FieldString}}},
	}
	err := ApplyFixture(&org, Fixture{
		Version: FixtureVersion,
		Objects: []FixtureObject{
			{Name: "Account", Records: []FixtureRecord{{Alias: "acme", Fields: map[string]Value{"Name": StringValue("Acme")}}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(org.Objects["Account"].Records) != 1 {
		t.Fatalf("records = %#v", org.Objects["Account"].Records)
	}
}

func TestApplyFixtureEnsuresKnownStandardObjectShape(t *testing.T) {
	org := NewOrgState()
	err := ApplyFixture(&org, Fixture{
		Version: FixtureVersion,
		Objects: []FixtureObject{
			{Name: "Contact", Records: []FixtureRecord{{Fields: map[string]Value{"LastName": StringValue("Smith")}}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	contact := org.Objects["Contact"]
	if contact.Definition.KeyPrefix != "003" {
		t.Fatalf("Contact key prefix = %q", contact.Definition.KeyPrefix)
	}
	for _, field := range []string{"Name", "LastName", "AccountId"} {
		if _, ok := contact.Definition.Fields[field]; !ok {
			t.Fatalf("Contact missing standard field %s: %#v", field, contact.Definition.Fields)
		}
	}
	if len(contact.Records) != 1 {
		t.Fatalf("Contact records = %#v", contact.Records)
	}
}

func TestApplyFixtureKeepsIDsForDuplicateObjectBlocks(t *testing.T) {
	org := fixtureRelationshipOrg()
	err := ApplyFixture(&org, Fixture{
		Version: FixtureVersion,
		Objects: []FixtureObject{
			{Name: "Account", Records: []FixtureRecord{
				{Alias: "acme", Fields: map[string]Value{"Name": StringValue("Acme")}},
				{Alias: "global", Fields: map[string]Value{"Name": StringValue("Global Media")}},
			}},
			{Name: "Account", Records: []FixtureRecord{
				{Alias: "edge", Fields: map[string]Value{"Name": StringValue("Edge")}},
			}},
			{Name: "Contact", Records: []FixtureRecord{
				{Fields: map[string]Value{"LastName": StringValue("Smith")}, FieldRefs: map[string]string{"AccountId": "Account.global"}},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(org.Objects["Account"].Records) != 3 {
		t.Fatalf("Account records = %d", len(org.Objects["Account"].Records))
	}
	var globalID ID
	for id, account := range org.Objects["Account"].Records {
		if account.Fields["Name"].String == "Global Media" {
			globalID = id
		}
	}
	if globalID == "" {
		t.Fatalf("missing Global Media record: %#v", org.Objects["Account"].Records)
	}
	for _, contact := range org.Objects["Contact"].Records {
		if got := contact.Fields["AccountId"].ID; got != globalID {
			t.Fatalf("AccountId = %q, want %q", got, globalID)
		}
	}
}

func TestApplyFixtureReservesIDsBeforeGenerating(t *testing.T) {
	org := fixtureRelationshipOrg()
	const storedID ID = "001000000000003AAA"
	account := org.Objects["Account"]
	account.PutRecord(storedID, Record{
		ID:     storedID,
		Object: "Account",
		Fields: map[string]Value{"Name": StringValue("Stored")},
	})
	org.Objects["Account"] = account

	rows := []FixtureRecord{
		{ID: "001000000000001", Fields: map[string]Value{"Name": StringValue("First")}},
		{Fields: map[string]Value{"Name": StringValue("Generated")}},
		{ID: "001000000000002", Fields: map[string]Value{"Name": StringValue("Last")}},
	}
	fixture := Fixture{Version: FixtureVersion, Objects: []FixtureObject{{Name: "Account", Records: rows}}}
	if err := ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}

	if got := org.IDSequences["Account"]; got != 1 {
		t.Errorf("Account sequence = %d, want 1", got)
	}
	records := org.Objects["Account"].Records
	want := map[ID]string{
		"001000000000001": "First",
		"001000000000002": "Last",
		storedID:          "Stored",
		"001000000000004": "Generated",
	}
	if len(records) != len(want) {
		t.Errorf("Account record count = %d, want %d", len(records), len(want))
	}
	for id, name := range want {
		if got := records[id].Fields["Name"].String; got != name {
			t.Errorf("Account %s Name = %q, want %q", id, got, name)
		}
	}
}

func TestSeedFixturesUpdatesRetriedProfileAcrossFiles(t *testing.T) {
	const first = `{"objects":[
		{"name":"Profile","records":[
			{"id":"00e000000001001","fields":{"Name":{"kind":"string","string":"Occupied"}}},
			{"alias":"linked","fields":{"Name":{"kind":"string","string":"Original"}}}
		]},
		{"name":"User","records":[{"id":"005000000000001","fieldRefs":{"ProfileId":"Profile.linked"}}]}
	]}`
	const second = `{"objects":[
		{"name":"Profile","records":[
			{"id":"00e000000001002","fields":{"Name":{"kind":"string","string":"Updated"}}}
		]}
	]}`
	var fixtures []Fixture
	for _, input := range []string{first, second} {
		fixture, err := ReadFixture(strings.NewReader(input))
		if err != nil {
			t.Fatal(err)
		}
		fixtures = append(fixtures, fixture)
	}
	org := NewOrgState()
	// Make the collision come from the first fixture, independent of seeded rows.
	EnsureStandardObject(&org, "Profile")
	org.IDSequences["Profile"] = 46_656 // Base-36 1000.
	profileCount := len(org.Objects["Profile"].Records)
	if index, err := SeedFixtures(&org, fixtures); err != nil {
		t.Fatalf("fixture %d: %v", index, err)
	}
	profiles := org.Objects["Profile"].Records
	profileID := org.Objects["User"].Records["005000000000001"].Fields["ProfileId"].ID
	if name := profiles[profileID].Fields["Name"].String; profileID != "00e000000001002" || name != "Updated" {
		t.Fatalf("user links to profile %q named %q, want updated profile 00e000000001002", profileID, name)
	}
	if got := len(profiles) - profileCount; got != 2 {
		t.Fatalf("fixture added %d profiles, want 2", got)
	}
	if got := profiles["00e000000001001"].Fields["Name"].String; got != "Occupied" {
		t.Fatalf("original occupant name = %q, want Occupied", got)
	}
	if got := org.IDSequences["Profile"]; got != 46_657 {
		t.Fatalf("saved Profile sequence = %d, want 46657", got)
	}
}

// Every setup object whose loader skips occupied IDs keeps the retried
// fixture row on the next ID, so a later file can update it by that ID and
// an alias reference follows the update (PermissionSetAssignment covers the
// reference case).
func TestSeedFixturesUpdatesRetriedSetupRowsAcrossFiles(t *testing.T) {
	for _, objectName := range []string{
		"CustomPermission", "FieldPermissions", "MutingPermissionSet", "ObjectPermissions",
		"PermissionSet", "PermissionSetAssignment", "PermissionSetGroup", "UserLicense",
	} {
		t.Run(objectName, func(t *testing.T) {
			prefix := StandardKeyPrefix(objectName)
			occupied, updated := ID(prefix+"000000001001"), ID(prefix+"000000001002")
			first := Fixture{Objects: []FixtureObject{{Name: objectName, Records: []FixtureRecord{
				{ID: occupied, Fields: map[string]Value{"Description": StringValue("Occupied")}},
				{Alias: "linked", Fields: map[string]Value{"Description": StringValue("Original")}},
			}}}}
			if objectName == "PermissionSet" {
				first.Objects = append(first.Objects, FixtureObject{Name: "PermissionSetAssignment", Records: []FixtureRecord{
					{ID: "0Pa000000000001", FieldRefs: map[string]string{"PermissionSetId": "PermissionSet.linked"}},
				}})
			}
			second := Fixture{Objects: []FixtureObject{{Name: objectName, Records: []FixtureRecord{
				{ID: updated, Fields: map[string]Value{"Description": StringValue("Updated")}},
			}}}}
			org := NewOrgState()
			EnsureStandardObject(&org, objectName)
			org.IDSequences[objectName] = 46_656 // Base-36 1000.
			count := len(org.Objects[objectName].Records)
			if index, err := SeedFixtures(&org, []Fixture{first, second}); err != nil {
				t.Fatalf("fixture %d: %v", index, err)
			}
			records := org.Objects[objectName].Records
			if got := records[updated].Fields["Description"].String; got != "Updated" {
				t.Fatalf("retried row %q has description %q, want Updated", updated, got)
			}
			if got := len(records) - count; got != 2 {
				t.Fatalf("fixtures added %d rows, want 2", got)
			}
			if got := records[occupied].Fields["Description"].String; got != "Occupied" {
				t.Fatalf("original occupant description = %q, want Occupied", got)
			}
			if got := org.IDSequences[objectName]; got != 46_657 {
				t.Fatalf("saved %s sequence = %d, want 46657", objectName, got)
			}
			if objectName == "PermissionSet" {
				assignment := org.Objects["PermissionSetAssignment"].Records["0Pa000000000001"]
				if got := assignment.Fields["PermissionSetId"].ID; got != updated {
					t.Fatalf("assignment links to permission set %q, want updated %q", got, updated)
				}
			}
		})
	}
}

func TestFixtureRetriesPreserveSetupLoaderIDs(t *testing.T) {
	for _, objectName := range []string{
		"CustomPermission", "FieldPermissions", "MutingPermissionSet", "ObjectPermissions",
		"PermissionSet", "PermissionSetAssignment", "PermissionSetGroup", "Profile", "UserLicense",
	} {
		t.Run(objectName, func(t *testing.T) {
			org := NewOrgState()
			EnsureStandardObject(&org, objectName)
			// Start past the built-in seed IDs so the collision comes from
			// the fixture and the next cursor is available to the loader.
			org.IDSequences[objectName] = 50_000
			loader := NewStandardIDGenerator()
			loader.Sequences = copySequences(org.IDSequences)
			first, err := loader.Next(objectName)
			if err != nil {
				t.Fatal(err)
			}
			retried, err := loader.Next(objectName)
			if err != nil {
				t.Fatal(err)
			}
			fixture := Fixture{Objects: []FixtureObject{{Name: objectName, Records: []FixtureRecord{
				{ID: first},
				{Fields: map[string]Value{"Description": StringValue("Imported fixture row")}},
			}}}}
			if err := ApplyFixture(&org, fixture); err != nil {
				t.Fatal(err)
			}
			object := org.Objects[objectName]
			if got := object.Records[retried].Fields["Description"].String; got != "Imported fixture row" {
				t.Fatalf("retried row %q has description %q, want the imported row", retried, got)
			}
			if got, want := org.IDSequences[objectName], uint64(50_001); got != want {
				t.Fatalf("saved sequence = %d, want %d", got, want)
			}

			// Project setup loaders allocate from the saved cursor and write
			// the new row directly under the allocated ID.
			loader.Sequences = copySequences(org.IDSequences)
			id, err := loader.NextUnoccupied(objectName, object.Records)
			if err != nil {
				t.Fatal(err)
			}
			if IDsEqual(id, first) || IDsEqual(id, retried) {
				t.Fatalf("setup loader allocated occupied ID %q", id)
			}
		})
	}
}

func TestApplyFixtureKeepsReseededRecordType(t *testing.T) {
	recordType := func(id ID, name string) FixtureObject {
		return FixtureObject{Name: "RecordType", Records: []FixtureRecord{{ID: id, Fields: map[string]Value{"Name": StringValue(name)}}}}
	}
	for _, pending := range []bool{false, true} {
		org := fixtureRelationshipOrg()
		account := org.Objects["Account"]
		account.Definition.RecordTypes = []RecordTypeInfo{{DeveloperName: "Retail", Name: "Retail", Active: true}}
		org.Objects["Account"] = account
		const explicit ID = "012000000000001"
		fixture := Fixture{Objects: []FixtureObject{
			recordType(explicit, "Imported"),
			{Name: "Account"},
			recordType("", "Generated"),
		}}
		retail := ID("012000000000003")
		wantRows := map[ID]string{explicit: "Imported", "012000000000002": "Generated"}
		if pending {
			fixture.Objects = append(fixture.Objects, recordType(retail, "Unrelated"))
			wantRows[retail] = "Unrelated"
			retail = "012000000000004"
		}
		wantRows[retail] = "Retail"
		if err := ApplyFixture(&org, fixture); err != nil {
			t.Fatal(err)
		}
		rows := org.Objects["RecordType"].Records
		if id := org.Objects["Account"].Definition.RecordTypes[0].ID; id != retail {
			t.Errorf("Account Retail ID = %s, want %s", id, retail)
		}
		for id, want := range wantRows {
			if got := rows[id].Fields["Name"].String; got != want {
				t.Errorf("RecordType %s Name = %q, want %q", id, got, want)
			}
		}
	}
}

func fixtureRelationshipOrg() OrgState {
	org := NewOrgState()
	org.Objects["Account"] = ObjectState{
		Definition: ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]Field{"Name": {APIName: "Name", Type: FieldString}}},
		Records:    make(map[ID]Record),
	}
	org.Objects["Contact"] = ObjectState{
		Definition: ObjectDefinition{APIName: "Contact", KeyPrefix: "003", Fields: map[string]Field{
			"LastName":  {APIName: "LastName", Type: FieldString},
			"AccountId": {APIName: "AccountId", Type: FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account"},
		}},
		Records: make(map[ID]Record),
	}
	org.Objects["Task"] = ObjectState{
		Definition: ObjectDefinition{APIName: "Task", KeyPrefix: "00T", Fields: map[string]Field{
			"Subject": {APIName: "Subject", Type: FieldString},
			"WhoId":   {APIName: "WhoId", Type: FieldReference, ReferenceTo: []string{"Contact"}},
			"WhatId":  {APIName: "WhatId", Type: FieldReference, ReferenceTo: []string{"Account"}},
		}},
		Records: make(map[ID]Record),
	}
	return org
}

func TestEnsureDeterministicPlatformData(t *testing.T) {
	org := NewOrgState()
	org.Objects["Account"] = ObjectState{
		Definition: ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]Field{"Name": {APIName: "Name", Type: FieldString}}},
		Records:    make(map[ID]Record),
	}
	EnsureDeterministicPlatformData(&org)
	for _, objectName := range []string{"Organization", "UserRole", "User", "UserLogin", "Profile", "UserLicense", "Network", "PermissionSet", "PermissionSetAssignment", "ObjectPermissions", "RecordType"} {
		want := 1
		// standard_catalog_additions (API 50.0-68.0): 92 sets; profile_usertype: 38 profiles
		// (13 setup profiles plus 25 inventory-only ones), 31 user licenses.
		// profile_account_contact_rows: 56 Account/Contact rows, two of which
		// merge into the fixed-ID seed rows; the seed adds 4 more rows.
		if objectName == "Profile" {
			want = 38
		}
		if objectName == "UserLicense" {
			want = 31
		}
		if objectName == "ObjectPermissions" {
			// Native profile_object_inventory rows add 10 captured
			// Standard User/Campaign,Case,Lead,Pricebook2,Product2 grants.
			// standard_permission_set_rows adds 62 Account and Contact rows
			// of standard sets and 82 rows whose parent is a license.
			// standard_catalog_additions adds the Account and Contact rows of
			// IdentityWasmRefAppC2CPermSet and one C2CScsPermSet row.
			// shipped_profile_access/rows.tsv adds 84 rows of the shipped
			// profiles' own sets for the eight sales objects.
			want = 68 + 62 + 82 + 3 + 84
		}
		if objectName == "UserRole" {
			want = 18
		}
		if objectName == "User" {
			want = 2
		}
		if objectName == "UserLogin" {
			want = 2
		}
		if objectName == "Network" {
			want = 0
		}
		if objectName == "PermissionSet" {
			want = 92
		}
		if objectName == "RecordType" {
			want = 0
		}
		if len(org.Objects[objectName].Records) != want {
			t.Fatalf("%s records = %#v", objectName, InspectOrg("", org))
		}
	}
	document, ok := org.Objects["Document"]
	if !ok || document.Definition.KeyPrefix != "015" || document.Definition.Fields["Body"].Type != FieldBlob || document.Definition.Fields["IsPublic"].Type != FieldBoolean {
		t.Fatalf("document definition = %#v", document.Definition)
	}
	if len(org.Objects["Account"].Definition.RecordTypes) != 1 {
		t.Fatalf("account record types = %#v", org.Objects["Account"].Definition.RecordTypes)
	}
	if field, ok := org.Objects["Contact"].Definition.Fields["Name"]; !ok || field.Type != FieldString {
		t.Fatalf("Contact.Name field = %#v, %v", field, ok)
	}
	if len(org.Objects["Opportunity"].Definition.RecordTypes) == 0 {
		t.Fatalf("Opportunity record types = %#v", org.Objects["Opportunity"].Definition.RecordTypes)
	}
	for _, objectName := range []string{"Account", "Opportunity"} {
		id := org.Objects[objectName].Definition.RecordTypes[0].ID
		if id != "012000000000000AAA" {
			t.Fatalf("%s Master mapping ID = %s", objectName, id)
		}
		if _, exists := org.Objects["RecordType"].Records[id]; exists {
			t.Fatalf("describe-only Master was seeded as a record for %s", objectName)
		}
	}
	if len(org.Objects["User"].Records) != 2 || len(org.Objects["UserLogin"].Records) != 2 || len(org.Objects["Profile"].Records) != 38 || len(org.Objects["UserLicense"].Records) != 31 {
		t.Fatalf("platform records = %#v", InspectOrg("", org))
	}
	// profile_usertype: the fresh org has no Customer Community Guest User.
	if profile, ok := findRecordByStringField(org.Objects["Profile"].Records, "Name", "Customer Community Guest User"); ok {
		t.Fatalf("unexpected guest profile: %#v", profile)
	}
	if profile, ok := findRecordByStringField(org.Objects["Profile"].Records, "Name", "Customer Community Login User"); !ok || profile.Fields["UserType"].String != "CspLitePortal" {
		t.Fatalf("community login profile = %#v, %v", profile, ok)
	}
	user, ok := org.Objects["User"].Records[DefaultUserID]
	if !ok {
		t.Fatalf("missing deterministic user: %#v", org.Objects["User"].Records)
	}
	if user.Fields["UserRoleId"].Kind != ValueNull || user.Fields["LocaleSidKey"].String != "en_US" || user.Fields["TimeZoneSidKey"].String != "America/Los_Angeles" {
		t.Fatalf("user fields = %#v", user.Fields)
	}
	if org.Objects["Organization"].Records["00D000000000mH2"].Fields["TimeZoneSidKey"].String != "America/Los_Angeles" {
		t.Fatal("deterministic Organization zone differs from the captured running-user zone")
	}
	if _, ok := org.Objects["User"].Records["005000000000002"]; ok {
		t.Fatal("seeded user occupies a zero-padded fabricated User Id")
	}
	automatedProcessUser, ok := org.Objects["User"].Records[defaultAutomatedProcessUserID]
	if !ok || automatedProcessUser.Fields["Name"].String != "Automated Process" || automatedProcessUser.Fields["UserType"].String != "AutomatedProcess" {
		t.Fatalf("automated process user = %#v, %v", automatedProcessUser, ok)
	}
	if !automatedProcessUser.Fields["IsActive"].Boolean || automatedProcessUser.Fields["ProfileId"].ID != "00e000000000009" {
		t.Fatalf("automated process user active/profile fields = %#v", automatedProcessUser.Fields)
	}
	if got := org.IDSequences["Profile"]; got != 16 {
		t.Fatalf("profile seed sequence = %d, want 16", got)
	}
	automatedProfileID := automatedProcessUser.Fields["ProfileId"].ID
	if profile, ok := org.Objects["Profile"].Records[automatedProfileID]; ok {
		t.Fatalf("automated process identity exposed an unobserved profile: %#v", profile)
	}
	for _, permissionSet := range org.Objects["PermissionSet"].Records {
		if permissionSet.Fields["IsOwnedByProfile"].Boolean && permissionSet.Fields["ProfileId"].ID == automatedProfileID {
			t.Fatalf("unexpected automated process profile-owned permission set: %#v", permissionSet)
		}
	}
	if license, ok := org.Objects["UserLicense"].Records["100000000000001"]; !ok || license.Fields["LicenseDefinitionKey"].String != "SFDC" {
		t.Fatalf("salesforce license = %#v, %v", license, ok)
	}
	if license, ok := org.Objects["UserLicense"].Records["100000000000002"]; !ok || license.Fields["LicenseDefinitionKey"].String != "PID_Customer_Community_Login" || license.Fields["Name"].String != "Customer Community Login" {
		t.Fatalf("community license = %#v, %v", license, ok)
	}
	if _, ok := org.Objects["Network"]; ok {
		t.Fatal("default org without Communities must not expose Network schema")
	}
	minimumAccessSets := 0
	for _, permissionSet := range org.Objects["PermissionSet"].Records {
		if permissionSet.Fields["IsOwnedByProfile"].Boolean && IDsEqual(permissionSet.Fields["ProfileId"].ID, "00e000000000002") {
			minimumAccessSets++
		}
	}
	if minimumAccessSets != 1 {
		t.Fatalf("minimum access profile-owned permission sets = %d, want 1", minimumAccessSets)
	}
	if refs := org.Objects["Attachment"].Definition.Fields["ParentId"].ReferenceTo; !containsStringFold(refs, "User") {
		t.Fatalf("Attachment.ParentId references = %#v, want User", refs)
	}
	if refs := org.Objects["Document"].Definition.Fields["FolderId"].ReferenceTo; !containsStringFold(refs, "User") {
		t.Fatalf("Document.FolderId references = %#v, want User", refs)
	}
	EnsureStandardObject(&org, "FeedItem")
	if refs := org.Objects["FeedItem"].Definition.Fields["ParentId"].ReferenceTo; !containsStringFold(refs, "User") || !containsStringFold(refs, "CollaborationGroup") {
		t.Fatalf("FeedItem.ParentId references = %#v, want User and CollaborationGroup", refs)
	}
	if org.Objects["ContentVersion"].Definition.Fields["ContentDocumentId"].Required {
		t.Fatalf("ContentVersion.ContentDocumentId should be optional for first-version inserts")
	}
	orgRecord := org.Objects["Organization"].Records["00D000000000mH2"]
	if orgRecord.Fields["IsSandbox"].Kind != ValueBoolean || !orgRecord.Fields["IsSandbox"].Boolean {
		t.Fatalf("organization fields = %#v", orgRecord.Fields)
	}
	stageState, ok := org.Objects["OpportunityStage"]
	if !ok || len(stageState.Records) != 10 {
		t.Fatalf("OpportunityStage records = %#v", stageState.Records)
	}
	won, ok := findRecordByStringField(stageState.Records, "MasterLabel", "Closed Won")
	if !ok || !won.Fields["IsWon"].Boolean || !won.Fields["IsClosed"].Boolean || !won.Fields["IsActive"].Boolean {
		t.Fatalf("Closed Won stage = %#v, %v", won, ok)
	}
	lost, ok := findRecordByStringField(stageState.Records, "MasterLabel", "Closed Lost")
	if !ok || lost.Fields["IsWon"].Boolean || !lost.Fields["IsClosed"].Boolean {
		t.Fatalf("Closed Lost stage = %#v, %v", lost, ok)
	}
	open, ok := findRecordByStringField(stageState.Records, "MasterLabel", "Prospecting")
	if !ok || open.Fields["IsWon"].Boolean || open.Fields["IsClosed"].Boolean {
		t.Fatalf("Prospecting stage = %#v, %v", open, ok)
	}
}

func TestEnsureDeterministicPlatformDataHonorsConfiguredOrgID(t *testing.T) {
	org := NewOrgState()
	org.OrgID = "00D000000000000"
	EnsureDeterministicPlatformData(&org)
	if _, ok := org.Objects["Organization"].Records[ID(org.OrgID)]; !ok {
		t.Fatalf("missing configured organization record: %#v", org.Objects["Organization"].Records)
	}
	if _, ok := org.Objects["Organization"].Records["00D000000000mH2"]; ok {
		t.Fatalf("default organization record should not be added when org ID is configured")
	}
}

func TestEnsureDeterministicPlatformDataSkipsUsedRecordTypeIDs(t *testing.T) {
	org := NewOrgState()
	org.Objects["RecordType"] = ObjectState{
		Definition: ObjectDefinition{APIName: "RecordType", KeyPrefix: "012", Fields: map[string]Field{}},
		Records: map[ID]Record{
			"012000000000001": {ID: "012000000000001", Object: "RecordType", Fields: map[string]Value{"SobjectType": StringValue("Contact")}},
		},
	}
	org.Objects["Account"] = ObjectState{
		Definition: ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]Field{"Name": {APIName: "Name", Type: FieldString}}, RecordTypes: []RecordTypeInfo{{DeveloperName: "Business", Name: "Business", Active: true}}},
		Records:    make(map[ID]Record),
	}
	EnsureDeterministicPlatformData(&org)
	info := org.Objects["Account"].Definition.RecordTypes[0]
	if info.ID == "012000000000001" || info.ID == "" {
		t.Fatalf("record type id = %q", info.ID)
	}
	record := org.Objects["RecordType"].Records[info.ID]
	if record.Fields["SobjectType"].String != "Account" {
		t.Fatalf("record type record = %#v", record)
	}
	if record.Fields["IsPersonType"].Kind != ValueBoolean || record.Fields["IsPersonType"].Boolean {
		t.Fatalf("account business record type person flag = %#v", record)
	}
}

func TestEnsureDeterministicPlatformDataSeedsCustomObjectRecordTypes(t *testing.T) {
	org := NewOrgState()
	org.Objects["Batch__c"] = ObjectState{
		Definition: ObjectDefinition{
			APIName:   "Batch__c",
			KeyPrefix: "a00",
			Fields:    map[string]Field{"Name": {APIName: "Name", Type: FieldString}},
			RecordTypes: []RecordTypeInfo{
				{DeveloperName: "Scheduled", Name: "Scheduled Batch", Active: true, Available: true, Default: true},
				{DeveloperName: "Ad_Hoc", Active: true, Available: true},
			},
		},
		Records: make(map[ID]Record),
	}
	EnsureDeterministicPlatformData(&org)

	recordTypes := org.Objects["Batch__c"].Definition.RecordTypes
	if len(recordTypes) != 2 {
		t.Fatalf("Batch__c record types = %#v", recordTypes)
	}
	if recordTypes[0].ID == "" || recordTypes[0].Name != "Scheduled Batch" {
		t.Fatalf("first record type = %#v", recordTypes[0])
	}
	if recordTypes[1].ID == "" || recordTypes[1].Name != "Ad_Hoc" {
		t.Fatalf("second record type = %#v", recordTypes[1])
	}
	recordTypeRecords := org.Objects["RecordType"].Records
	first := recordTypeRecords[recordTypes[0].ID]
	if first.Fields["SobjectType"].String != "Batch__c" || first.Fields["Name"].String != "Scheduled Batch" || !first.Fields["IsActive"].Boolean {
		t.Fatalf("first RecordType seed = %#v", first)
	}
	second := recordTypeRecords[recordTypes[1].ID]
	if second.Fields["SobjectType"].String != "Batch__c" || second.Fields["Name"].String != "Ad_Hoc" {
		t.Fatalf("second RecordType seed = %#v", second)
	}
}

func TestEnsureDeterministicPlatformDataSeparatesDuplicateRecordTypeIDsOnSameObject(t *testing.T) {
	org := NewOrgState()
	org.Objects["Batch__c"] = ObjectState{
		Definition: ObjectDefinition{
			APIName:   "Batch__c",
			KeyPrefix: "a00",
			Fields:    map[string]Field{"Name": {APIName: "Name", Type: FieldString}},
			RecordTypes: []RecordTypeInfo{
				{ID: "012000000000003", DeveloperName: "Automatic", Name: "Automatic", Active: true, Available: true},
				{ID: "012000000000003", DeveloperName: "Manual", Name: "Manual", Active: true, Available: true},
			},
		},
		Records: make(map[ID]Record),
	}
	EnsureDeterministicPlatformData(&org)

	recordTypes := org.Objects["Batch__c"].Definition.RecordTypes
	if recordTypes[0].ID == "" || recordTypes[1].ID == "" || recordTypes[0].ID == recordTypes[1].ID {
		t.Fatalf("record type ids = %#v", recordTypes)
	}
	recordTypeRecords := org.Objects["RecordType"].Records
	for _, info := range recordTypes {
		record := recordTypeRecords[info.ID]
		if record.Fields["SobjectType"].String != "Batch__c" || record.Fields["DeveloperName"].String != info.DeveloperName || record.Fields["Name"].String != info.Name {
			t.Fatalf("record type record for %s = %#v", info.DeveloperName, record)
		}
	}
}

func TestEnsureDeterministicPlatformDataSeedsAccountPersonTypeRecordTypes(t *testing.T) {
	org := NewOrgState()
	org.Objects["Account"] = ObjectState{
		Definition: ObjectDefinition{
			APIName:   "Account",
			KeyPrefix: "001",
			Fields:    map[string]Field{"Name": {APIName: "Name", Type: FieldString}},
			RecordTypes: []RecordTypeInfo{
				{DeveloperName: "Organization", Name: "Organization", Active: true, Available: true},
				{DeveloperName: "Individual", Name: "Individual", Active: true, Available: true, PersonAccount: true},
			},
		},
		Records: make(map[ID]Record),
	}
	EnsureDeterministicPlatformData(&org)

	for _, info := range org.Objects["Account"].Definition.RecordTypes {
		record := org.Objects["RecordType"].Records[info.ID]
		if info.DeveloperName == "Individual" && !record.Fields["IsPersonType"].Boolean {
			t.Fatalf("individual record type = %#v", record)
		}
		if info.DeveloperName == "Individual" && !info.Default {
			t.Fatalf("individual record type should be the default person account type: %#v", info)
		}
		if info.DeveloperName == "Organization" && record.Fields["IsPersonType"].Boolean {
			t.Fatalf("organization record type = %#v", record)
		}
	}
}

func TestEnsureDeterministicPlatformDataAdvancesRecordTypeSequenceToMaxID(t *testing.T) {
	org := NewOrgState()
	org.Objects["RecordType"] = ObjectState{
		Definition: ObjectDefinition{APIName: "RecordType", KeyPrefix: "012", Fields: map[string]Field{}},
		Records: map[ID]Record{
			"012000000000010": {ID: "012000000000010", Object: "RecordType", Fields: map[string]Value{"SobjectType": StringValue("Contact")}},
		},
	}
	org.Objects["Account"] = ObjectState{
		Definition: ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]Field{"Name": {APIName: "Name", Type: FieldString}}},
		Records:    make(map[ID]Record),
	}
	EnsureDeterministicPlatformData(&org)
	if got := org.IDSequences["RecordType"]; got < 36 {
		t.Fatalf("RecordType sequence = %d, want at least 36", got)
	}
	generator := NewIDGenerator(prefixesForOrg(org))
	generator.Sequences = copySequences(org.IDSequences)
	next, err := generator.Next("RecordType")
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := org.Objects["RecordType"].Records[next]; exists {
		t.Fatalf("next RecordType ID %s collides with existing records", next)
	}
}

func containsStringFold(values []string, want string) bool {
	for _, value := range values {
		if strings.EqualFold(value, want) {
			return true
		}
	}
	return false
}

func findRecordByStringField(records map[ID]Record, fieldName, want string) (Record, bool) {
	for _, record := range records {
		if value, ok := record.Fields[fieldName]; ok && strings.EqualFold(value.String, want) {
			return record, true
		}
	}
	return Record{}, false
}

func TestNormalizeOrgDomainURL(t *testing.T) {
	valid := []struct {
		raw  string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"https://org.example.test", "https://org.example.test"},
		{"  HTTPS://org.example.test/  ", "https://org.example.test"},
		{"http://127.0.0.1:8080/", "http://127.0.0.1:8080"},
		{"https://[::1]:8443/", "https://[::1]:8443"},
	}
	for _, tc := range valid {
		t.Run("valid/"+tc.raw, func(t *testing.T) {
			got, err := NormalizeOrgDomainURL(tc.raw)
			if err != nil || got != tc.want {
				t.Fatalf("NormalizeOrgDomainURL(%q) = %q, %v; want %q, nil", tc.raw, got, err, tc.want)
			}
		})
	}
	for _, raw := range []string{
		"/relative", "https:", "https:///missing-host", "ftp://org.example.test",
		"https://user:secret@org.example.test", "https://org.example.test/path",
		"https://org.example.test//", "https://org.example.test/%2f",
		"https://org.example.test/%2e", "https://org.example.test?x=1",
		"https://org.example.test?", "https://org.example.test#anchor",
		"https://org.example.test#", "https://org.example.test:",
		"https://org.example.test:65536",
	} {
		t.Run("invalid/"+raw, func(t *testing.T) {
			if got, err := NormalizeOrgDomainURL(raw); err == nil || got != "" {
				t.Fatalf("NormalizeOrgDomainURL(%q) = %q, %v; want empty value and error", raw, got, err)
			}
		})
	}
}

func TestFixtureOrgDomainURLRoundTripAndPrecedence(t *testing.T) {
	org := NewOrgState()
	org.DomainURL = "https://stored.example.test"
	fixture, err := ReadFixture(strings.NewReader(`{"org":{"domainUrl":" https://fixture.example.test/ "}}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	if org.DomainURL != "https://fixture.example.test" {
		t.Fatalf("fixture origin = %q", org.DomainURL)
	}
	var encoded strings.Builder
	if err := WriteFixture(&encoded, FixtureFromOrg(org)); err != nil {
		t.Fatal(err)
	}
	roundTrip, err := ReadFixture(strings.NewReader(encoded.String()))
	if err != nil {
		t.Fatal(err)
	}
	if roundTrip.Org.DomainURL != org.DomainURL {
		t.Fatalf("round-trip origin = %q, want %q", roundTrip.Org.DomainURL, org.DomainURL)
	}
	if err := ApplyFixture(&org, Fixture{Org: FixtureOrg{DomainURL: "  "}}); err != nil {
		t.Fatal(err)
	}
	if org.DomainURL != "https://fixture.example.test" {
		t.Fatalf("empty fixture cleared origin: %q", org.DomainURL)
	}
	unset := NewOrgState()
	if err := ApplyFixture(&unset, NewFixture()); err != nil {
		t.Fatal(err)
	}
	if unset.DomainURL != "" {
		t.Fatalf("unset fixture materialized a default: %q", unset.DomainURL)
	}
}

func TestApplyFixtureRejectsInvalidOrgDomainBeforeMutation(t *testing.T) {
	org := NewOrgState()
	org.OrgID = "original-org"
	org.APIVersion = "65.0"
	org.Namespace = "original"
	org.DomainURL = "https://stored.example.test"
	err := ApplyFixture(&org, Fixture{Org: FixtureOrg{
		OrgID: "replacement-org", APIVersion: "67.0", Namespace: "replacement",
		DomainURL: "https://invalid.example.test/path",
	}})
	if err == nil {
		t.Fatal("ApplyFixture accepted an origin with a path")
	}
	if org.OrgID != "original-org" || org.APIVersion != "65.0" ||
		org.Namespace != "original" || org.DomainURL != "https://stored.example.test" {
		t.Fatalf("invalid fixture mutated org metadata: %#v", org)
	}
}

// Existing/imported identities remain authoritative over deterministic defaults.
func TestEnsureDeterministicPlatformDataPreservesAutomatedProcessProfile(t *testing.T) {
	org := NewOrgState()
	org.IDSequences = map[string]uint64{"Profile": 42}
	org.Objects["User"] = ObjectState{Records: map[ID]Record{
		"005000000000002": {ID: "005000000000002", Object: "User", Fields: map[string]Value{
			"ProfileId": IDValue("00e000000000005"), "UserType": StringValue("AutomatedProcess"),
		}},
	}}
	org.Objects["Profile"] = ObjectState{Records: map[ID]Record{
		"00e000000000009": {ID: "00e000000000009", Object: "Profile", Fields: map[string]Value{
			"Name": StringValue("Imported Profile"), "UserLicenseId": IDValue("100000000000999"),
		}},
	}}
	EnsureDeterministicPlatformData(&org)
	EnsureDeterministicPlatformData(&org)
	if got := org.Objects["User"].Records["005000000000002"].Fields["ProfileId"].ID; got != "00e000000000005" {
		t.Fatalf("existing automated process profile binding overwritten: %s", got)
	}
	if _, seeded := org.Objects["User"].Records[defaultAutomatedProcessUserID]; seeded {
		t.Fatal("reseeding created a second automated process user")
	}
	if got := org.IDSequences["Profile"]; got != 42 {
		t.Fatalf("imported profile sequence overwritten: %d", got)
	}
	profile := org.Objects["Profile"].Records["00e000000000009"]
	if profile.Fields["Name"].String != "Imported Profile" || profile.Fields["UserLicenseId"].ID != "100000000000999" {
		t.Fatalf("imported profile fields overwritten: %#v", profile.Fields)
	}
}

func TestRuntimeSnapshotsIsolateSingleEmailSample(t *testing.T) {
	org := NewOrgState()
	org.SingleEmailRemaining = new(0)
	template := NewRuntimeTemplate(org)
	for name, clone := range map[string]func() OrgState{
		"rollback":         func() OrgState { return SnapshotRuntimeOrg(&org) },
		"templateRuntime":  template.CloneRuntimeOrg,
		"templateSnapshot": template.CloneSnapshotOrg,
	} {
		t.Run(name, func(t *testing.T) {
			snapshot := clone()
			if snapshot.SingleEmailRemaining == nil || *snapshot.SingleEmailRemaining != 0 {
				t.Fatal("snapshot lost the SingleEmail sample")
			}
			*snapshot.SingleEmailRemaining = 5
			if *org.SingleEmailRemaining != 0 {
				t.Error("snapshot changed the original SingleEmail sample")
				*org.SingleEmailRemaining = 0
			}
		})
	}
}

func TestFixtureMergePreservesServiceReportLayoutLookups(t *testing.T) {
	const id ID = "0SL00000000000a"
	for _, records := range [][]FixtureRecord{nil, {{ID: "0SL00000000000b"}}} {
		org := NewOrgState()
		EnsureStandardObject(&org, "ServiceReportLayout")
		putSeedRecord(&org, "ServiceReportLayout", Record{ID: id, Object: "ServiceReportLayout"})
		lookups := Fixture{}
		for _, name := range []string{"WorkOrder", "WorkOrderLineItem", "WorkType"} {
			lookups.Objects = append(lookups.Objects, FixtureObject{Name: name, Records: []FixtureRecord{
				{Fields: map[string]Value{"ServiceReportTemplateId": IDValue(id)}},
			}})
		}
		if err := ApplyFixture(&org, lookups); err != nil {
			t.Fatal(err)
		}
		if err := ApplyFixture(&org, Fixture{Objects: []FixtureObject{{Name: "ServiceReportLayout", Records: records}}}); err != nil {
			t.Fatal(err)
		}
		for _, object := range lookups.Objects {
			for _, row := range org.Objects[object.Name].Records {
				target := row.Fields["ServiceReportTemplateId"].ID
				if _, ok := org.Objects["ServiceReportLayout"].Records[target]; !ok || target != id {
					t.Errorf("%s has dangling or modified layout lookup %q", object.Name, target)
				}
			}
		}
	}
}

func TestDeterministicPermissionSetAssignmentIsActive(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)

	id := seededInventoryID("0Pa", 1)
	checkActive := func(t *testing.T) {
		t.Helper()
		assignment := org.Objects["PermissionSetAssignment"].Records[id]
		if active, ok := assignment.GetField("IsActive"); !ok || active.Kind != ValueBoolean || !active.Boolean {
			t.Errorf("seeded IsActive = %v (present=%t), want true", active, ok)
		}
	}
	t.Run("new", checkActive)
	t.Run("existing_seed", func(t *testing.T) {
		delete(org.Objects["PermissionSetAssignment"].Records[id].Fields, "IsActive")
		EnsureDeterministicPlatformData(&org)
		checkActive(t)
	})
}
