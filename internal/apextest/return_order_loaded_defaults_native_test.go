package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const returnOrderLoadedDefaultsFixture = "testdata/conformance/return_order_loaded_defaults"

var returnOrderLoadedDefaultsClasses = []string{"RtoLoadedInsertTest", "RtoSeeAllTest", "RtoWithSharingSaver", "RtoWithoutSharingSaver"}

// Cells that stay at merge-base behavior. The native value differs, but the
// difference is outside this rule: the loaded default map of the objects and
// two validations that the rows show and Glade does not model. Each keeps its
// merge-base outcome so a later change has to replace the pin with the row.
func returnOrderLoadedDefaultsPinned(method, api string) (string, bool) {
	switch method {
	case "returnDefaults":
		// Native also loads IsDeleted, ShipmentType and Status. The
		// StatusCategory value is the one this rule needs.
		return "Fail System.AssertException: Assertion Failed: Expected: OwnerId=ID, Actual: OwnerId=ID,StatusCategory=Activated", true
	case "returnLineDefaults", "productItemDefaults", "returnLineLoaded":
		return "Pass", true
	case "campaignItemDefaults":
		return "Pass", api != "50.0"
	case "productItemLoadedEmpty":
		return "Pass", api != "67.0" && api != "68.0"
	}
	return "", false
}

func readReturnOrderLoadedDefaultsRows(t *testing.T) [][]string {
	t.Helper()
	f, err := os.Open(filepath.Join(returnOrderLoadedDefaultsFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	header := []string{"id", "api", "route", "compiled", "success", "outcome", "class_api", "trigger_api", "residue"}
	if len(rows) != 14 || !reflect.DeepEqual(rows[0], header) {
		t.Fatalf("org.tsv: got %d rows and header %q", len(rows), rows[0])
	}
	return rows
}

func writeReturnOrderLoadedDefaultsProject(t *testing.T, api, edition string, extra map[string]string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), fmt.Sprintf(`{"orgName":"Probe","edition":%q}`, edition))
	classes := filepath.Join("force-app", "main", "default", "classes")
	meta := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api)
	for _, class := range returnOrderLoadedDefaultsClasses {
		path := filepath.Join(classes, class+".cls")
		writeFile(t, filepath.Join(root, path), readFixtureFile(t, filepath.Join(returnOrderLoadedDefaultsFixture, path)))
		writeFile(t, filepath.Join(root, path+"-meta.xml"), meta)
	}
	for path, body := range extra {
		writeFile(t, filepath.Join(root, path), body)
	}
	return root
}

// runReturnOrderLoadedDefaultsClass returns each method as Pass or as Fail
// with its problem, in the native outcome format.
func runReturnOrderLoadedDefaultsClass(t *testing.T, root, class string) map[string]string {
	t.Helper()
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
	got := map[string]string{}
	for _, suite := range run.Suites {
		for _, tc := range suite.Cases {
			if tc.Problem == nil {
				got[tc.MethodName] = "Pass"
				continue
			}
			got[tc.MethodName] = "Fail " + tc.Problem.Type + ": " + tc.Problem.Message
		}
	}
	return got
}

func parseReturnOrderLoadedDefaultsOutcome(t *testing.T, outcome string) map[string]string {
	t.Helper()
	want := map[string]string{}
	for _, part := range strings.Split(outcome, "; ") {
		method, result, ok := strings.Cut(part, "=")
		if !ok || (result != "Pass" && !strings.HasPrefix(result, "Fail ")) {
			t.Fatalf("outcome part %q", part)
		}
		want[method] = result
	}
	return want
}

