package apextest

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

const stockCountsFixture = "testdata/conformance/historical_lookup_debug/stock-counts/org.tsv"

// NATIVE stock-counts internal/apextest/testdata/conformance/historical_lookup_debug/stock-counts/org.tsv:2-41 saved 50,51,55,58,59,63,65-68
// NATIVE library-attributes internal/apextest/testdata/conformance/historical_lookup_debug/stock-library/org.tsv:2-58 saved 50-68
// NATIVE folder-attributes internal/apextest/testdata/conformance/historical_lookup_debug/stock-folder/org.tsv:2-20 saved 50-68
func TestSavedStockParents(t *testing.T) {
	data, err := os.ReadFile(stockCountsFixture)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string][]string{}
	apis := []string{}
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		cols := strings.Split(line, "\t")
		if len(cols) != 5 || cols[0] != "saved" || cols[3] != "visible count" {
			t.Fatalf("%s:%d: unexpected row %q", stockCountsFixture, i+2, line)
		}
		if cols[2] == "AppDefinition" {
			continue // stock-all-apis has one more app at 50-66 in two newer orgs
		}
		if _, ok := counts[cols[1]]; !ok {
			apis = append(apis, cols[1])
		}
		counts[cols[1]] = append(counts[cols[1]], fmt.Sprintf(
			"System.assertEquals(%s,Database.countQuery('select count() from %s'));", cols[4], cols[2]))
	}
	if len(apis) != 10 {
		t.Fatalf("captured APIs = %v", apis)
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			checkLookupBoundary(t, api, plainLookupOrg, "", strings.Join(counts[api], "\n")+`
    System.assertEquals(3,Database.countQuery('select count() from ContentWorkspacePermission'));
    System.assertEquals(1,Database.countQuery('select count() from ContentWorkspace'));
    System.assertEquals(1,Database.query('SELECT Id FROM Folder ORDER BY Id LIMIT 1').size());
    List<Folder> folders=[SELECT Type,Name,DeveloperName,AccessType,IsReadonly FROM Folder ORDER BY Id];
    System.assertEquals(5,folders.size());
    System.assertEquals('Shared App',folders[0].Name);
    System.assertEquals(0,[SELECT Id FROM CaseFeed].size());
    System.assertEquals(0,Database.query('SELECT Id FROM Calendar',AccessLevel.SYSTEM_MODE).size());
   `)
		})
	}
}

// TestSavedStockCountsMatchNative counts the stock rows of four objects.
//
// NATIVE historical_lookup_debug/stock-all-apis/org.tsv, @IsTest at 50.0-68.0
// in two orgs. The owner order of list views differs between them.
func TestSavedStockCountsMatchNative(t *testing.T) {
	const dir = "testdata/conformance/historical_lookup_debug/stock-all-apis/"
	data, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	native := map[string]map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.SplitN(line, "\t", 3)
		for _, api := range strings.Fields(row[0]) {
			if native[api] == nil {
				native[api] = map[string]string{}
			}
			native[api][row[1]] = strings.ReplaceAll(row[2], `\n`, "\n")
		}
	}
	projects := newConformanceProjectCache(t)
	for _, api := range conformanceAPIVersions() {
		t.Run(api, func(t *testing.T) {
			compared := 0
			for _, suite := range Run(projects.index(t, api, map[string]string{
				"config/project-scratch-def.json":                  `{"edition":"Developer"}`,
				"force-app/main/default/classes/L2Sq.cls":          readSavedApexFixture(t, dir+"L2Sq.cls"),
				"force-app/main/default/classes/L2Sq.cls-meta.xml": gapClassMeta(api),
			}), Options{NoDiskCache: true, Parallelism: 4}).Suites {
				for _, result := range suite.Cases {
					want, ok := native[api][result.MethodName]
					if !ok || result.Problem == nil {
						t.Errorf("%s: captured %t, problem %v", result.MethodName, ok, result.Problem)
						continue
					}
					compared++
					got := strings.TrimPrefix(result.Problem.Message, "Assertion Failed: ")
					if result.MethodName == "view" {
						got, want = stockOwnerOrder.ReplaceAllString(got, ""), stockOwnerOrder.ReplaceAllString(want, "")
					}
					if result.MethodName == "app" {
						// Glade reads CreatedById of an app definition, which has none.
						got = strings.ReplaceAll(got, "rows=0 owners=", "rows=System.QueryException")
					}
					if got != want {
						t.Errorf("%s\ngot  %s\nwant %s", result.MethodName, got, want)
					}
				}
			}
			if compared != len(native[api]) {
				t.Errorf("compared %d of %d methods", compared, len(native[api]))
			}
		})
	}
}

var stockOwnerOrder = regexp.MustCompile(` owners=[a-z]*`)

func TestSavedStockParentIsolation(t *testing.T) {
	checkLookupBoundary(t, "68.0", plainLookupOrg, "(SeeAllData=true)", `System.assertEquals(0,Database.countQuery('SELECT COUNT() FROM CaseFeed'));`)
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", `
  Case c = new Case(Subject='Local');
  insert c;
  insert new FeedItem(ParentId=c.Id,Body='Local');
  System.assertEquals(1, Database.countQuery('SELECT COUNT() FROM CaseFeed'));
 `)
}

// No native row covers these reads; each keeps the merge-base result. The
// captures show stock counts, Id selections and the folder and library
// attributes only.
func TestSavedStockParentsUncapturedReads(t *testing.T) {
	cases := []struct{ name, api, body string }{
		// The capture has no Calendar Name, Type or CaseFeed Type values.
		{"calendar name", "68.0", `System.assertEquals(0,Database.countQuery('SELECT COUNT() FROM Calendar WHERE Name = null'));`},
		{"calendar type", "68.0", `System.assertEquals(0,Database.countQuery('SELECT COUNT() FROM Calendar WHERE Type = \'User\''));`},
		{"casefeed type", "68.0", `System.assertEquals(0,Database.query('SELECT Type FROM CaseFeed ORDER BY Type').size());`},
		// The capture has no dynamic aggregate.
		{"listview aggregate", "68.0", `System.assertEquals(0,(Integer)Database.query('SELECT COUNT(Id) c FROM ListView')[0].get('c'));`},
		// The capture has no scope, lock, view or all-rows clause.
		{"calendar for update", "68.0", `System.assertEquals(0,Database.query('SELECT Id FROM Calendar FOR UPDATE').size());`},
		{"appdefinition all rows", "68.0", `System.assertEquals(0,Database.query('SELECT Id FROM AppDefinition ALL ROWS').size());`},
		{"listview scope everything", "68.0", `System.assertEquals(0,Database.countQuery('SELECT COUNT() FROM ListView USING SCOPE Everything'));`},
		{"listview for view", "68.0", `System.assertEquals(0,Database.query('SELECT Id FROM ListView FOR VIEW').size());`},
		{"calendar for reference", "68.0", `System.assertEquals(0,Database.query('SELECT Id FROM Calendar FOR REFERENCE').size());`},
		// The capture has no Case insert without a feed post.
		{"casefeed after case", "68.0", `insert new Case(Subject='Local');
    System.assertEquals(0,Database.countQuery('SELECT COUNT() FROM CaseFeed'));`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkLookupBoundary(t, tc.api, plainLookupOrg, "", tc.body)
		})
	}
}
