package gladecli

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func openSiteDB(t *testing.T, root string) (*storage.SQLiteStore, storage.OrgState) {
	t.Helper()
	store, org, err := openDBStore(nil, filepath.Join(root, "saved.sqlite"), root)
	checkSiteDBError(t, err)
	return store, org
}

func loadSiteDB(t *testing.T, store *storage.SQLiteStore) storage.OrgState {
	t.Helper()
	org, err := store.Load()
	checkSiteDBError(t, err)
	return org
}

func checkSiteDBError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func writeSecondProjectSite(t *testing.T, root string) {
	t.Helper()
	writeTestFile(t, filepath.Join(root, "force-app/main/default/sites/SecondSite.site-meta.xml"),
		"<CustomSite><active>true</active><masterLabel>Second Site</masterLabel><siteType>Visualforce</siteType></CustomSite>")
}

func TestReopenProjectPreservesSiteGuestRows(t *testing.T) {
	root := t.TempDir()
	writeSiteActivityProject(t, root, ".site-meta.xml")(true)
	store, org := openSiteDB(t, root)
	id, guest := checkSiteGuestLink(t, org)
	users, _ := storage.EnsureMutableObjectRecords(&org, "User")
	guest = guest.Clone()
	guest.Fields["Alias"] = storage.StringValue("edited")
	guest.Fields["IsActive"] = storage.BooleanValue(false)
	users.PutRecord(id, guest)
	org.Objects["User"] = *users
	checkSiteDBError(t, store.Save(org))
	before := loadSiteDB(t, store)
	checkSiteDBError(t, store.Close())
	store, reopened := openSiteDB(t, root)
	defer store.Close()
	after := loadSiteDB(t, store)
	for _, name := range []string{"Site", "User", "Profile", "PermissionSet", "PermissionSetAssignment"} {
		want := before.Objects[name].Records
		if !reflect.DeepEqual(want, reopened.Objects[name].Records) || !reflect.DeepEqual(want, after.Objects[name].Records) {
			t.Errorf("reopen changed saved %s records", name)
		}
	}
}

func TestFreshSiteGuestRetainsDeclaredProfileGrant(t *testing.T) {
	root := t.TempDir()
	deploy := writeSiteActivityProject(t, root, ".site-meta.xml")
	writeTestFile(t, filepath.Join(root, "force-app/main/default/profiles/Synthetic Site Profile.profile-meta.xml"), `<Profile>
		<userLicense>Guest User License</userLicense>
		<objectPermissions><object>Contact</object><allowRead>true</allowRead></objectPermissions>
	</Profile>`)
	store, org := openSiteDB(t, root)
	licenses, _ := storage.EnsureMutableObjectRecords(&org, "UserLicense")
	var savedLicense storage.ID
	for id, license := range licenses.Records {
		if license.Fields["LicenseDefinitionKey"].String == "PID_Guest_User" {
			savedLicense = id
			license = license.Clone()
			license.Fields["Name"] = storage.StringValue("guest user license")
			licenses.PutRecord(id, license)
		}
	}
	if savedLicense == "" {
		t.Fatal("missing Guest license before deployment")
	}
	org.Objects["UserLicense"] = *licenses
	checkSiteDBError(t, store.Save(org))
	checkSiteDBError(t, store.Close())
	deploy(true)
	store, _ = openSiteDB(t, root)
	defer store.Close()
	saved := loadSiteDB(t, store)
	_, guest := checkSiteGuestLink(t, saved)
	_, profile, _ := storage.LookupRecordByID(saved.Objects["Profile"].Records, guest.Fields["ProfileId"].ID)
	matches, err := soql.ParseAndExecute(saved, "SELECT Id FROM UserLicense WHERE LicenseDefinitionKey = 'PID_Guest_User'")
	if err != nil || len(matches.Records) != 1 || !storage.IDsEqual(profile.Fields["UserLicenseId"].ID, savedLicense) {
		t.Fatal("deployment must reuse the saved Guest license")
	}
	cli, err := orgForProject(root)
	checkSiteDBError(t, err)
	index, err := loadIndex(root)
	checkSiteDBError(t, err)
	for route, org := range map[string]storage.OrgState{"saved": saved, "CLI and server": cli, "Apex": apextest.OrgFromIndex(index)} {
		t.Run(route, func(t *testing.T) {
			_, guest := checkSiteGuestLink(t, org)
			rows, err := soql.ParseAndExecute(org, "SELECT Id FROM ObjectPermissions WHERE SobjectType = 'Contact' AND PermissionsRead = true AND Parent.ProfileId = '"+string(guest.Fields["ProfileId"].ID)+"'")
			if err != nil || len(rows.Records) != 1 {
				t.Fatalf("linked profile has %d Contact read grants, want 1, err=%v", len(rows.Records), err)
			}
		})
	}
}

func TestRepairSiteGuestSkipsLoginOwnedByAnotherSite(t *testing.T) {
	root := t.TempDir()
	writeSiteActivityProject(t, root, ".site-meta.xml")(true)
	writeSecondProjectSite(t, root)
	store, org := openSiteDB(t, root)
	sites, _ := storage.EnsureMutableObjectRecords(&org, "Site")
	users, _ := storage.EnsureMutableObjectRecords(&org, "User")
	// two_sites/org.tsv: two active Sites, two distinct active Guest users.
	linked, err := soql.ParseAndExecute(org, "SELECT GuestUserId FROM Site WHERE GuestUser.IsActive = true AND GuestUser.UserType = 'Guest' AND GuestUser.Profile.UserType = 'Guest' AND GuestUser.Profile.UserLicense.Name = 'Guest User License'")
	if err != nil || len(linked.Records) != 2 || storage.IDsEqual(linked.Records[0].Fields["GuestUserId"].ID, linked.Records[1].Fields["GuestUserId"].ID) {
		t.Fatal("expected two distinct active guest principals on Guest profiles and licenses")
	}
	expected := make(map[storage.ID]storage.ID)
	for id, site := range sites.Records {
		guestID, guest, found := storage.LookupRecordByID(users.Records, site.Fields["GuestUserId"].ID)
		if !found {
			t.Fatal("missing guest in initial project")
		}
		guest = guest.Clone()
		switch site.Fields["Name"].String {
		case "SyntheticSite":
			guest.Fields["Username"] = storage.StringValue("secondsite@site-guest.example.invalid")
		case "SecondSite":
			guest.Fields["Username"] = storage.StringValue("secondsite2@site-guest.example.invalid")
			site = site.Clone()
			site.Fields["GuestUserId"] = storage.IDValue(storage.DefaultUserID)
			sites.PutRecord(id, site)
		default:
			continue
		}
		users.PutRecord(guestID, guest)
		expected[id] = guestID
	}
	if len(expected) != 2 {
		t.Fatal("expected two project Sites")
	}
	org.Objects["Site"], org.Objects["User"] = *sites, *users
	checkSiteDBError(t, store.Save(org))
	checkSiteDBError(t, store.Close())

	store, _ = openSiteDB(t, root)
	defer store.Close()
	repaired := loadSiteDB(t, store)
	for id, guestID := range expected {
		if !storage.IDsEqual(repaired.Objects["Site"].Records[id].Fields["GuestUserId"].ID, guestID) {
			t.Error("repair must keep each Site linked to its own guest")
		}
	}
}
