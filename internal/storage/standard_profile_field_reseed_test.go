package storage

import "testing"

// removeProfileFieldRows deletes every row of the profile's profile-owned set
// for the given fields and returns how many it removed.
func removeProfileFieldRows(t *testing.T, org *OrgState, profileName string, fields ...string) int {
	t.Helper()
	removed := 0
	state, _ := EnsureMutableObjectRecords(org, "FieldPermissions")
	for _, field := range fields {
		_, rows := profileOwnedSetFieldRows(t, *org, profileName, field)
		for _, id := range rows {
			state.DeleteRecord(id)
			removed++
		}
	}
	org.Objects["FieldPermissions"] = *state
	return removed
}

// NATIVE standard-user-unreadable-field-reseed internal/apextest/testdata/conformance/standard_user_unreadable_field_reseed/org.tsv:2 anonymous 50.0
// A deployed Standard User profile that makes Account.Phone and Lead.Title
// neither readable nor editable removes their rows. Seeding again keeps them
// removed while the set still holds other seeded rows of Account and Lead.
func TestStandardProfileFieldReseedKeepsRemovedStandardUserRow(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	if n := removeProfileFieldRows(t, &org, "Standard User", "Account.Phone", "Lead.Title"); n != 2 {
		t.Fatalf("removed Standard User rows = %d; want 2", n)
	}
	EnsureDeterministicPlatformData(&org)
	for _, field := range []string{"Account.Phone", "Lead.Title"} {
		if _, rows := profileOwnedSetFieldRows(t, org, "Standard User", field); len(rows) != 0 {
			t.Errorf("reseed put back Standard User %s rows %v", field, rows)
		}
	}
	for _, field := range []string{"Account.Fax", "Lead.Email", "Case.Subject"} {
		if _, rows := profileOwnedSetFieldRows(t, org, "Standard User", field); len(rows) != 1 {
			t.Errorf("Standard User %s rows = %d; want 1", field, len(rows))
		}
	}
}

// NATIVE standard-profile-field-reseed-edges internal/apextest/testdata/conformance/standard_profile_field_reseed_edges/org.tsv:5 istest 50.0
// A deployed Standard User profile that makes every seeded Product2 field
// neither readable nor editable removes them all. Seeding again keeps them
// removed, whatever other rows of the object remain.
func TestStandardProfileFieldReseedKeepsRemovedRows(t *testing.T) {
	t.Run("standard user object emptied", func(t *testing.T) {
		org := NewOrgState()
		EnsureDeterministicPlatformData(&org)
		var productFields []string
		for _, row := range loadStandardProfileFieldPermissions() {
			if row.Profile == "Standard User" && row.Object == "Product2" {
				productFields = append(productFields, row.Field)
			}
		}
		if len(productFields) != 8 {
			t.Fatalf("Standard User Product2 seed rows = %d; want 8", len(productFields))
		}
		if n := removeProfileFieldRows(t, &org, "Standard User", productFields...); n != len(productFields) {
			t.Fatalf("removed Standard User Product2 rows = %d; want %d", n, len(productFields))
		}
		EnsureDeterministicPlatformData(&org)
		for _, field := range productFields {
			if _, rows := profileOwnedSetFieldRows(t, org, "Standard User", field); len(rows) != 0 {
				t.Errorf("reseed put back Standard User %s rows %v", field, rows)
			}
		}
		if !StandardProfileSeededFieldRowRemoved(&org, "Standard User", "product2", "family") {
			t.Error("Standard User Product2.Family not reported removed")
		}
		if StandardProfileSeededFieldRowRemoved(&org, "System Administrator", "Product2", "Family") {
			t.Error("System Administrator Product2.Family reported removed")
		}
	})
}

// MERGE-BASE PIN, no native row: a removed System Administrator row is seeded
// again. A deployed Admin entry keeps its row (NATIVE
// standard-profile-admin-field-row-owner
// internal/apextest/testdata/conformance/standard_profile_admin_field_row_owner/org.tsv:2
// anonymous 50.0), so only a delete removes one, and no capture reseeds after
// that.
func TestStandardProfileFieldReseedRestoresAdministratorRow(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	if n := removeProfileFieldRows(t, &org, "System Administrator", "Contact.Title"); n != 1 {
		t.Fatalf("removed System Administrator rows = %d; want 1", n)
	}
	EnsureDeterministicPlatformData(&org)
	if _, rows := profileOwnedSetFieldRows(t, org, "System Administrator", "Contact.Title"); len(rows) != 1 {
		t.Fatalf("System Administrator Contact.Title rows after reseed = %d; want 1", len(rows))
	}
}

// A recorded deployed profile denial is reported for its profile and field
// only, case-insensitively, once, and it survives seeding again.
func TestDeployedProfileFieldDenialRecord(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	if DeployedProfileFieldDenied(&org, "System Administrator", "Contact", "Title") {
		t.Fatal("denial reported before it was recorded")
	}
	RecordDeployedProfileFieldDenial(&org, "System Administrator", "Contact", "Title")
	RecordDeployedProfileFieldDenial(&org, "System Administrator", "contact", "title")
	EnsureDeterministicPlatformData(&org)
	if !DeployedProfileFieldDenied(&org, "system administrator", "CONTACT", "Title") {
		t.Fatal("recorded denial not reported after reseed")
	}
	if got := org.Objects["FieldPermissions"].Definition.Metadata[deployedProfileFieldDenials]; got != "system administrator|contact.title" {
		t.Fatalf("recorded denials = %q", got)
	}
	for _, other := range [][3]string{{"Standard User", "Contact", "Title"}, {"System Administrator", "Contact", "Fax"}, {"System Administrator", "Lead", "Title"}} {
		if DeployedProfileFieldDenied(&org, other[0], other[1], other[2]) {
			t.Errorf("denial reported for %v", other)
		}
	}
	if _, rows := profileOwnedSetFieldRows(t, org, "System Administrator", "Contact.Title"); len(rows) != 1 {
		t.Fatalf("System Administrator Contact.Title rows = %d; want 1", len(rows))
	}
}

// MERGE-BASE PIN, no native row: an org that holds none of a profile's seed
// rows gets every one of them again, and a field the seed does not list is
// never reported removed.
func TestStandardProfileFieldReseedRestoresUnseededProfile(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	var all []string
	for _, row := range loadStandardProfileFieldPermissions() {
		if row.Profile == "Standard User" {
			all = append(all, row.Field)
		}
	}
	if n := removeProfileFieldRows(t, &org, "Standard User", all...); n != len(all) {
		t.Fatalf("removed Standard User rows = %d; want %d", n, len(all))
	}
	if StandardProfileSeededFieldRowRemoved(&org, "Standard User", "Account", "Phone") {
		t.Fatal("Standard User Account.Phone reported removed with no seed row left")
	}
	EnsureDeterministicPlatformData(&org)
	for _, field := range all {
		if _, rows := profileOwnedSetFieldRows(t, org, "Standard User", field); len(rows) != 1 {
			t.Errorf("Standard User %s rows after reseed = %d; want 1", field, len(rows))
		}
	}
	if StandardProfileSeededFieldRowRemoved(&org, "Standard User", "Product2", "Name") {
		t.Error("unseeded Product2.Name reported removed")
	}
}
