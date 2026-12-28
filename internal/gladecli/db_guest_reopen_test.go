package gladecli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A grant deleted from an assigned guest stays deleted.
func TestSavedSiteGuestDeclaredGrants(t *testing.T) {
	for _, object := range []string{"FieldPermissions", "ObjectPermissions"} {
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
			setID := checkPersistedSiteGuestInventory(t, org, guest.Fields["ProfileId"].ID, guestID)
			// The declared read-only grant takes precedence over the Site default
			// in guest_user_contract/site_guest/field-grants.tsv:37.
			where := " WHERE ParentId = '" + string(setID) + "' AND SobjectType = 'Contact'"
			if object == "FieldPermissions" {
				where += " AND Field = 'Contact.Email'"
			}
			query := "SELECT Id, PermissionsRead, PermissionsEdit FROM " + object + where
			grant := siteQueryRows(t, org, query, 1)[0]
			if !grant.Fields["PermissionsRead"].Boolean || grant.Fields["PermissionsEdit"].Boolean {
				t.Fatal("fresh grant is not read-only")
			}
			rows, _ := storage.EnsureMutableObjectRecords(&org, object)
			rows.DeleteRecord(grant.ID)
			org.Objects[object] = *rows
			// A present, edited grant must survive a neighboring repair.
			fields, _ := storage.EnsureMutableObjectRecords(&org, "FieldPermissions")
			sibling := siteQueryRows(t, org, "SELECT Id FROM FieldPermissions WHERE ParentId = '"+string(setID)+"' AND Field = 'Account.Description'", 1)[0].ID
			edited := fields.Records[sibling].Clone()
			edited.Fields["PermissionsEdit"] = storage.BooleanValue(false)
			fields.PutRecord(sibling, edited)
			org.Objects["FieldPermissions"] = *fields
			checkSiteDBError(t, store.Save(org))
			checkSiteDBError(t, store.Close())
			for range 2 {
				store, opened := openSiteDB(t, root)
				saved := loadSiteDB(t, store)
				checkSiteDBError(t, store.Close())
				for _, state := range []storage.OrgState{opened, saved} {
					siteQueryRows(t, state, query, 0)
					if value := state.Objects["FieldPermissions"].Records[sibling].Fields["PermissionsEdit"]; value.Kind != storage.ValueBoolean || value.Boolean {
						t.Error("changed a separate saved field grant")
					}
				}
			}
		})
	}
}

func TestSavedSiteGuestNullProfileFields(t *testing.T) {
	for _, field := range []string{"UserLicenseId", "UserType"} {
		t.Run(field, func(t *testing.T) {
			root := t.TempDir()
			writeSiteActivityProject(t, root, ".site-meta.xml")(true)
			store, org := openSiteDB(t, root)
			guestID, guest := checkSiteGuestLink(t, org)
			profileID := guest.Fields["ProfileId"].ID
			profiles, _ := storage.EnsureMutableObjectRecords(&org, "Profile")
			profile := profiles.Records[profileID].Clone()
			want := profile.Fields[field]
			profile.Fields[field] = storage.NullValue()
			profile.ExplicitNulls = map[string]bool{field: true}
			profiles.PutRecord(profileID, profile)
			org.Objects["Profile"] = *profiles
			checkSiteDBError(t, store.Save(org))
			checkSiteDBError(t, store.Close())
			for range 2 {
				store, opened := openSiteDB(t, root)
				saved := loadSiteDB(t, store)
				checkSiteDBError(t, store.Close())
				for _, state := range []storage.OrgState{opened, saved} {
					got := state.Objects["Profile"].Records[profileID]
					if got.HasExplicitNull(field) || got.Fields[field].Kind != want.Kind || got.Fields[field].String != want.String || got.Fields[field].ID != want.ID {
						t.Errorf("profile %s was not restored", field)
					}
					if !storage.IDsEqual(state.Objects["User"].Records[guestID].Fields["ProfileId"].ID, profileID) {
						t.Error("replaced the saved profile")
					}
				}
			}
		})
	}
}

// two_sites/collision/org.tsv:55-58. Adding another Site in the same
// refresh must not transfer the first Site's guest to the new Site.
func TestSavedSiteGuestBatchCollision(t *testing.T) {
	for _, mode := range []string{"retain", "distinct", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			writeSiteActivityProject(t, root, ".site-meta.xml")
			add := func(name string) {
				writeTestFile(t, filepath.Join(root, "force-app/main/default/sites", name+".site-meta.xml"),
					"<CustomSite><active>true</active><masterLabel>"+name+"</masterLabel><siteType>Visualforce</siteType></CustomSite>")
			}
			add("Portal2")
			store, org := openSiteDB(t, root)
			lookup := func(org storage.OrgState, name string) storage.ID {
				return siteQueryRows(t, org, "SELECT GuestUserId FROM Site WHERE Name = '"+name+"'", 1)[0].Fields["GuestUserId"].ID
			}
			first := lookup(org, "Portal2")
			users, _ := storage.EnsureMutableObjectRecords(&org, "User")
			id, guest, found := storage.LookupRecordByID(users.Records, first)
			if !found {
				t.Fatal("missing initial guest")
			}
			guest = guest.Clone()
			local, domain, _ := strings.Cut(guest.Fields["Username"].String, "@")
			edited := strings.TrimSuffix(local, "2") + "@" + domain
			guest.Fields["Username"] = storage.StringValue(edited)
			users.PutRecord(id, guest)
			org.Objects["User"] = *users
			checkSiteDBError(t, store.Save(org))
			checkSiteDBError(t, store.Close())
			add("Portal")
			add("Third")
			if mode == "legacy" {
				store, org = openSiteDB(t, root)
				sites, _ := storage.EnsureMutableObjectRecords(&org, "Site")
				for key, row := range sites.Records {
					if row.Fields["Name"].String == "Portal" {
						row = row.Clone()
						row.Fields["GuestUserId"] = storage.IDValue(first)
						sites.PutRecord(key, row)
					}
				}
				org.Objects["Site"] = *sites
				checkSiteDBError(t, store.Save(org))
				checkSiteDBError(t, store.Close())
			}
			for range 2 {
				store, opened := openSiteDB(t, root)
				saved := loadSiteDB(t, store)
				checkSiteDBError(t, store.Close())
				for _, state := range []storage.OrgState{opened, saved} {
					if !storage.IDsEqual(lookup(state, "Portal2"), first) || state.Objects["User"].Records[id].Fields["Username"].String != edited {
						t.Error("first Site lost its guest or edited login")
					}
					if mode != "retain" {
						row := siteQueryRows(t, state, "SELECT COUNT_DISTINCT(GuestUserId) total FROM Site WHERE Name IN ('Portal','Portal2','Third')", 1)[0]
						if row.Fields["total"].Integer != 3 {
							t.Error("the three Sites must have separate guests")
						}
					}
				}
			}
		})
	}
}