// NATIVE: testdata/conformance/return_order_loaded_defaults/org.tsv. A saved
// test in a plain Developer org that inserts a record loaded through
// newSObject(null, true) is denied at API 67 and 68 on the loaded read-only
// default (ReturnOrder.StatusCategory, ProductItem.IsProduct2Serialized,
// ProductServiceCampaignItem.StatusCategory). APIs 50 to 66 and anonymous
// Apex insert it. Explicit USER_MODE denies it at every API.
func TestReturnOrderLoadedDefaultsNativeConformance(t *testing.T) {
	rows := readReturnOrderLoadedDefaultsRows(t)
	for i, row := range rows[1:] {
		line := i + 2
		id, api, route, compiled, outcome := row[0], row[1], row[2], row[3], row[5]
		if compiled == "false" {
			// Source revision 1 at 50.0; line 13 repeats the API with the
			// committed source.
			if line != 2 || !strings.Contains(outcome, "Invalid type: ProductServiceCampaignItem") {
				t.Fatalf("org.tsv:%d unexpected compile failure %q", line, outcome)
			}
			continue
		}
		t.Run(fmt.Sprintf("line%d/%s/%s/%s", line, id, route, api), func(t *testing.T) {
			switch route {
			case "istest":
				class := map[string]string{"RtoLoadedInsert": "RtoLoadedInsertTest", "RtoSeeAll": "RtoSeeAllTest"}[id]
				if class == "" {
					t.Fatalf("unknown case %q", id)
				}
				got := runReturnOrderLoadedDefaultsClass(t, writeReturnOrderLoadedDefaultsProject(t, api, "Developer", nil), class)
				want := parseReturnOrderLoadedDefaultsOutcome(t, outcome)
				if len(got) != len(want) {
					t.Fatalf("methods: got %d, want %d (%v)", len(got), len(want), got)
				}
				methods := make([]string, 0, len(want))
				for method := range want {
					methods = append(methods, method)
				}
				sort.Strings(methods)
				for _, method := range methods {
					expected := want[method]
					if pinned, ok := returnOrderLoadedDefaultsPinned(method, api); ok {
						expected = pinned
					}
					if got[method] != expected {
						t.Errorf("%s:\n got  %s\n want %s", method, got[method], expected)
					}
				}
			case "anonymous":
				root := writeReturnOrderLoadedDefaultsProject(t, api, "Developer", nil)
				source := readFixtureFile(t, filepath.Join(returnOrderLoadedDefaultsFixture, "anonymous.apex"))
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				index := loadTestIndex(t, root)
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				result, err := runner.newMachine().Execute(program)
				if err != nil {
					t.Fatal(err)
				}
				var observed []string
				for _, line := range result.Debug {
					if strings.HasPrefix(line, "OBS ") {
						observed = append(observed, line)
					}
				}
				if len(observed) != 2 {
					t.Fatalf("debug = %q", result.Debug)
				}
				// Native anonymous Apex also loads IsDeleted, ShipmentType,
				// Status and StatusCategory; the default map stays at merge base.
				if observed[0] != "OBS defaults AccountId,OwnerId" {
					t.Errorf("defaults: got %q", observed[0])
				}
				native := strings.Split(outcome, ";")
				if len(native) != 2 || observed[1] != native[1] {
					t.Errorf("insert: got %q, native %q", observed[1], outcome)
				}
			default:
				t.Fatalf("unknown route %q", route)
			}
		})
	}
}

const returnOrderLoadedWideningFixture = "testdata/conformance/return_order_loaded_widening"

