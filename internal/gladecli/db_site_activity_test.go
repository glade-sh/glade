package gladecli

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func writeSiteActivityProject(t *testing.T, root, suffix string) func(bool) {
	t.Helper()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: [Sites]\n")
	path := filepath.Join(root, "force-app/main/default/sites/SyntheticSite"+suffix)
	return func(active bool) {
		t.Helper()
		writeTestFile(t, path, fmt.Sprintf("<CustomSite><active>%t</active><masterLabel>Synthetic Site</masterLabel><siteType>Visualforce</siteType></CustomSite>", active))
	}
}

func TestOpenDBStoreRefreshesProjectSiteActivity(t *testing.T) {
	root := t.TempDir()
	writeSite := writeSiteActivityProject(t, root, ".site-meta.xml")
	dbPath := filepath.Join(root, "saved.sqlite")
	var siteID, guestID, profileID storage.ID
	check := func(org storage.OrgState, active bool) {
		t.Helper()
		site, err := soql.ParseAndExecute(org, "SELECT Id, IsActive, GuestUserId FROM Site WHERE Name = 'SyntheticSite'")
		if err != nil || len(site.Records) != 1 {
			t.Fatalf("query project Site returned %d rows, err=%v", len(site.Records), err)
		}
		row := site.Records[0]
		guest, err := soql.ParseAndExecute(org, "SELECT Id, IsActive, ProfileId FROM User WHERE Id = '"+string(row.Fields["GuestUserId"].ID)+"'")
		if err != nil || len(guest.Records) != 1 {
			t.Fatalf("query linked guest returned %d rows, err=%v", len(guest.Records), err)
		}
		user := guest.Records[0]
		if siteID == "" {
			siteID, guestID = row.ID, user.ID
			profileID = user.Fields["ProfileId"].ID
		}
		if row.ID != siteID || user.ID != guestID {
			t.Fatal("Site or guest identity changed during refresh")
		}
		if row.Fields["IsActive"].Boolean != active || user.Fields["IsActive"].Boolean != active {
			t.Errorf("Site active=%t, guest active=%t, want both %t", row.Fields["IsActive"].Boolean, user.Fields["IsActive"].Boolean, active)
		}
	}
	for i, active := range []bool{false, true, false} {
		if i == 2 {
			// Deactivating an existing Site and adding a new one share this open.
			writeSecondProjectSite(t, root)
		}
		writeSite(active)
		store, org, err := openDBStore(nil, dbPath, root)
		if err != nil {
			t.Fatal(err)
		}
		check(org, active)
		if active {
			fresh, err := orgForProject(root)
			if err != nil {
				t.Fatal(err)
			}
			check(fresh, true)
		}
		persisted, err := store.Load()
		if err != nil {
			t.Error(err)
		} else {
			check(persisted, active)
			permissionSet := checkPersistedSiteGuestInventory(t, persisted, profileID, guestID)
			if i == 0 {
				// Recreate the persisted state from before the guest inventory
				// existed, keeping the Site, linked guest and their record IDs.
				for objectName, field := range map[string]string{
					"PermissionSet": "Id", "PermissionSetAssignment": "PermissionSetId", "FieldPermissions": "ParentId",
				} {
					object, _ := storage.EnsureMutableObjectRecords(&persisted, objectName)
					for id, record := range object.Records {
						if (field == "Id" && storage.IDsEqual(id, permissionSet)) || storage.IDsEqual(record.Fields[field].ID, permissionSet) {
							object.DeleteRecord(id)
						}
					}
					persisted.Objects[objectName] = *object
				}
				if err := store.Save(persisted); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOpenDBStoreSeedsNewProjectSite(t *testing.T) {
	root := t.TempDir()
	writeSite := writeSiteActivityProject(t, root, ".site-meta.xml")
	dbPath := filepath.Join(root, "saved.sqlite")
	const query = "SELECT Id, IsActive, GuestUserId FROM Site WHERE Name = 'SyntheticSite'"
	open := func() (*storage.SQLiteStore, storage.OrgState) {
		t.Helper()
		store, org, err := openDBStore(nil, dbPath, root)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		return store, org
	}
	store, before := open()
	if result, err := soql.ParseAndExecute(before, query); err != nil || len(result.Records) != 0 {
		t.Fatalf("query before adding Site returned %d rows, want 0, err=%v", len(result.Records), err)
	}
	const localID storage.ID = "0DM000000000001"
	const localPrefix = "fixture-customized"
	local, exists := before.Objects["Site"].Records[localID]
	if !exists || local.Fields["Name"].String != "LocalSite" {
		t.Fatal("expected the original LocalSite record")
	}
	customized := local.Clone()
	customized.Fields["UrlPathPrefix"] = storage.StringValue(localPrefix)
	fixture := storage.NewFixture()
	fixture.Objects = []storage.FixtureObject{{
		Name: "Site",
		Records: []storage.FixtureRecord{{
			ID: localID, Fields: customized.Fields,
		}},
	}}
	if err := storage.ApplyFixture(&before, fixture); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(before); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	writeSite(true)
	check := func(org storage.OrgState) (storage.ID, storage.ID) {
		t.Helper()
		result, err := soql.ParseAndExecute(org, query)
		if err != nil || len(result.Records) != 1 {
			t.Fatalf("query after adding Site returned %d rows, want 1, err=%v", len(result.Records), err)
		}
		site := result.Records[0]
		guestID := site.Fields["GuestUserId"].ID
		guests, err := soql.ParseAndExecute(org, "SELECT Id, ProfileId, IsActive, UserType FROM User WHERE Id = '"+string(guestID)+"'")
		if err != nil || len(guests.Records) != 1 {
			t.Fatalf("query linked guest returned %d rows, want 1, err=%v", len(guests.Records), err)
		}
		guest := guests.Records[0]
		if !site.Fields["IsActive"].Boolean || !guest.Fields["IsActive"].Boolean || guest.Fields["UserType"].String != "Guest" {
			t.Fatal("added Site must be active and link to an active guest User")
		}
		checkPersistedSiteGuestInventory(t, org, guest.Fields["ProfileId"].ID, guestID)
		return site.ID, guestID
	}
	fresh, err := orgForProject(root)
	if err != nil {
		t.Fatal(err)
	}
	check(fresh)

	checkSavedLocal := func(org storage.OrgState) {
		t.Helper()
		result, err := soql.ParseAndExecute(org, "SELECT Name, SiteType, UrlPathPrefix, GuestUserId FROM Site WHERE Id = '"+string(localID)+"'")
		if err != nil || len(result.Records) != 1 {
			t.Fatalf("query saved Site returned %d rows, want 1, err=%v", len(result.Records), err)
		}
		fields := result.Records[0].Fields
		if fields["Name"].String != "LocalSite" || fields["SiteType"].String != "ChatterNetwork" ||
			fields["UrlPathPrefix"].String != localPrefix || fields["GuestUserId"].ID != local.Fields["GuestUserId"].ID {
			t.Fatalf("saved Site %s has name %q, type %q, and prefix %q", localID,
				fields["Name"].String, fields["SiteType"].String, fields["UrlPathPrefix"].String)
		}
	}
	store, refreshed := open()
	checkSavedLocal(refreshed)
	siteID, guestID := check(refreshed)
	if storage.IDsEqual(siteID, localID) {
		t.Fatal("new Site reused the saved Site's ID")
	}
	persisted, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if site, guest := check(persisted); site != siteID || guest != guestID {
		t.Fatal("new Site or guest identity changed on disk")
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	_, reopened := open()
	checkSavedLocal(reopened)
	if site, guest := check(reopened); site != siteID || guest != guestID {
		t.Fatal("new Site or guest identity changed after reopening")
	}
}

func TestOpenDBStoreSeedsNewProjectSiteOnFirstUnboundOpen(t *testing.T) {
	root := t.TempDir()
	writeSite := writeSiteActivityProject(t, root, ".site-meta.xml")
	dbPath := filepath.Join(root, "saved.sqlite")

	store, _, err := openDBStore(nil, dbPath, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetProjectBinding(storage.ProjectBinding{}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	writeSite(true)
	store, refreshed, err := openDBStore(nil, dbPath, root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	check := func(org storage.OrgState) {
		t.Helper()
		sites, err := soql.ParseAndExecute(org, "SELECT GuestUserId FROM Site WHERE Name = 'SyntheticSite'")
		if err != nil || len(sites.Records) != 1 {
			t.Fatalf("first open returned %d deployed Site rows, want 1, err=%v", len(sites.Records), err)
		}
		guestID, guest, found := storage.LookupRecordByID(org.Objects["User"].Records, sites.Records[0].Fields["GuestUserId"].ID)
		if !found {
			t.Fatal("linked Site guest is missing")
		}
		checkPersistedSiteGuestInventory(t, org, guest.Fields["ProfileId"].ID, guestID)
	}
	check(refreshed)
	persisted, binding, bound, err := store.LoadWithProjectBinding()
	if err != nil || !bound || !sameCleanPath(binding.ProjectRoot, root) {
		t.Fatalf("project binding missing on first open, bound=%t, err=%v", bound, err)
	}
	check(persisted)
}

func TestOpenDBStoreSeedsFirstSiteWithSitesFeature(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	dbPath := filepath.Join(root, "saved.sqlite")
	store, _, err := openDBStore(nil, dbPath, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	// Enabling Sites changes the schema in the same refresh that adds the
	// first deployed Site.
	writeSiteActivityProject(t, root, ".site-meta.xml")(true)
	check := func(org storage.OrgState) {
		t.Helper()
		sites, err := soql.ParseAndExecute(org, "SELECT GuestUserId FROM Site WHERE Name = 'SyntheticSite'")
		if err != nil || len(sites.Records) != 1 {
			t.Fatalf("query deployed Site returned %d rows, want 1, err=%v", len(sites.Records), err)
		}
		guestID, guest, found := storage.LookupRecordByID(org.Objects["User"].Records, sites.Records[0].Fields["GuestUserId"].ID)
		if !found || guest.Fields["UserType"].String != "Guest" || !guest.Fields["IsActive"].Boolean {
			t.Fatal("deployed Site must link to an active guest User")
		}
		checkPersistedSiteGuestInventory(t, org, guest.Fields["ProfileId"].ID, guestID)
	}
	store, refreshed, err := openDBStore(nil, dbPath, root)
	if err != nil {
		t.Fatal(err)
	}
	check(refreshed)
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	persisted, err := reader.Load()
	if err != nil {
		t.Fatal(err)
	}
	check(persisted)
}

func TestOpenDBStoreRepairsMissingSiteGuestAssignment(t *testing.T) {
	root := t.TempDir()
	writeSiteActivityProject(t, root, ".site-meta.xml")(true)
	dbPath := filepath.Join(root, "saved.sqlite")
	store, org, err := openDBStore(nil, dbPath, root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	org = loadSiteDB(t, store)
	guestID, guest := checkSiteGuestLink(t, org)
	profileID := guest.Fields["ProfileId"].ID
	setID := checkPersistedSiteGuestInventory(t, org, profileID, guestID)
	setLicenseID := org.Objects["Profile"].Records[profileID].Fields["UserLicenseId"].ID
	delete(org.Objects["PermissionSet"].Records[setID].Fields, "LicenseId")

	assignments, _ := storage.EnsureMutableObjectRecords(&org, "PermissionSetAssignment")
	for id, assignment := range assignments.Records {
		if storage.IDsEqual(assignment.Fields["AssigneeId"].ID, guestID) && storage.IDsEqual(assignment.Fields["PermissionSetId"].ID, setID) {
			assignments.DeleteRecord(id)
		}
	}
	org.Objects["PermissionSetAssignment"] = *assignments
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	writeSecondProjectSite(t, root)
	for range 2 {
		store, refreshed := openSiteDB(t, root)
		for _, state := range []storage.OrgState{refreshed, loadSiteDB(t, store)} {
			if got := checkPersistedSiteGuestInventory(t, state, profileID, guestID); got != setID {
				t.Error("repair changed the existing profile-owned permission set's ID")
			}
			first := siteQueryRows(t, state, "SELECT GuestUserId FROM Site WHERE Name = 'SyntheticSite'", 1)[0].Fields["GuestUserId"].ID
			second := siteQueryRows(t, state, "SELECT GuestUserId FROM Site WHERE Name = 'SecondSite'", 1)[0].Fields["GuestUserId"].ID
			if !storage.IDsEqual(first, guestID) || second == "" || storage.IDsEqual(second, guestID) {
				t.Error("each Site must keep its own guest")
			}
			if !storage.IDsEqual(state.Objects["PermissionSet"].Records[setID].Fields["LicenseId"].ID, setLicenseID) {
				t.Error("repair did not retain the original guest license on its profile-owned permission set")
			}
		}
		checkSiteDBError(t, store.Close())
	}
}

func siteQueryRows(t *testing.T, org storage.OrgState, query string, want int) []storage.Record {
	t.Helper()
	result, err := soql.ParseAndExecute(org, query)
	if err != nil || len(result.Records) != want {
		t.Fatalf("query %q returned %d rows, want %d, err=%v", query, len(result.Records), want, err)
	}
	return result.Records
}

func checkPersistedSiteGuestInventory(t *testing.T, org storage.OrgState, profileID, guestID storage.ID) storage.ID {
	t.Helper()
	rows := func(query string, want int) []storage.Record {
		t.Helper()
		return siteQueryRows(t, org, query, want)
	}
	sets := rows("SELECT Id FROM PermissionSet WHERE IsOwnedByProfile = true AND ProfileId = '"+string(profileID)+"'", 1)
	setID := sets[0].ID
	rows("SELECT Id FROM PermissionSetAssignment WHERE AssigneeId = '"+string(guestID)+"' AND PermissionSetId = '"+string(setID)+"' AND PermissionSetGroupId = null", 1)
	rows("SELECT Id FROM FieldPermissions WHERE ParentId = '"+string(setID)+"' AND SobjectType = 'Account'", 28)
	rows("SELECT Id FROM FieldPermissions WHERE ParentId = '"+string(setID)+"' AND SobjectType = 'Contact'", 19)
	return setID
}

// checkSiteGuestLink returns the Site's guest after checking that the link
// names a Guest user with a Guest profile and the full guest inventory.
func checkSiteGuestLink(t *testing.T, org storage.OrgState) (storage.ID, storage.Record) {
	t.Helper()
	sites, err := soql.ParseAndExecute(org, "SELECT GuestUserId FROM Site WHERE Name = 'SyntheticSite'")
	if err != nil || len(sites.Records) != 1 {
		t.Fatalf("query deployed Site returned %d rows, want 1, err=%v", len(sites.Records), err)
	}
	guestID, guest, found := storage.LookupRecordByID(org.Objects["User"].Records, sites.Records[0].Fields["GuestUserId"].ID)
	if !found || guest.Fields["UserType"].String != "Guest" {
		t.Fatalf("Site links to user %q of type %q, want a Guest user", sites.Records[0].Fields["GuestUserId"].ID, guest.Fields["UserType"].String)
	}
	profiles, err := soql.ParseAndExecute(org, "SELECT Id FROM Profile WHERE Id = '"+string(guest.Fields["ProfileId"].ID)+"' AND UserType = 'Guest' AND UserLicense.Name = 'Guest User License'")
	if err != nil || len(profiles.Records) != 1 {
		t.Fatalf("guest profile matched %d Guest User License profiles, want 1, err=%v", len(profiles.Records), err)
	}
	logins, err := soql.ParseAndExecute(org, "SELECT Id FROM User WHERE Username = '"+guest.Fields["Username"].String+"'")
	if err != nil || len(logins.Records) != 1 {
		t.Fatalf("guest username belongs to %d users, want 1, err=%v", len(logins.Records), err)
	}
	checkPersistedSiteGuestInventory(t, org, guest.Fields["ProfileId"].ID, guestID)
	return guestID, guest
}

func TestOpenDBStoreLinksFirstSiteToItsOwnGuest(t *testing.T) {
	// The saved database predates Sites. The refresh that enables it must not
	// keep the guest ID that a fresh project org would have allocated.
	preview := t.TempDir()
	writeSiteActivityProject(t, preview, ".site-meta.xml")(true)
	fresh, err := orgForProject(preview)
	if err != nil {
		t.Fatal(err)
	}
	provisionalID, provisional := checkSiteGuestLink(t, fresh)
	standardUser := func(org storage.OrgState, username string) map[string]storage.Value {
		fields := org.Objects["User"].Records[storage.ID(storage.DefaultUserID)].Clone().Fields
		fields["Username"] = storage.StringValue(username)
		return fields
	}
	for _, test := range []struct {
		name     string
		id       storage.ID
		username string
	}{
		{"saved user at the provisional ID", provisionalID, "saved-standard@example.invalid"},
		{"saved user with the generated username", "005000000000ZZZ", provisional.Fields["Username"].String},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			dbPath := filepath.Join(root, "saved.sqlite")
			store, org, err := openDBStore(nil, dbPath, root)
			if err != nil {
				t.Fatal(err)
			}
			fixture := storage.NewFixture()
			fixture.Objects = []storage.FixtureObject{{
				Name:    "User",
				Records: []storage.FixtureRecord{{ID: test.id, Fields: standardUser(org, test.username)}},
			}}
			if err := storage.ApplyFixture(&org, fixture); err != nil {
				t.Fatal(err)
			}
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}

			writeSiteActivityProject(t, root, ".site-meta.xml")(true)
			var guestID storage.ID
			for range 2 {
				store, refreshed, err := openDBStore(nil, dbPath, root)
				if err != nil {
					t.Fatal(err)
				}
				openedID, _ := checkSiteGuestLink(t, refreshed)
				persisted, err := store.Load()
				if err != nil {
					t.Fatal(err)
				}
				persistedID, _ := checkSiteGuestLink(t, persisted)
				if guestID == "" {
					guestID = openedID
				}
				if openedID != guestID || persistedID != guestID {
					t.Fatalf("guest is %s in memory and %s on disk, want %s", openedID, persistedID, guestID)
				}
				_, saved, found := storage.LookupRecordByID(persisted.Objects["User"].Records, test.id)
				if !found || saved.Fields["UserType"].String != "Standard" || saved.Fields["Username"].String != test.username {
					t.Fatal("refresh changed the saved Standard user")
				}
				if err := store.Close(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestOpenDBStoreRepairsBrokenSiteGuestLink(t *testing.T) {
	root := t.TempDir()
	writeSite := writeSiteActivityProject(t, root, ".site-meta.xml")
	writeSite(true)
	dbPath := filepath.Join(root, "saved.sqlite")
	store, org, err := openDBStore(nil, dbPath, root)
	if err != nil {
		t.Fatal(err)
	}
	guestID, _ := checkSiteGuestLink(t, org)
	writeSecondProjectSite(t, root)
	initial := org
	for _, tc := range []struct {
		link                         storage.ID
		storedActive, deployedActive bool
	}{
		{storage.DefaultUserID, true, true},
		{"005000000000ZZZ", true, true},
		{storage.DefaultUserID, true, false}, // deactivation during repair
		{guestID, false, false},              // link already repaired, guest still active
	} {
		org = initial.Clone()
		link := tc.link
		writeSite(tc.deployedActive)
		sites, _ := storage.EnsureMutableObjectRecords(&org, "Site")
		for id, site := range sites.Records {
			if site.Fields["Name"].String == "SyntheticSite" {
				site = site.Clone()
				site.Fields["GuestUserId"] = storage.IDValue(link)
				site.Fields["IsActive"] = storage.BooleanValue(tc.storedActive)
				sites.PutRecord(id, site)
			}
		}
		org.Objects["Site"] = *sites
		if err := store.Save(org); err != nil {
			t.Fatal(err)
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
		store, org, err = openDBStore(nil, dbPath, root)
		if err != nil {
			t.Fatal(err)
		}
		if repaired, _ := checkSiteGuestLink(t, org); repaired != guestID {
			t.Fatalf("link %s was repaired to guest %s, want the Site's guest %s", link, repaired, guestID)
		}
		persisted, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		if repaired, guest := checkSiteGuestLink(t, persisted); repaired != guestID || guest.Fields["IsActive"].Boolean != tc.deployedActive {
			t.Fatalf("link %s persisted as guest %s, want %s", link, repaired, guestID)
		}
		checkSiteDBError(t, store.Close())
		store, _ = openSiteDB(t, root)
		if repaired, guest := checkSiteGuestLink(t, loadSiteDB(t, store)); repaired != guestID || guest.Fields["IsActive"].Boolean != tc.deployedActive {
			t.Fatal("second open changed the repaired guest identity or activity")
		}
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestProjectSiteGuestKeepsGuestProfileBesideSameNamedProfile(t *testing.T) {
	root := t.TempDir()
	writeSiteActivityProject(t, root, ".site-meta.xml")(true)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/profiles/Synthetic Site Profile.profile-meta.xml"),
		`<Profile xmlns="http://soap.sforce.com/2006/04/metadata"><userLicense>Salesforce</userLicense></Profile>`)
	org, err := orgForProject(root)
	if err != nil {
		t.Fatal(err)
	}
	_, guest := checkSiteGuestLink(t, org)
	standard, err := soql.ParseAndExecute(org, "SELECT Id FROM Profile WHERE Name = 'Synthetic Site Profile' AND UserType = 'Standard' AND UserLicense.Name = 'Salesforce'")
	if err != nil || len(standard.Records) != 1 {
		t.Fatalf("query project Standard profile returned %d rows, want 1, err=%v", len(standard.Records), err)
	}
	if storage.IDsEqual(standard.Records[0].ID, guest.Fields["ProfileId"].ID) {
		t.Fatal("Site guest uses the project's Standard profile")
	}
}
