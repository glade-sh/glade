package gladecli

import (
	"path/filepath"
	"reflect"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestTwoSiteGuestUsersNativeConformance(t *testing.T) {
	t.Run("distinct names", func(t *testing.T) {
		root := t.TempDir()
		writeSiteActivityProject(t, root, ".site-meta.xml")
		addSite := func(name string) {
			writeTestFile(t, filepath.Join(root, "force-app/main/default/sites", name+".site-meta.xml"),
				"<CustomSite><active>true</active><masterLabel>"+name+"</masterLabel><siteType>Visualforce</siteType></CustomSite>")
		}
		addSite("ProbeGuestSite")
		store, _ := openSiteDB(t, root)
		const firstSite = "SELECT GuestUserId FROM Site WHERE Name = 'ProbeGuestSite'"
		firstID := siteQueryRows(t, loadSiteDB(t, store), firstSite, 1)[0].Fields["GuestUserId"].ID
		checkSiteDBError(t, store.Close())
		addSite("SecondGuestSite")
		store, _ = openSiteDB(t, root)
		saved := loadSiteDB(t, store)
		checkSiteDBError(t, store.Close())

		rows := readCriteriaTSV(t, "../vm/testdata/guest_user_contract/site_guest/two_sites/org.tsv")
		if len(rows) != 2 || rows[0]["api"] != "62.0" || rows[1]["api"] != "67.0" {
			t.Fatal("expected native rows for API 62.0 and 67.0")
		}
		for _, row := range rows {
			t.Run(row["api"], func(t *testing.T) {
				org := saved
				org.APIVersion = row["api"]
				if got := siteQueryRows(t, org, firstSite, 1)[0].Fields["GuestUserId"].ID; firstID == "" || !storage.IDsEqual(got, firstID) {
					t.Error("deploying the second Site changed the first Site's guest")
				}
				const sites = " FROM Site WHERE Name IN ('ProbeGuestSite','SecondGuestSite')"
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