// writeReturnOrderLoadedWideningProject writes the test classes at api and the
// relay copies <Relay>_<NN> at their own APIs, as the capture ran them.
func writeReturnOrderLoadedWideningProject(t *testing.T, api string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"orgName":"Probe","edition":"Developer"}`)
	classes := filepath.Join("force-app", "main", "default", "classes")
	meta := func(version string) string {
		return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, version)
	}
	for _, class := range []string{"RtwWideningTest", "RtwSeeAllTest", "RtwCatalogTest"} {
		path := filepath.Join(classes, class+".cls")
		writeFile(t, filepath.Join(root, path), readFixtureFile(t, filepath.Join(returnOrderLoadedWideningFixture, path)))
		writeFile(t, filepath.Join(root, path+"-meta.xml"), meta(api))
	}
	for _, class := range []string{"RtwRelay", "RtwCatalogRelay"} {
		relay := readFixtureFile(t, filepath.Join(returnOrderLoadedWideningFixture, classes, class+".cls"))
		for _, version := range []string{"50", "60", "66", "67", "68"} {
			name := class + "_" + version
			path := filepath.Join(classes, name+".cls")
			writeFile(t, filepath.Join(root, path), strings.ReplaceAll(relay, class, name))
			writeFile(t, filepath.Join(root, path+"-meta.xml"), meta(version+".0"))
		}
	}
	return root
}

// NATIVE: testdata/conformance/return_order_loaded_widening/org.tsv. The rows
// settle the widening axes of the ReturnOrder rule, and every cell agrees
// with Glade:
//   - relay chain: the insert is denied when the class that runs the DML is at
//     API 67 or 68, whatever API loaded the record (relaySave, relayLoad);
//   - same-user runAs: a record loaded inside the block carries
//     StatusCategory=Activated, its default-mode insert follows the DML API,
//     and USER_MODE denies it at every API (runAsLoaded, runAsUserMode);
//   - SeeAllData=true: the loaded value and the USER_MODE denial at every API
//     (seeAllDefaults, seeAllUserMode);
//   - row count: three loaded rows and mixed loaded and plain lists fail whole
//     at 67 and 68, and Database.insert(rows, false) fails only the loaded row
//     (threeRows, mixedLoadedFirst, mixedPlainFirst, mixedPartial);
//   - ProductItem and ProductServiceCampaignItem (RtwCatalogTest): the API of
//     the class that runs a default-mode insert decides the denial. A record
//     loaded below API 67 is denied when a 67 or 68 class inserts it, and a
//     record a 50-66 test loads is denied by a 67 or 68 saver. Three rows and
//     the loaded row of a partial insert are denied at 67 and 68.
//
// The RtwCatalogTest ProductItem methods reuse one Product2 and Location, so
// native reports DUPLICATE_VALUE on Product2Id for a second saved ProductItem.
// Glade has no ProductItem uniqueness rule and keeps its merge-base result
// there: the row saves. returnOrderLoadedWideningGladeOutcome maps only that
// token, in that class.
//
// NATIVE return-order-loaded-relay-rows return_order_loaded_widening/org.tsv:2 istest 50.0
// NATIVE return-order-loaded-relay-rows return_order_loaded_widening/org.tsv:3 istest 60.0
// NATIVE return-order-loaded-relay-rows return_order_loaded_widening/org.tsv:4 istest 66.0
// NATIVE return-order-loaded-relay-rows return_order_loaded_widening/org.tsv:5 istest 67.0
// NATIVE return-order-loaded-relay-rows return_order_loaded_widening/org.tsv:6 istest 68.0
// NATIVE return-order-loaded-seealldata return_order_loaded_widening/org.tsv:7 istest 50.0
// NATIVE return-order-loaded-seealldata return_order_loaded_widening/org.tsv:8 istest 60.0
// NATIVE return-order-loaded-seealldata return_order_loaded_widening/org.tsv:9 istest 66.0
// NATIVE return-order-loaded-seealldata return_order_loaded_widening/org.tsv:10 istest 67.0
// NATIVE return-order-loaded-seealldata return_order_loaded_widening/org.tsv:11 istest 68.0
// NATIVE catalog-loaded-dml-api return_order_loaded_widening/org.tsv:12 istest 50.0
// NATIVE catalog-loaded-dml-api return_order_loaded_widening/org.tsv:13 istest 60.0
// NATIVE catalog-loaded-dml-api return_order_loaded_widening/org.tsv:14 istest 66.0
// NATIVE catalog-loaded-dml-api return_order_loaded_widening/org.tsv:15 istest 67.0
// NATIVE catalog-loaded-dml-api return_order_loaded_widening/org.tsv:16 istest 68.0
func TestReturnOrderLoadedDefaultsWideningNativeConformance(t *testing.T) {
	f, err := os.Open(filepath.Join(returnOrderLoadedWideningFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	header := []string{"id", "api", "route", "compiled", "success", "outcome", "class_api", "trigger_api", "residue"}
	if len(rows) != 16 || !reflect.DeepEqual(rows[0], header) {
		t.Fatalf("org.tsv: got %d rows and header %q", len(rows), rows[0])
	}
	for i, row := range rows[1:] {
		line := i + 2
		id, api, route, compiled, outcome := row[0], row[1], row[2], row[3], row[5]
		t.Run(fmt.Sprintf("line%d/%s/%s/%s", line, id, route, api), func(t *testing.T) {
			class := map[string]string{"RtwWidening": "RtwWideningTest", "RtwSeeAll": "RtwSeeAllTest", "RtwCatalog": "RtwCatalogTest"}[id]
			if class == "" || route != "istest" || compiled != "true" {
				t.Fatalf("unexpected row %q", row)
			}
			got := runReturnOrderLoadedDefaultsClass(t, writeReturnOrderLoadedWideningProject(t, api), class)
			want := parseReturnOrderLoadedDefaultsOutcome(t, outcome)
			if len(got) != len(want) {
				t.Fatalf("methods: got %d, want %d (%v)", len(got), len(want), got)
			}
			for method, expected := range want {
				if class == "RtwCatalogTest" {
					expected = returnOrderLoadedWideningGladeOutcome(method, expected)
				}
				if got[method] != expected {
					t.Errorf("%s:\n got  %s\n want %s", method, got[method], expected)
				}
			}
		})
	}
}

// returnOrderLoadedWideningGladeOutcome replaces the native ProductItem
// DUPLICATE_VALUE result with the merge-base Glade result for that save, and
// turns the outcome into Pass when the rest then equals the assertion.
func returnOrderLoadedWideningGladeOutcome(method, outcome string) string {
	const duplicate = "DUPLICATE_VALUE|Product2Id"
	const prefix = "Fail System.AssertException: Assertion Failed: Expected: "
	if !strings.HasPrefix(outcome, prefix) || !strings.Contains(outcome, duplicate) {
		return outcome
	}
	expected, actual, ok := strings.Cut(strings.TrimPrefix(outcome, prefix), ", Actual: ")
	if !ok {
		return outcome
	}
	switch method {
	case "itemThreeRows":
		actual = strings.ReplaceAll(actual, duplicate, "OK 3")
	case "itemMixedPartial":
		actual = strings.ReplaceAll(actual, duplicate, "OK")
	case "itemRelaySave", "itemRelayLoad":
		actual = strings.ReplaceAll(actual, duplicate, "OK 1")
	default:
		return outcome
	}
	if actual == expected {
		return "Pass"
	}
	return prefix + expected + ", Actual: " + actual
}

// Routes with no native row keep merge-base behavior: a loaded record
// inserted from a trigger, inside runAs for another user, a loaded ProductItem
// under explicit USER_MODE below API 67, and a saved test outside the
// Developer edition.
func TestReturnOrderLoadedDefaultsUncapturedRoutes(t *testing.T) {
	const trigger = `trigger RtoAccountTrigger on Account (after insert) {
    SObject row = Schema.getGlobalDescribe().get('ReturnOrder').newSObject(null, true);
    row.put('AccountId', Trigger.new[0].Id);
    insert row;
}`
	const triggerMeta = `<?xml version="1.0" encoding="UTF-8"?>
