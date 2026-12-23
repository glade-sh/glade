package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Native Profile row order is not a fixed rule. Two shapes were observed with
// different orders for the same query at the same API:
//
//   - No ORDER BY. The grid org returned System Administrator first:
//     NATIVE unordered-profile-order profile_default_order_variability/org.tsv:20 istest 68.0
//     A fresh Developer org returned Minimum Access - API Only Integrations
//     first at 62.0 and Force.com - Free User first at 68.0:
//     NATIVE unordered-profile-order standard_profile_account/org.tsv:2 istest 62.0
//     NATIVE unordered-profile-order standard_profile_account/org.tsv:344 istest 68.0
//   - ORDER BY Name with LIMIT 1. System Administrator after earlier Profile
//     queries in the transaction:
//     NATIVE profile-name-limit profile_default_order_variability/org.tsv:39 istest 68.0
//     and Analytics Cloud Integration User as the only query:
//     NATIVE profile-name-limit profile_limit_recheck/org.tsv:2 anonymous 62.0
//     Both values occur at 50.0 in one configuration:
//     NATIVE profile-name-limit standard_profile_inventory/limit-ordering-recheck.tsv:14 anonymous 50.0
//     NATIVE profile-name-limit standard_profile_inventory/limit-ordering-recheck.tsv:20 anonymous 50.0
//
// Rows without ORDER BY follow the creation order of a current Developer
// scratch org (profile_creation_order), and ORDER BY Name sorts the whole
// match before the window. The tests below prove the native variability from
// the rows and pin that behavior.

type profileOrderVariabilityRow struct {
	line        int
	api, route  string
	kind, entry string
	observation string
}

func readProfileOrderVariabilityRows(t *testing.T) []profileOrderVariabilityRow {
	t.Helper()
	rows := readProfileOrderTSV(t, filepath.Join("testdata", "conformance", "profile_default_order_variability", "org.tsv"))
	if len(rows) == 0 || strings.Join(rows[0], ",") != "api,route,case,entry,observation" {
		t.Fatalf("invalid profile order variability header: %v", rows)
	}
	out := make([]profileOrderVariabilityRow, 0, len(rows)-1)
	for i, row := range rows[1:] {
		if len(row) != 5 || !json.Valid([]byte(row[4])) {
			t.Fatalf("org.tsv:%d: invalid row %v", i+2, row)
		}
		out = append(out, profileOrderVariabilityRow{line: i + 2, api: row[0], route: row[1], kind: row[2], entry: row[3], observation: row[4]})
	}
	return out
}

func readProfileOrderTSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma, reader.LazyQuotes = '\t', true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func profileOrderSorted(names []string) []string {
	out := slices.Clone(names)
	slices.Sort(out)
	return out
}

// The unordered Standard-profile query returns the same profiles in different
// orders in different native orgs at the same API.
func TestProfileDefaultOrderNativeVariability(t *testing.T) {
	grid := map[string][]string{}
	for _, row := range readProfileOrderVariabilityRows(t) {
		if row.kind != "unordered_standard" {
			continue
		}
		var names []string
		if err := json.Unmarshal([]byte(row.observation), &names); err != nil {
			t.Fatalf("org.tsv:%d: %v", row.line, err)
		}
		grid[row.api] = names
	}
	if len(grid) != 19 {
		t.Fatalf("grid unordered APIs = %d, want 19 (50.0-68.0)", len(grid))
	}
	fresh := map[string][]string{}
	accountRows := readProfileOrderTSV(t, filepath.Join("testdata", "conformance", "standard_profile_account", "org.tsv"))
	for _, row := range accountRows[1:] {
		if len(row) != 4 || row[2] != "profile" {
			continue
		}
		var value map[string]any
		if err := json.Unmarshal([]byte(row[3]), &value); err != nil {
			t.Fatal(err)
		}
		fresh[row[0]] = append(fresh[row[0]], value["name"].(string))
	}
	distinct := map[string]bool{}
	for api, names := range grid {
		other, ok := fresh[api]
		if !ok {
			t.Fatalf("%s: no fresh-org observation", api)
		}
		if !reflect.DeepEqual(profileOrderSorted(names), profileOrderSorted(other)) {
			t.Errorf("%s: native profile sets differ: %v vs %v", api, names, other)
		}
		distinct[strings.Join(names, "|")] = true
		distinct[strings.Join(other, "|")] = true
	}
	if reflect.DeepEqual(grid["68.0"], fresh["68.0"]) || reflect.DeepEqual(fresh["62.0"], fresh["68.0"]) {
		t.Fatal("native rows no longer show differing unordered Profile orders at 68.0")
	}
	if len(distinct) < 3 {
		t.Fatalf("distinct native unordered orders = %d, want at least 3", len(distinct))
	}
}

