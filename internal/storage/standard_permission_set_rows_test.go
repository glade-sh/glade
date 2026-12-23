package storage

import (
	"strings"
	"testing"
)

func standardPermissionSetRowCounts(org OrgState) (objects, fields int) {
	for _, record := range org.Objects["ObjectPermissions"].Records {
		object, _ := record.GetField("SobjectType")
		if object.String == "Account" || object.String == "Contact" {
			objects++
		}
	}
	for _, record := range org.Objects["FieldPermissions"].Records {
		object, _ := record.GetField("SobjectType")
		if object.String == "Account" || object.String == "Contact" {
			fields++
		}
	}
	return objects, fields
}

// NATIVE standard-permission-set-rows internal/apextest/testdata/conformance/standard_permission_set_rows/org.tsv:2 anonymous 50.0
// NATIVE standard-permission-set-rows internal/apextest/testdata/conformance/standard_permission_set_rows/org.tsv:5 anonymous 68.0
// Through API 62.0 the org lists 121 Account and Contact ObjectPermissions
// rows (OPTOTAL) and 1749 FieldPermissions rows (FPTOTAL), every one with a
// permission set parent. From API 63.0 the org lists 82 more object rows whose parent is
// a permission set license or a user license (OPTOTAL 203). The seed holds
// them at every version; SOQL hides them below 63.0. Seeding a second time
// adds no row.
func TestStandardPermissionSetRowsSeedTotals(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	objects, fields := standardPermissionSetRowCounts(org)
	if objects != 121+82 || fields != 1749 {
		t.Fatalf("seeded Account/Contact rows = %d objects, %d fields; want 203 and 1749", objects, fields)
	}
	sets := org.Objects["PermissionSet"].Records
	licenseParents := 0
	for _, name := range []string{"ObjectPermissions", "FieldPermissions"} {
		for id, record := range org.Objects[name].Records {
			object, _ := record.GetField("SobjectType")
			parent, _ := record.GetField("ParentId")
			if object.String != "Account" && object.String != "Contact" {
				continue
			}
			if _, ok := sets[parent.ID]; ok {
				continue
			}
			if name == "ObjectPermissions" && licenseRecordExists(&org, parent.ID) {
				licenseParents++
				continue
			}
			t.Fatalf("%s %s %s has parent %s, which is not a permission set or license", name, id, object.String, parent.ID)
		}
	}
	if licenseParents != 82 {
		t.Fatalf("license-parented object rows = %d; want 82", licenseParents)
	}
	EnsureDeterministicPlatformData(&org)
	if again, againFields := standardPermissionSetRowCounts(org); again != objects || againFields != fields {
		t.Fatalf("reseeded rows = %d objects, %d fields; want %d and %d", again, againFields, objects, fields)
	}
}

// The capture covers only Account and Contact. The legacy Case row whose
// parent is the Marketing User profile has no native row either way, so it
// keeps its merge-base seed.
func TestStandardPermissionSetRowsKeepUncapturedCaseRow(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	record, ok := org.Objects["ObjectPermissions"].Records["110000000000002"]
	if !ok {
		t.Fatal("legacy Case ObjectPermissions row is missing")
	}
	object, _ := record.GetField("SobjectType")
	parent, _ := record.GetField("ParentId")
	if object.String != "Case" || parent.ID != "00e000000000006" {
		t.Fatalf("legacy Case row = %s parent %s; want Case parent 00e000000000006", object.String, parent.ID)
	}
}

// A standard set that already lists a row for the object or field keeps that
// row: seeding adds none beside it.
func TestStandardPermissionSetRowsKeepExistingRows(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	parent, ok := findNamedPermissionSet(&org, "AncCrmIntegrationUser", "force")
	if !ok {
		t.Fatal("standard set AncCrmIntegrationUser is not seeded")
	}
	count := func(org OrgState) (objects, fields int) {
		for _, record := range org.Objects["ObjectPermissions"].Records {
			p, _ := record.GetField("ParentId")
			o, _ := record.GetField("SobjectType")
			if p.ID == parent && o.String == "Account" {
				objects++
			}
		}
		for _, record := range org.Objects["FieldPermissions"].Records {
			p, _ := record.GetField("ParentId")
			f, _ := record.GetField("Field")
			if p.ID == parent && strings.EqualFold(f.String, "Account.Phone") {
				fields++
			}
		}
		return objects, fields
	}
	if objects, fields := count(org); objects != 1 || fields != 1 {
		t.Fatalf("AncCrmIntegrationUser rows = %d Account objects, %d Account.Phone fields; want 1 and 1", objects, fields)
	}
	// Rows an org already holds under other IDs take the place of the seed.
	for _, name := range []string{"ObjectPermissions", "FieldPermissions"} {
		state, _ := EnsureMutableObjectRecords(&org, name)
		var owned []ID
		for id, record := range state.Records {
			if p, _ := record.GetField("ParentId"); p.ID == parent && strings.Contains(string(id), "0j0000G") {
				owned = append(owned, id)
			}
		}
		if len(owned) == 0 {
			t.Fatalf("no seeded %s rows for AncCrmIntegrationUser", name)
		}
		for _, id := range owned {
			moved := state.Records[id].Clone()
			moved.ID = ID(strings.Replace(string(id), "0j0000G", "0j0000H", 1))
			state.DeleteRecord(id)
			state.PutRecord(moved.ID, moved)
		}
		org.Objects[name] = *state
	}
	EnsureDeterministicPlatformData(&org)
	if objects, fields := count(org); objects != 1 || fields != 1 {
		t.Fatalf("reseeded AncCrmIntegrationUser rows = %d Account objects, %d Account.Phone fields; want 1 and 1", objects, fields)
	}
}