<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>68.0</apiVersion><status>Active</status></ApexTrigger>`
	const triggerTest = `@IsTest
private class RtoTriggerTest {
    @IsTest static void loadedInTrigger() {
        insert new Account(Name = 'Rto');
        System.assertEquals(1, [SELECT COUNT() FROM ReturnOrder]);
    }
}`
	const classMeta = `<?xml version="1.0" encoding="UTF-8"?>
<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>`
	t.Run("trigger", func(t *testing.T) {
		root := writeReturnOrderLoadedDefaultsProject(t, "68.0", "Developer", map[string]string{
			"force-app/main/default/triggers/RtoAccountTrigger.trigger":          trigger,
			"force-app/main/default/triggers/RtoAccountTrigger.trigger-meta.xml": triggerMeta,
			"force-app/main/default/classes/RtoTriggerTest.cls":                  triggerTest,
			"force-app/main/default/classes/RtoTriggerTest.cls-meta.xml":         classMeta,
		})
		got := runReturnOrderLoadedDefaultsClass(t, root, "RtoTriggerTest")
		if got["loadedInTrigger"] != "Pass" {
			t.Fatalf("loadedInTrigger: %s", got["loadedInTrigger"])
		}
	})
	const otherUserTest = `@IsTest
private class RtoOtherUserTest {
    @IsTest static void loadedInOtherRunAs() {
        Profile standard = [SELECT Id FROM Profile WHERE Name = 'Standard User'];
        User other = new User(Alias = 'rto', Email = 'rto@example.invalid', EmailEncodingKey = 'UTF-8',
            LastName = 'Rto', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = standard.Id,
            TimeZoneSidKey = 'GMT', Username = 'rto' + System.now().getTime() + '@example.invalid');
        insert other;
        Account account = new Account(Name = 'Rto');
        insert account;
        SObject row = Schema.getGlobalDescribe().get('ReturnOrder').newSObject(null, true);
        row.put('AccountId', account.Id);
        String obs;
        System.runAs(other) {
            try { insert row; obs = 'OK'; } catch (DmlException error) { obs = error.getDmlType(0) + '|' + String.join(error.getDmlFieldNames(0), ','); }
        }
        System.assertEquals('OK', obs);
    }
}`
	t.Run("otherRunAsUser", func(t *testing.T) {
		root := writeReturnOrderLoadedDefaultsProject(t, "68.0", "Developer", map[string]string{
			"force-app/main/default/classes/RtoOtherUserTest.cls":          otherUserTest,
			"force-app/main/default/classes/RtoOtherUserTest.cls-meta.xml": classMeta,
		})
		got := runReturnOrderLoadedDefaultsClass(t, root, "RtoOtherUserTest")
		if got["loadedInOtherRunAs"] != "Pass" {
			t.Fatalf("loadedInOtherRunAs: %s", got["loadedInOtherRunAs"])
		}
	})
	const userModeTest = `@IsTest
