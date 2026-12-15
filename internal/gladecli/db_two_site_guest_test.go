package gladecli

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestTwoSiteGuestUsersNativeConformance(t *testing.T) {
	const fixture = "../vm/testdata/guest_user_contract/site_guest/two_sites"
	for _, tc := range []struct {
		name, first, second, evidence string
		collision                     bool
	}{
		{"distinct names", "ProbeGuestSite", "SecondGuestSite", "org.tsv", false},
		{"login collision", "ProbeGuestSite2", "ProbeGuestSite", "collision/org.tsv", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeSiteActivityProject(t, root, ".site-meta.xml")
			addSite := func(name string) {
				writeTestFile(t, filepath.Join(root, "force-app/main/default/sites", name+".site-meta.xml"),
					"<CustomSite><active>true</active><masterLabel>"+name+"</masterLabel><siteType>Visualforce</siteType></CustomSite>")
			}
			addSite(tc.first)
			store, _ := openSiteDB(t, root)
			initial := loadSiteDB(t, store)
			firstSite := "SELECT GuestUserId FROM Site WHERE Name = '" + tc.first + "'"
			firstID := siteQueryRows(t, initial, firstSite, 1)[0].Fields["GuestUserId"].ID
			if firstID == "" {
				t.Fatal("first Site has no guest")
			}
			var occupiedLogin string
			if tc.collision {
				users, _ := storage.EnsureMutableObjectRecords(&initial, "User")
				guestID, guest, found := storage.LookupRecordByID(users.Records, firstID)
				if !found {
					t.Fatal("first Site guest is missing")
				}
				local, domain, ok := strings.Cut(guest.Fields["Username"].String, "@")
				if !ok || !strings.HasSuffix(local, "2") {
					t.Fatal("first Site guest login has no trailing 2 to remove")
				}
				occupiedLogin = strings.TrimSuffix(local, "2") + "@" + domain
				guest = guest.Clone()
				guest.Fields["Username"] = storage.StringValue(occupiedLogin)
				users.PutRecord(guestID, guest)
				initial.Objects["User"] = *users
				checkSiteDBError(t, store.Save(initial))
			}
			checkSiteDBError(t, store.Close())
			addSite(tc.second)
			store, _ = openSiteDB(t, root)
			saved := loadSiteDB(t, store)
			checkSiteDBError(t, store.Close())

			// Both org.tsv captures retain their original rows plus two independent
			// observations at every REST API from 50.0 through 68.0.
			expected := make(map[string]bool)
			for api := 50; api <= 68; api++ {
				for run := 1; run <= 2; run++ {
					expected[fmt.Sprintf("%d.0/%d", api, run)] = true
				}
				if tc.collision || api == 62 || api == 67 {
					expected[fmt.Sprintf("%d.0/historical", api)] = true
				}
			}
			for _, row := range readCriteriaTSV(t, filepath.Join(fixture, tc.evidence)) {
				key := row["api"] + "/" + row["run"]
				if !expected[key] {
					t.Fatalf("unexpected or duplicate native row %s", key)
				}
				delete(expected, key)
				t.Run(key, func(t *testing.T) {
					org := saved
					org.APIVersion = row["api"]
					gotID := siteQueryRows(t, org, firstSite, 1)[0].Fields["GuestUserId"].ID
					keptGuest := storage.IDsEqual(gotID, firstID)
					wantKeptGuest := row["first_site_kept_guest"]
					if row["run"] == "historical" && !tc.collision {
						// The original distinct-Site test also checked identity retention.
						wantKeptGuest = "true"
					}
					if strconv.FormatBool(keptGuest) != wantKeptGuest {
						t.Errorf("first Site kept its guest = %t, native = %s", keptGuest, wantKeptGuest)
					}
					if tc.collision {
						_, guest, found := storage.LookupRecordByID(org.Objects["User"].Records, gotID)
						keptLogin := found && guest.Fields["Username"].String == occupiedLogin
						if strconv.FormatBool(keptLogin) != row["first_guest_kept_login"] {
							t.Errorf("first guest kept its edited login = %t, native = %s", keptLogin, row["first_guest_kept_login"])
						}
					}
					sites := " FROM Site WHERE Name IN ('" + tc.first + "','" + tc.second + "')"
					const licensed = " AND GuestUser.IsActive = true AND GuestUser.UserType = 'Guest' AND GuestUser.Profile.UserType = 'Guest' AND GuestUser.Profile.UserLicense.Name = 'Guest User License'"
					for column, query := range map[string]string{
						"sites":                "SELECT COUNT(Id) total" + sites,
						"distinct_guest_users": "SELECT COUNT_DISTINCT(GuestUserId) total" + sites,
						"active_guest_users_with_guest_profile_and_license": "SELECT COUNT_DISTINCT(GuestUserId) total" + sites + licensed,
					} {
						got := siteQueryRows(t, org, query, 1)[0].Fields["total"].Integer
						if strconv.FormatInt(got, 10) != row[column] {
							t.Errorf("%s = %d, native = %s", column, got, row[column])
						}
					}
				})
			}
			if len(expected) != 0 {
				t.Fatalf("missing native rows %v", expected)
			}

			store, _ = openSiteDB(t, root)
			defer store.Close()
			reopened := loadSiteDB(t, store)
			for _, name := range []string{"Site", "User"} {
				if !reflect.DeepEqual(saved.Objects[name].Records, reopened.Objects[name].Records) {
					t.Errorf("reopening changed saved %s rows", name)
				}
			}
		})
	}
}
