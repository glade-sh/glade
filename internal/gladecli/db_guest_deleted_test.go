package gladecli

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A deleted Site neither owns a live Site's guest nor reserves its login
// when the project Site is added to a saved database.
func TestSavedSiteGuestBesideDeletedSite(t *testing.T) {
	for _, scenario := range []string{"linked", "added"} {
		t.Run(scenario, func(t *testing.T) {
			root := t.TempDir()
			writeSiteActivityProject(t, root, ".site-meta.xml")(true)
			store, org := openSiteDB(t, root)
			guestID, _ := checkSiteGuestLink(t, org)
			live := queryOneSiteDBRow(t, org, "SELECT Id FROM Site WHERE Name = 'SyntheticSite'")
			sites, _ := storage.EnsureMutableObjectRecords(&org, "Site")
			deleted := sites.Records[live.ID].Clone()
			if scenario == "linked" {
				gen := storage.NewRuntimeIDGeneratorForOrg(&org)
				id, err := gen.NextUnoccupied("Site", sites.Records)
				checkSiteDBError(t, err)
				deleted.ID = id
			}
			deleted.Fields["Name"] = storage.StringValue("RetiredSite")
			deleted.Fields["IsActive"] = storage.BooleanValue(false)
			deleted.System.IsDeleted = true
			sites.PutRecord(deleted.ID, deleted)
			org.Objects["Site"] = *sites
			checkSiteDBError(t, store.Save(org))
			checkSiteDBError(t, store.Close())
			for range 2 {
				store, opened := openSiteDB(t, root)
				saved := loadSiteDB(t, store)
				checkSiteDBError(t, store.Close())
				for _, state := range []storage.OrgState{opened, saved} {
					if id, _ := checkSiteGuestLink(t, state); !storage.IDsEqual(id, guestID) {
						t.Fatal("replaced the live guest")
					}
					if old := state.Objects["Site"].Records[deleted.ID]; !old.System.IsDeleted || !storage.IDsEqual(old.Fields["GuestUserId"].ID, guestID) {
						t.Fatal("changed the deleted Site's history")
					}
					if len(state.Objects["User"].Records) != len(org.Objects["User"].Records) {
						t.Fatal("created an extra guest")
					}
				}
			}
		})
	}
}

// Only live rows can satisfy the guest's direct profile assignment.
// Reopening must preserve both the live ID and any soft-deleted history.
func TestSavedSiteGuestDeletedAssignment(t *testing.T) {
	const object = "PermissionSetAssignment"
	for _, scenario := range []string{"deleted first", "deleted last", "only deleted", "repair with deleted first", "two live"} {
		t.Run(scenario, func(t *testing.T) {
			root := t.TempDir()
			writeSiteActivityProject(t, root, ".site-meta.xml")(true)
			store, org := openSiteDB(t, root)
			guestID, guest := checkSiteGuestLink(t, org)
			setID := checkPersistedSiteGuestInventory(t, org, guest.Fields["ProfileId"].ID, guestID)
			query := "SELECT Id FROM PermissionSetAssignment WHERE AssigneeId = '" + string(guestID) +
				"' AND PermissionSetId = '" + string(setID) + "' AND PermissionSetGroupId = null"
			first := siteQueryRows(t, org, query, 1)[0].ID
			rows, _ := storage.EnsureMutableObjectRecords(&org, object)
			row := rows.Records[first].Clone()
			gen := storage.NewRuntimeIDGeneratorForOrg(&org)
			last, err := gen.NextUnoccupied(object, rows.Records)
			checkSiteDBError(t, err)
			if last <= first {
				t.Fatal("second assignment must sort after the first")
			}
			live, deleted := last, first
			switch scenario {
			case "deleted last":
				live, deleted = first, last
			case "only deleted":
				live = ""
			case "two live":
				live, deleted = first, ""
			case "repair with deleted first":
				sets, _ := storage.EnsureMutableObjectRecords(&org, "PermissionSet")
				set := sets.Records[setID].Clone()
				delete(set.Fields, "LicenseId")
				sets.PutRecord(setID, set)
				org.Objects["PermissionSet"] = *sets
			}
			row.System.IsDeleted = first == deleted
			rows.PutRecord(first, row)
			if scenario != "only deleted" {
				copy := row.Clone()
				copy.ID = last
				copy.System.IsDeleted = last == deleted
				rows.PutRecord(last, copy)
			}
			org.Objects[object] = *rows
			checkSiteDBError(t, store.Save(org))
			checkSiteDBError(t, store.Close())
			for range 2 {
				store, opened := openSiteDB(t, root)
				saved := loadSiteDB(t, store)
				checkSiteDBError(t, store.Close())
				for _, state := range []storage.OrgState{opened, saved} {
					got := siteQueryRows(t, state, query, 1)[0].ID
					if live == "" {
						live = got
					}
					if !storage.IDsEqual(got, live) || storage.IDsEqual(got, deleted) {
						t.Error("changed the live assignment ID or reused a deleted ID")
					}
					if deleted != "" && !state.Objects[object].Records[deleted].System.IsDeleted {
						t.Error("lost the soft-deleted assignment")
					}
				}
			}
		})
	}
}