private class RtoUserModeTest {
    @IsTest static void productItemUserMode() {
        Product2 product = new Product2(Name = 'Rto');
        insert product;
        Schema.Location place = new Schema.Location(Name = 'Rto', IsInventoryLocation = true);
        insert place;
        SObject row = Schema.getGlobalDescribe().get('ProductItem').newSObject(null, true);
        row.put('Product2Id', product.Id);
        row.put('LocationId', place.Id);
        row.put('QuantityOnHand', 1);
        String obs;
        try { Database.insert(row, AccessLevel.USER_MODE); obs = 'OK'; } catch (DmlException error) { obs = error.getDmlType(0) + '|' + String.join(error.getDmlFieldNames(0), ','); }
        System.assertEquals('OK', obs);
    }
}`
	t.Run("productItemUserModeAt66", func(t *testing.T) {
		root := writeReturnOrderLoadedDefaultsProject(t, "66.0", "Developer", map[string]string{
			"force-app/main/default/classes/RtoUserModeTest.cls":          userModeTest,
			"force-app/main/default/classes/RtoUserModeTest.cls-meta.xml": strings.ReplaceAll(classMeta, "68.0", "66.0"),
		})
		got := runReturnOrderLoadedDefaultsClass(t, root, "RtoUserModeTest")
		if got["productItemUserMode"] != "Pass" {
			t.Fatalf("productItemUserMode: %s", got["productItemUserMode"])
		}
	})
	t.Run("enterprise", func(t *testing.T) {
		root := writeReturnOrderLoadedDefaultsProject(t, "68.0", "Enterprise", nil)
		got := runReturnOrderLoadedDefaultsClass(t, root, "RtoLoadedInsertTest")
		for _, method := range []string{"returnLoadedOne", "returnLoadedRunAs", "returnLoadedWithSharing"} {
			if got[method] != "Pass" {
				t.Errorf("%s: %s", method, got[method])
			}
		}
	})
}