// ORDER BY Name LIMIT 1 on Profile returned two different first rows at the
// same API, while the full sort, LIMIT 5 and DESC stayed fixed.
func TestProfileNameLimitNativeVariability(t *testing.T) {
	const admin, analytics = "System Administrator", "Analytics Cloud Integration User"
	firstByAPI := map[string]map[string]bool{}
	note := func(api, name string) {
		if firstByAPI[api] == nil {
			firstByAPI[api] = map[string]bool{}
		}
		firstByAPI[api][name] = true
	}
	var stable map[string]any
	for _, row := range readProfileOrderVariabilityRows(t) {
		switch row.kind {
		case "name_window":
			var value map[string]any
			if err := json.Unmarshal([]byte(row.observation), &value); err != nil {
				t.Fatal(err)
			}
			note(row.api, value["license"].([]any)[0].(string))
			fixed := map[string]any{"allCount": value["allCount"], "allFirst": value["allFirst"], "limit5": value["limit5"], "descending": value["descending"]}
			if stable == nil {
				stable = fixed
			} else if !reflect.DeepEqual(stable, fixed) {
				t.Errorf("org.tsv:%d: fixed Profile windows differ: %v vs %v", row.line, fixed, stable)
			}
		case "runas_limited":
			var value struct {
				Limited []map[string]string `json:"limited"`
			}
			if err := json.Unmarshal([]byte(row.observation), &value); err != nil || len(value.Limited) != 1 {
				t.Fatalf("org.tsv:%d: %v", row.line, row.observation)
			}
			note(row.api, value.Limited[0]["name"])
		}
	}
	for _, row := range readProfileOrderTSV(t, filepath.Join("testdata", "conformance", "profile_limit_recheck", "org.tsv"))[1:] {
		var value []map[string]string
		if err := json.Unmarshal([]byte(row[5]), &value); err != nil || len(value) != 1 {
			t.Fatalf("recheck row %v", row)
		}
		note(row[0], value[0]["name"])
	}
	for _, api := range []string{"62.0", "67.0"} {
		if !firstByAPI[api][admin] || !firstByAPI[api][analytics] {
			t.Errorf("%s: native ORDER BY Name LIMIT 1 first rows = %v, want both %q and %q", api, firstByAPI[api], admin, analytics)
		}
	}
	if stable["allCount"] != float64(38) || stable["descending"].([]any)[0] != "Work.com Only User" || stable["allFirst"].([]any)[0] != analytics {
		t.Errorf("fixed Profile windows = %v", stable)
	}
}

const profileOrderPinProbe = `@IsTest private class ProfileOrderPinTest {
    static String rows(List<Profile> records) {
        List<String> out = new List<String>();
        for (Profile p : records) out.add(p.Id + '=' + p.Name);
        return String.join(out, ';');
    }
    @IsTest static void typedUnordered() {
        System.assert(false, 'PIN|' + rows([SELECT Id, Name FROM Profile WHERE UserType = 'Standard']));
    }
    @IsTest static void dynamicUnordered() {
        System.assert(false, 'PIN|' + rows(Database.query('SELECT Id, Name FROM Profile WHERE UserType = \'Standard\'')));
    }
    @IsTest static void typedLimitOne() {
        System.assert(false, 'PIN|' + rows([SELECT Id, Name FROM Profile ORDER BY Name LIMIT 1]));
    }
    @IsTest static void dynamicLimitThree() {
        System.assert(false, 'PIN|' + rows(Database.query('SELECT Id, Name FROM Profile ORDER BY Name LIMIT 3')));
    }
    @IsTest static void afterFullSortLimitOne() {
        List<Profile> all = [SELECT Name FROM Profile ORDER BY Name];
        System.assert(false, 'PIN|' + rows([SELECT Id, Name FROM Profile ORDER BY Name LIMIT 1]));
    }
    static User standardUser() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        User u = new User(ProfileId = p.Id, Alias = 'pin', Email = 'pin@example.invalid', EmailEncodingKey = 'UTF-8',
            LastName = 'Pin', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', TimeZoneSidKey = 'America/Los_Angeles',
            UserName = 'profile.order.pin@example.invalid');
        insert u;
        return u;
    }
    @IsTest static void runAsWithSharing() {
        System.runAs(standardUser()) { System.assert(false, 'PIN|' + ProfileOrderPinWith.limited()); }
    }
    @IsTest static void runAsWithoutSharing() {
        System.runAs(standardUser()) { System.assert(false, 'PIN|' + ProfileOrderPinWithout.limited()); }
    }
}`