// A soft-deleted setup row occupies its ID but no longer fills its role.
func TestSavedSiteGuestDeletedSetup(t *testing.T) {
	for _, object := range []string{"Profile", "UserLicense", "PermissionSet", "FieldPermissions", "ObjectPermissions"} {
		t.Run(object, func(t *testing.T) {
			root := t.TempDir()
			writeSiteActivityProject(t, root, ".site-meta.xml")(true)
			writeTestFile(t, filepath.Join(root, "force-app/main/default/profiles/Synthetic Site Profile.profile-meta.xml"), `<Profile>
				<userLicense>Guest User License</userLicense>
				<objectPermissions><object>Contact</object><allowRead>true</allowRead></objectPermissions>
				<fieldPermissions><field>Contact.Email</field><readable>true</readable><editable>false</editable></fieldPermissions>
			</Profile>`)
			store, org := openSiteDB(t, root)
			guestID, guest := checkSiteGuestLink(t, org)
			profileID := guest.Fields["ProfileId"].ID
			setID := checkPersistedSiteGuestInventory(t, org, profileID, guestID)
			grant := func(state storage.OrgState, kind string, parent storage.ID) storage.Record {
				t.Helper()
				where := " WHERE ParentId = '" + string(parent) + "' AND SobjectType = 'Contact'"
				if kind == "FieldPermissions" {
					where += " AND Field = 'Contact.Email'"
				}
				got := siteQueryRows(t, state, "SELECT Id, PermissionsRead, PermissionsEdit FROM "+kind+where, 1)[0]
				if !got.Fields["PermissionsRead"].Boolean || got.Fields["PermissionsEdit"].Boolean {
					t.Fatal("expected the declared read-only grant")
				}
				return got
			}
			id := map[string]storage.ID{
				"Profile": profileID, "UserLicense": org.Objects["Profile"].Records[profileID].Fields["UserLicenseId"].ID,
				"PermissionSet": setID, "FieldPermissions": grant(org, "FieldPermissions", setID).ID,
				"ObjectPermissions": grant(org, "ObjectPermissions", setID).ID,
			}[object]
			rows, _ := storage.EnsureMutableObjectRecords(&org, object)
			row := rows.Records[id].Clone()
			row.System.IsDeleted = true
			rows.PutRecord(id, row)
			org.Objects[object] = *rows
			checkSiteDBError(t, store.Save(org))
			checkSiteDBError(t, store.Close())
			for range 2 {
				store, opened := openSiteDB(t, root)
				saved := loadSiteDB(t, store)
				checkSiteDBError(t, store.Close())
				for _, state := range []storage.OrgState{opened, saved} {
					if !state.Objects[object].Records[id].System.IsDeleted {
						t.Error("lost the soft-deleted row")
					}
					if object == "FieldPermissions" || object == "ObjectPermissions" {
						if !storage.IDsEqual(siteQueryRows(t, state, "SELECT GuestUserId FROM Site WHERE Name = 'SyntheticSite'", 1)[0].Fields["GuestUserId"].ID, guestID) {
							t.Fatal("replaced the guest")
						}
						// A deleted grant of an assigned set stays deleted.
						where := "' AND SobjectType = 'Contact'"
						if object == "FieldPermissions" {
							where += " AND Field = 'Contact.Email'"
						}
						siteQueryRows(t, state, "SELECT Id FROM "+object+" WHERE ParentId = '"+string(setID)+where, 0)
					} else {
						got, user := checkSiteGuestLink(t, state)
						if !storage.IDsEqual(got, guestID) {
							t.Fatal("replaced the guest")
						}
						parent := checkPersistedSiteGuestInventory(t, state, user.Fields["ProfileId"].ID, guestID)
						grant(state, "FieldPermissions", parent)
						grant(state, "ObjectPermissions", parent)
					}
					siteQueryRows(t, state, "SELECT Id FROM PermissionSetAssignment WHERE AssigneeId = '"+string(guestID)+"' AND PermissionSetGroupId = null", 1)
				}
			}
		})
	}
}
