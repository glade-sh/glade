package gladecli

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Reopening an older database must restore the same guest setup links as
// a fresh deployment, without rewriting unrelated saved rows.
func TestSavedSiteGuestSetup(t *testing.T) {
	for _, fault := range []string{"wrong profile", "missing profile", "wrong license", "wrong set license", "old assignment"} {
		t.Run(fault, func(t *testing.T) {
			root := t.TempDir()
			writeSiteActivityProject(t, root, ".site-meta.xml")(true)
			store, org := openSiteDB(t, root)
			guestID, guest := checkSiteGuestLink(t, org)
			profileID := guest.Fields["ProfileId"].ID
			setID := checkPersistedSiteGuestInventory(t, org, profileID, guestID)
			admin := org.Objects["User"].Records[storage.DefaultUserID].Fields["ProfileId"].ID
			other := org.Objects["Profile"].Records[admin]
			if other.Fields["UserLicenseId"].ID == "" {
				t.Fatal("missing control profile license")
			}
			edit := func(name string, id storage.ID, field string, value storage.Value) {
				object, _ := storage.EnsureMutableObjectRecords(&org, name)
				record := object.Records[id].Clone()
				record.Fields[field] = value
				object.PutRecord(id, record)
				org.Objects[name] = *object
			}
			edit("User", guestID, "Alias", storage.StringValue("edited"))
			edit("User", guestID, "IsActive", storage.BooleanValue(false))
			switch fault {
			case "wrong profile":
				edit("User", guestID, "ProfileId", storage.IDValue(admin))
			case "missing profile":
				edit("User", guestID, "ProfileId", storage.NullValue())
			case "wrong license":
				edit("Profile", profileID, "UserLicenseId", other.Fields["UserLicenseId"])
			case "wrong set license":
				edit("PermissionSet", setID, "LicenseId", other.Fields["UserLicenseId"])
			case "old assignment":
				for id, row := range org.Objects["PermissionSetAssignment"].Records {
					if storage.IDsEqual(row.Fields["AssigneeId"].ID, storage.DefaultUserID) &&
						org.Objects["PermissionSet"].Records[row.Fields["PermissionSetId"].ID].Fields["IsOwnedByProfile"].Boolean {
						edit("PermissionSetAssignment", id, "AssigneeId", storage.IDValue(guestID))
						break
					}
				}
			}
			checkSiteDBError(t, store.Save(org))
			before := loadSiteDB(t, store)
			checkSiteDBError(t, store.Close())
			writeSecondProjectSite(t, root)
			for range 2 {
				store, refreshed := openSiteDB(t, root)
				for _, saved := range []storage.OrgState{refreshed, loadSiteDB(t, store)} {
					id, got := checkSiteGuestLink(t, saved)
					if !storage.IDsEqual(id, guestID) || got.Fields["Alias"].String != "edited" || got.Fields["IsActive"].Boolean {
						t.Fatal("changed the saved guest or its independent edits")
					}
					if !reflect.DeepEqual(before.Objects["Profile"].Records[admin], saved.Objects["Profile"].Records[admin]) {
						t.Fatal("modified a non-guest profile")
					}
					profile := got.Fields["ProfileId"].ID
					set := checkPersistedSiteGuestInventory(t, saved, profile, id)
					license := saved.Objects["Profile"].Records[profile].Fields["UserLicenseId"].ID
					if !storage.IDsEqual(saved.Objects["PermissionSet"].Records[set].Fields["LicenseId"].ID, license) {
						t.Error("profile-owned permission set has the wrong license")
					}
					siteQueryRows(t, saved, "SELECT Id FROM PermissionSetAssignment WHERE AssigneeId = '"+string(id)+"' AND PermissionSet.IsOwnedByProfile = true AND PermissionSetGroupId = null", 1)
				}
				checkSiteDBError(t, store.Close())
			}
		})
	}
}

// A saved Site can point at the first Site's guest after an older deploy.
// Changing the second Site must not change the first guest's activity.
func TestSavedSiteGuestSharedLink(t *testing.T) {
	root := t.TempDir()
	writeSiteActivityProject(t, root, ".site-meta.xml")(true)
	secondPath := filepath.Join(root, "force-app/main/default/sites/SecondSite.site-meta.xml")
	writeSecond := func(active string) {
		writeTestFile(t, secondPath, "<CustomSite><active>"+active+"</active><masterLabel>Synthetic Site</masterLabel><siteType>Visualforce</siteType></CustomSite>")
	}
	writeSecond("true")
	store, org := openSiteDB(t, root)
	first, _ := checkSiteGuestLink(t, org)
	sites, _ := storage.EnsureMutableObjectRecords(&org, "Site")
	var second storage.ID
	for id, row := range sites.Records {
		if row.Fields["Name"].String == "SecondSite" {
			second = row.Fields["GuestUserId"].ID
			row = row.Clone()
			row.Fields["GuestUserId"] = storage.IDValue(first)
			sites.PutRecord(id, row)
		}
	}
	if second == "" || storage.IDsEqual(first, second) {
		t.Fatal("expected distinct initial guests")
	}
	org.Objects["Site"] = *sites
	checkSiteDBError(t, store.Save(org))
	checkSiteDBError(t, store.Close())
	writeSecond("false")
	for range 2 {
		store, reopened := openSiteDB(t, root)
		for _, saved := range []storage.OrgState{reopened, loadSiteDB(t, store)} {
			for name, want := range map[string]storage.ID{"SyntheticSite": first, "SecondSite": second} {
				site := queryOneSiteDBRow(t, saved, "SELECT GuestUserId, IsActive FROM Site WHERE Name = '"+name+"'")
				if !storage.IDsEqual(site.Fields["GuestUserId"].ID, want) || site.Fields["IsActive"].Boolean != saved.Objects["User"].Records[want].Fields["IsActive"].Boolean {
					t.Errorf("%s did not retain its own guest and activity", name)
				}
			}
		}
		checkSiteDBError(t, store.Close())
	}
}

// Reopening never gives back access that was taken away.
func TestSavedSiteGuestDeletedFieldGrant(t *testing.T) {
	root := t.TempDir()
	writeSiteActivityProject(t, root, ".site-meta.xml")(true)
	store, org := openSiteDB(t, root)
	guestID, guest := checkSiteGuestLink(t, org)
	setID := checkPersistedSiteGuestInventory(t, org, guest.Fields["ProfileId"].ID, guestID)
	grants := func(org storage.OrgState) (ids []storage.ID) {
		for id, row := range org.Objects["FieldPermissions"].Records {
			if !row.System.IsDeleted && storage.IDsEqual(row.Fields["ParentId"].ID, setID) {
				ids = append(ids, id)
			}
		}
		return ids
	}
	all := grants(org)
	if len(all) == 0 {
		t.Fatal("no field grants")
	}
	fields, _ := storage.EnsureMutableObjectRecords(&org, "FieldPermissions")
	fields.DeleteRecord(all[0])
	org.Objects["FieldPermissions"] = *fields
	checkSiteDBError(t, store.Save(org))
	checkSiteDBError(t, store.Close())
	for range 2 {
		store, opened := openSiteDB(t, root)
		saved := loadSiteDB(t, store)
		checkSiteDBError(t, store.Close())
		for _, state := range []storage.OrgState{opened, saved} {
			if got := len(grants(state)); got != len(all)-1 {
				t.Errorf("%d field grants, want %d", got, len(all)-1)
			}
		}
	}
}