const profileOrderPinWith = `public with sharing class ProfileOrderPinWith {
    public static String limited() {
        Profile p = [SELECT Name, UserLicense.Name FROM Profile ORDER BY Name LIMIT 1];
        return p.Name + '/' + p.UserLicense.Name;
    }
}`

const profileOrderPinWithout = `public without sharing class ProfileOrderPinWithout {
    public static String limited() {
        Profile p = [SELECT Name, UserLicense.Name FROM Profile ORDER BY Name LIMIT 1];
        return p.Name + '/' + p.UserLicense.Name;
    }
}`

func runProfileOrderPinProbe(t *testing.T, api string) map[string]string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	for name, source := range map[string]string{"ProfileOrderPinTest": profileOrderPinProbe, "ProfileOrderPinWith": profileOrderPinWith, "ProfileOrderPinWithout": profileOrderPinWithout} {
		writeFile(t, filepath.Join(classes, name+".cls"), source)
		writeFile(t, filepath.Join(classes, name+".cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	}
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"ProfileOrderPinTest"}, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 {
		t.Fatalf("suites = %d: %+v", len(run.Suites), run.Summary())
	}
	out := map[string]string{}
	for _, c := range run.Suites[0].Cases {
		if c.Problem == nil {
			t.Fatalf("%s: no observation", c.MethodName)
		}
		_, payload, ok := strings.Cut(c.Problem.Message, "PIN|")
		if !ok {
			t.Fatalf("%s: %s", c.MethodName, c.Problem.Message)
		}
		out[c.MethodName] = payload
	}
	return out
}

func profileOrderPinRows(t *testing.T, payload string) (ids, names []string) {
	t.Helper()
	for _, part := range strings.Split(payload, ";") {
		id, name, ok := strings.Cut(part, "=")
		if !ok {
			t.Fatalf("bad row %q", part)
		}
		ids, names = append(ids, id), append(names, name)
	}
	return ids, names
}

// Typed and dynamic SOQL, a prior full sort in the transaction, and runAs with
// and without sharing. A window under a tenth of the rows follows the stored
// names (internal/soql/testdata/profile_stored_name_order/org.tsv, istest and
// anonymous 50.0-68.0, dynamic queries, administrator and runAs callers).
func TestProfileOrderMergeBasePins(t *testing.T) {
	var nativeSet []string
	for _, row := range readProfileOrderVariabilityRows(t) {
		if row.kind == "unordered_standard" && row.api == "68.0" {
			if err := json.Unmarshal([]byte(row.observation), &nativeSet); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			got := runProfileOrderPinProbe(t, api)
			for _, method := range []string{"typedUnordered", "dynamicUnordered"} {
				if _, names := profileOrderPinRows(t, got[method]); !reflect.DeepEqual(names, nativeSet) {
					t.Errorf("%s: profiles %v, native %v", method, names, nativeSet)
				}
			}
			const first = "System Administrator"
			for method, want := range map[string][]string{
				"typedLimitOne":         {first},
				"afterFullSortLimitOne": {first},
				"dynamicLimitThree":     {first, "Standard Platform User", "Analytics Cloud Integration User"},
			} {
				if _, names := profileOrderPinRows(t, got[method]); !reflect.DeepEqual(names, want) {
					t.Errorf("%s = %v, want %v", method, names, want)
				}
			}
			for _, method := range []string{"runAsWithSharing", "runAsWithoutSharing"} {
				if want := first + "/Salesforce"; got[method] != want {
					t.Errorf("%s = %q, want %q", method, got[method], want)
				}
			}
		})
	}
}