func profileOwnedSetFieldRows(t *testing.T, org OrgState, profileName, field string) (parent ID, rows []ID) {
	t.Helper()
	var profileID ID
	for id, record := range org.Objects["Profile"].Records {
		if record.Fields["Name"].String == profileName {
			profileID = id
		}
	}
	for id, record := range org.Objects["PermissionSet"].Records {
		if record.Fields["IsOwnedByProfile"].Boolean && record.Fields["ProfileId"].ID == profileID {
			parent = id
		}
	}
	if profileID == "" || parent == "" {
		t.Fatalf("profile %s has no profile-owned set", profileName)
	}
	for id, record := range org.Objects["FieldPermissions"].Records {
		p, _ := record.GetField("ParentId")
		f, _ := record.GetField("Field")
		if p.ID == parent && strings.EqualFold(f.String, field) {
			rows = append(rows, id)
		}
	}
	return parent, rows
}

// NATIVE deployed-profile-field-permissions internal/apextest/testdata/conformance/deployed_profile_field_permissions/org.tsv:2 anonymous 50.0
// A deployed profile removes the row of a field it makes unreadable
// (Marketing User Contact.Title). Seeding again does not put the row back
// on that profile-owned set, while other sets and fields keep their rows.
func TestStandardPermissionSetRowsReseedKeepsRemovedProfileRow(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	_, rows := profileOwnedSetFieldRows(t, org, "Marketing User", "Contact.Title")
	if len(rows) != 1 {
		t.Fatalf("Marketing User Contact.Title rows = %d; want 1", len(rows))
	}
	state, _ := EnsureMutableObjectRecords(&org, "FieldPermissions")
	state.DeleteRecord(rows[0])
	org.Objects["FieldPermissions"] = *state
	EnsureDeterministicPlatformData(&org)
	if _, rows := profileOwnedSetFieldRows(t, org, "Marketing User", "Contact.Title"); len(rows) != 0 {
		t.Fatalf("reseed put back Marketing User Contact.Title rows %v", rows)
	}
	if _, rows := profileOwnedSetFieldRows(t, org, "Marketing User", "Contact.Email"); len(rows) != 1 {
		t.Fatalf("Marketing User Contact.Email rows = %d; want 1", len(rows))
	}
	if _, fields := standardPermissionSetRowCounts(org); fields != 1748 {
		t.Fatalf("Account/Contact field rows after reseed = %d; want 1748", fields)
	}
}

// Merge base: a standard set's removed row, and a profile-owned set's removed
// row when no other seeded row of that object remains, are seeded again.
// No native row covers either case.
func TestStandardPermissionSetRowsReseedRestoresUncapturedRemovals(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	parent, ok := findNamedPermissionSet(&org, "AncCrmIntegrationUser", "force")
	if !ok {
		t.Fatal("standard set AncCrmIntegrationUser is not seeded")
	}
	state, _ := EnsureMutableObjectRecords(&org, "FieldPermissions")
	removed := 0
	for id, record := range state.Records {
		p, _ := record.GetField("ParentId")
		f, _ := record.GetField("Field")
		if p.ID == parent && strings.EqualFold(f.String, "Account.Phone") {
			state.DeleteRecord(id)
			removed++
		}
	}
	org.Objects["FieldPermissions"] = *state
	if removed != 1 {
		t.Fatalf("removed AncCrmIntegrationUser Account.Phone rows = %d; want 1", removed)
	}
	EnsureDeterministicPlatformData(&org)
	if _, fields := standardPermissionSetRowCounts(org); fields != 1749 {
		t.Fatalf("Account/Contact field rows after reseed = %d; want 1749", fields)
	}
}
