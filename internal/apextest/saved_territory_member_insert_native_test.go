package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

// The probes assert INVALID_FIELD. Preserve a failed native assertion too,
// including the DML status it actually observed.
// NATIVE territory-date-range internal/apextest/testdata/conformance/saved_territory_member_insert/org.tsv:2-4 istest 62,67,68
// NATIVE territory-missing-start internal/apextest/testdata/conformance/saved_territory_member_insert/org.tsv:5-7 istest 62,67,68
// NATIVE territory-before-insert internal/apextest/testdata/conformance/saved_territory_member_insert/org.tsv:8 istest 68
// NATIVE territory-callback internal/apextest/testdata/conformance/saved_territory_member_insert/org.tsv:9 istest 68
// NATIVE territory-with-sharing internal/apextest/testdata/conformance/saved_territory_member_insert/org.tsv:10-12 istest 62,67,68
// NATIVE territory-null-resource internal/apextest/testdata/conformance/saved_territory_member_insert/org.tsv:13-15 istest 62,67,68
func TestSavedTerritoryMemberInsertNative(t *testing.T) {
	replaySavedTerritoryMemberNative(t, "testdata/conformance/saved_territory_member_insert", 14, true, false, nil)
}

// Field input errors on the member precede the inactive territory. Reversed
// dates, a later row of an active territory and a flow-assigned territory
// keep the inactive-territory result.
// NATIVE territory-latitude-range internal/apextest/testdata/conformance/saved_territory_member_field_order/org.tsv:2-4 istest 62,67,68
// NATIVE territory-lookup-type internal/apextest/testdata/conformance/saved_territory_member_field_order/org.tsv:5-7 istest 62,67,68
// NATIVE territory-restricted-picklist internal/apextest/testdata/conformance/saved_territory_member_field_order/org.tsv:8-10 istest 62,67,68
// NATIVE territory-reversed-dates internal/apextest/testdata/conformance/saved_territory_member_field_order/org.tsv:11-13 istest 62,67,68
// NATIVE territory-mixed-rows internal/apextest/testdata/conformance/saved_territory_member_field_order/org.tsv:14-16 istest 62,67,68
// NATIVE territory-before-save-flow internal/apextest/testdata/conformance/saved_territory_member_field_order/org.tsv:17 istest 68
func TestSavedTerritoryMemberFieldOrderNative(t *testing.T) {
	replaySavedTerritoryMemberNative(t, "testdata/conformance/saved_territory_member_field_order", 16, false, false, nil)
}

// The field checks cover both coordinate bounds and signs, the documented
// TerritoryType codes, other restricted picklists and lookups, later rows,
// with sharing and a flow-assigned territory. In one row a restricted picklist
// precedes coordinates, and coordinates precede a lookup of the wrong type.
// NATIVE territory-coordinate-bounds internal/apextest/testdata/conformance/saved_territory_member_field_errors/org.tsv:2-4 istest 62,67,68
// NATIVE territory-type-value-set internal/apextest/testdata/conformance/saved_territory_member_field_errors/org.tsv:5-7 istest 62,67,68
// NATIVE territory-other-field-errors internal/apextest/testdata/conformance/saved_territory_member_field_errors/org.tsv:8-10 istest 62,67,68
// NATIVE territory-several-field-errors internal/apextest/testdata/conformance/saved_territory_member_field_errors/org.tsv:11-13 istest 62,67,68
// NATIVE territory-field-error-later-row internal/apextest/testdata/conformance/saved_territory_member_field_errors/org.tsv:14-16 istest 62,67,68
// NATIVE territory-field-error-origin internal/apextest/testdata/conformance/saved_territory_member_field_errors/org.tsv:17-19 istest 62,67,68
func TestSavedTerritoryMemberFieldErrorsNative(t *testing.T) {
	replaySavedTerritoryMemberNative(t, "testdata/conformance/saved_territory_member_field_errors", 18, false, false, nil)
}

// A TerritoryType value outside its codes precedes a Latitude error of either
// sign, with or without a longitude, operating hours, reversed dates or a bad
// GeocodeAccuracy, and an OperatingHoursId type error with reversed dates or a
// TravelModeId type error. Without the type error, OperatingHoursId precedes
// TravelModeId.
// NATIVE territory-type-precedence-values internal/apextest/testdata/conformance/saved_territory_member_type_precedence/org.tsv:2-4 istest 62,67,68
// NATIVE territory-type-lookup-pair internal/apextest/testdata/conformance/saved_territory_member_type_precedence/org.tsv:5-7 istest 62,67,68
func TestSavedTerritoryMemberTypePrecedenceNative(t *testing.T) {
	replaySavedTerritoryMemberNative(t, "testdata/conformance/saved_territory_member_type_precedence", 6, false, false, nil)
}

// The type precedence holds on every captured route: with sharing, the
// second of two rows, three rows, a before-save flow origin, a callback
// through a non-test relay, a non-test class at the test's API running the
// insert, a dynamic SObject and System.runAs of the running user.
// NATIVE territory-type-precedence-routes internal/apextest/testdata/conformance/saved_territory_member_type_routes/org.tsv:2-4 istest 62,67,68
func TestSavedTerritoryMemberTypePrecedenceRoutesNative(t *testing.T) {
	replaySavedTerritoryMemberNative(t, "testdata/conformance/saved_territory_member_type_routes", 3, false, true, nil)
}

// Two after-save flows set AccountId and ReportsToId to a User id in both
// assignment orders. Both report Account ID.
// NATIVE flow-create-lookup-order internal/apextest/testdata/conformance/flow_create_lookup_order/org.tsv:2-4 istest 62,67,68
func TestFlowCreateLookupOrderNative(t *testing.T) {
	replaySavedTerritoryMemberNative(t, "testdata/conformance/flow_create_lookup_order", 3, false, false, nil)
}

// The whole territory rule, field input errors and then the inactive
// territory, holds in a with sharing or two-hop non-test writer, for a plain
// row in a non-test writer or in runAs, in nested runAs, in a writer inside
// runAs and in runAs of another administrator.
// NATIVE territory-member-route-edges internal/apextest/testdata/conformance/saved_territory_member_route_edges/org.tsv:2-4 istest 62,67,68
func TestSavedTerritoryMemberRouteEdgesNative(t *testing.T) {
	replaySavedTerritoryMemberNative(t, "testdata/conformance/saved_territory_member_route_edges", 3, false, true, nil)
}

// Adjacent APIs and the runAs and writer matrix apply the whole rule in the
// test class, in runAs of the running user and in a without sharing non-test
// writer, for 2 and 3 rows, a dynamic SObject and a before-save flow origin.
// In runAs of a Standard User the rule applies at 62. At 67 and 68 that cell
// throws System.TypeException. Glade does not model it and keeps the missing
// resource, so the replay skips those two cells there and claims nothing for
// them.
// NATIVE territory-member-route-adjacent internal/apextest/testdata/conformance/saved_territory_member_route_matrix/org.tsv:2-4 istest 61,63,66
// NATIVE territory-member-route-matrix internal/apextest/testdata/conformance/saved_territory_member_route_matrix/org.tsv:5-7 istest 62,67,68
func TestSavedTerritoryMemberRouteMatrixNative(t *testing.T) {
	unmodeled := []string{"standardtyped", "standardplain"}
	replaySavedTerritoryMemberNative(t, "testdata/conformance/saved_territory_member_route_matrix", 6, false, true,
		map[string][]string{"MemberRouteMatrix@67.0": unmodeled, "MemberRouteMatrix@68.0": unmodeled})
}

// In runAs of a Standard User at every API from 50 to 66 the whole rule
// applies in the test class and in non-test classes with and without sharing
// (this fixture shows 62; saved_territory_member_route_grid shows the rest). At 67 and
// 68, with no flow deployed, every cell throws System.TypeException "DML operation INSERT not
// allowed on ServiceTerritoryMember". Glade grants that user create on the
// object, and no row shows the user's describe, so Glade keeps the missing
// resource there. The replay skips those cells and claims nothing for them.
// NATIVE territory-member-standard-user internal/apextest/testdata/conformance/saved_territory_member_standard_user/org.tsv:2 istest 62
// NATIVE territory-member-standard-adjacent internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:9-11 istest 61,63,66
func TestSavedTerritoryMemberStandardUserNative(t *testing.T) {
	denied := []string{"writertyped", "writerplain", "testtyped", "sharedtyped"}
	replaySavedTerritoryMemberNative(t, "testdata/conformance/saved_territory_member_standard_user", 3, false, true,
		map[string][]string{"StdMemberHigh@67.0": denied, "StdMemberHigh@68.0": denied})
}

// Every API from 50 to 68 applies the whole rule in runAs and in a non-test
// writer at the test's API, as the administrator. A Standard User gets it at
// every API from 50 to 66. Each captured cell cites its row. A writer at
// another API and a Standard User at 67 or 68 have no row that Glade models and
// keep the merge-base missing resource. Source below 50.0 runs at 50.0.
// NATIVE territory-member-route-far internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:5-7 istest 60,64,65
// NATIVE territory-member-standard-adjacent internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:9-11 istest 61,63,66
// NATIVE territory-member-standard-far internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:18-20 istest 60,64,65
// NATIVE territory-member-low-grid internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:21-22 istest 58,59
// NATIVE territory-member-below-grid internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:25-27 istest 50,55,57
func TestSavedTerritoryMemberInputRouteBoundaries(t *testing.T) {
	const missing = `'0=REQUIRED_FIELD_MISSING/ServiceResourceId;'`
	const typeErr = `'0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType;'`
	const inactive = `'0=INVALID_FIELD/ServiceTerritoryId;'`
	const standard = `Profile standard = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
			User other = new User(Alias='mbrs', Email='member.standard@example.com', EmailEncodingKey='UTF-8', LastName='Standard', LanguageLocaleKey='en_US',
				LocaleSidKey='en_US', ProfileId=standard.Id, TimeZoneSidKey='America/Los_Angeles', UserName='member.standard@example.com.invalid');
			`
	cases := []struct {
		name, api, writerAPI, body string
	}{
		// Captured cells, as controls for the boundaries below.
		{"runAs of the running user", "68.0", "68.0", `System.runAs(new User(Id=UserInfo.getUserId())) { observed = attempt(typed(zone)); }
			System.assertEquals(` + typeErr + `, observed);`},
		{"non-test class at the test API", "68.0", "68.0", `System.assertEquals(` + typeErr + `, MemberWriter.direct(typed(zone)));`},
		{"standard user in a without sharing writer at 62", "62.0", "62.0", standard + `System.runAs(other) { observed = MemberWriter.direct(typed(zone)); }
			System.assertEquals(` + typeErr + `, observed);`},
		// Captured by saved_territory_member_route_grid/org.tsv:5-7 and 9-11.
		{"runAs at 60", "60.0", "60.0", `System.runAs(new User(Id=UserInfo.getUserId())) { observed = attempt(typed(zone)); }
			System.assertEquals(` + typeErr + `, observed);`},
		{"plain row in runAs at 65", "65.0", "65.0", `System.runAs(new User(Id=UserInfo.getUserId())) { observed = attempt(plain(zone)); }
			System.assertEquals(` + inactive + `, observed);`},
		{"non-test class at 64", "64.0", "64.0", `System.assertEquals(` + typeErr + `, MemberWriter.direct(typed(zone)));`},
		{"standard user in the test class at 61", "61.0", "61.0", standard + `System.runAs(other) { observed = attempt(typed(zone)); }
			System.assertEquals(` + typeErr + `, observed);`},
		{"standard user plain row in the test class at 66", "66.0", "66.0", standard + `System.runAs(other) { observed = attempt(plain(zone)); }
			System.assertEquals(` + inactive + `, observed);`},
		{"standard user in a with sharing writer at 63", "63.0", "63.0", standard + `System.runAs(other) { observed = MemberSharedWriter.direct(typed(zone)); }
			System.assertEquals(` + typeErr + `, observed);`},
		// Captured by saved_territory_member_route_grid/org.tsv:18-27.
		{"standard user in the test class at 60", "60.0", "60.0", standard + `System.runAs(other) { observed = attempt(typed(zone)); }
			System.assertEquals(` + typeErr + `, observed);`},
		{"standard user in a without sharing writer at 64", "64.0", "64.0", standard + `System.runAs(other) { observed = MemberWriter.direct(typed(zone)); }
			System.assertEquals(` + typeErr + `, observed);`},
		{"standard user in a with sharing writer at 65", "65.0", "65.0", standard + `System.runAs(other) { observed = MemberSharedWriter.direct(plain(zone)); }
			System.assertEquals(` + inactive + `, observed);`},
		{"runAs at 59", "59.0", "59.0", `System.runAs(new User(Id=UserInfo.getUserId())) { observed = attempt(typed(zone)); }
			System.assertEquals(` + typeErr + `, observed);`},
		{"non-test class at 58", "58.0", "58.0", `System.assertEquals(` + inactive + `, MemberSharedWriter.direct(plain(zone)));`},
		{"standard user in a without sharing writer at 59", "59.0", "59.0", standard + `System.runAs(other) { observed = MemberWriter.direct(plain(zone)); }
			System.assertEquals(` + inactive + `, observed);`},
		{"plain row in runAs at 50", "50.0", "50.0", `System.runAs(new User(Id=UserInfo.getUserId())) { observed = attempt(plain(zone)); }
			System.assertEquals(` + inactive + `, observed);`},
		{"non-test class at 57", "57.0", "57.0", `System.assertEquals(` + typeErr + `, MemberWriter.direct(typed(zone)));`},
		{"standard user in the test class at 55", "55.0", "55.0", standard + `System.runAs(other) { observed = attempt(typed(zone)); }
			System.assertEquals(` + typeErr + `, observed);`},
		// Uncaptured cells keep the merge base.
		{"non-test class at another API", "68.0", "62.0", `System.assertEquals(` + missing + `, MemberWriter.direct(typed(zone)));`},
		{"plain row in a non-test class at another API", "68.0", "62.0", `System.assertEquals(` + missing + `, MemberWriter.direct(plain(zone)));`},
		// Source below 50.0 runs at 50.0 (docs/RELEASE_POLICY.md).
		{"runAs below the captured APIs", "49.0", "49.0", `System.runAs(new User(Id=UserInfo.getUserId())) { observed = attempt(typed(zone)); }
			System.assertEquals(` + typeErr + `, observed);`},
		{"non-test class below the captured APIs", "49.0", "49.0", `System.assertEquals(` + inactive + `, MemberWriter.direct(plain(zone)));`},
		{"standard user below the captured APIs", "49.0", "49.0", standard + `System.runAs(other) { observed = attempt(typed(zone)); }
			System.assertEquals(` + typeErr + `, observed);`},
		{"standard user in a without sharing writer at 67", "67.0", "67.0", standard + `System.runAs(other) { observed = MemberWriter.direct(typed(zone)); }
			System.assertEquals(` + missing + `, observed);`},
		{"minimum access user in a without sharing writer at 62", "62.0", "62.0", strings.Replace(standard, "'Standard User'", "'Minimum Access - Salesforce'", 1) +
			`System.runAs(other) { observed = MemberWriter.direct(typed(zone)); }
			System.assertEquals(` + missing + `, observed);`},
		{"de_DE standard user in a without sharing writer at 62", "62.0", "62.0", strings.Replace(standard, "LocaleSidKey='en_US'", "LocaleSidKey='de_DE'", 1) +
			`System.runAs(other) { observed = MemberWriter.direct(typed(zone)); }
			System.assertEquals(` + missing + `, observed);`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+c.api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
			classes := filepath.Join(root, "force-app/main/default/classes")
			writeFile(t, filepath.Join(classes, "MemberRoutes.cls"), `@IsTest
private with sharing class MemberRoutes {
	static String attempt(List<SObject> rows) {
		String observed = '';
		try { insert rows; observed = 'SUCCESS'; }
		catch (DmlException failure) { observed = MemberWriter.format(failure); }
		return observed;
	}
	static List<SObject> plain(Id zone) {
		return new List<SObject>{new ServiceTerritoryMember(ServiceTerritoryId=zone, EffectiveStartDate=System.now())};
	}
	static List<SObject> typed(Id zone) {
		return new List<SObject>{new ServiceTerritoryMember(ServiceTerritoryId=zone, EffectiveStartDate=System.now(), TerritoryType='Unknown', Latitude=95, Longitude=0)};
	}
	@IsTest static void probe() {
		OperatingHours hours = new OperatingHours(Name='Local', TimeZone='America/Los_Angeles');
		insert hours;
		ServiceTerritory territory = new ServiceTerritory(Name='Cove', OperatingHoursId=hours.Id);
		insert territory;
		Id zone = territory.Id;
		String observed;
		`+c.body+`
	}
}`)
			writeFile(t, filepath.Join(classes, "MemberRoutes.cls-meta.xml"), gapClassMeta(c.api))
			writeFile(t, filepath.Join(classes, "MemberWriter.cls"), `public without sharing class MemberWriter {
	public static String direct(List<SObject> rows) {
		try { insert rows; return 'SUCCESS'; }
		catch (DmlException failure) { return format(failure); }
	}
	public static String format(DmlException failure) {
		String observed = '';
		for (Integer i = 0; i < failure.getNumDml(); i++) {
			observed += failure.getDmlIndex(i) + '=' + String.valueOf(failure.getDmlType(i)) + '/' + String.join(failure.getDmlFieldNames(i), ',') + ';';
		}
		return observed;
	}
}`)
			writeFile(t, filepath.Join(classes, "MemberWriter.cls-meta.xml"), gapClassMeta(c.writerAPI))
			writeFile(t, filepath.Join(classes, "MemberSharedWriter.cls"), `public with sharing class MemberSharedWriter {
	public static String direct(List<SObject> rows) {
		try { insert rows; return 'SUCCESS'; }
		catch (DmlException failure) { return MemberWriter.format(failure); }
	}
}`)
			writeFile(t, filepath.Join(classes, "MemberSharedWriter.cls-meta.xml"), gapClassMeta(c.writerAPI))
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"MemberRoutes"}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			if run.Summary().Passed != 1 {
				t.Fatalf("route boundary: %+v", run.Suites)
			}
		})
	}
}

// The administrator applies the whole rule at 61, 63 and 66 for field rules
// in the test class and for runAs, non-test writers with and without sharing,
// a two-hop relay, nested runAs, runAs of another administrator, 2 and 3
// rows, a dynamic SObject, a before-save flow, a Contact trigger origin and an
// explicit null resource. At 60, 64 and 65 it applies on the same routes and
// field rules. At 58 and 59, and at 50, 55 and 57, it applies in the test
// class, inside runAs and in both writers. A Standard User gets it at 61, 62,
// 63 and 66 in the test class and in non-test writers, for 2 and 3 rows, a
// dynamic SObject, a flow, a relay, nesting either way and a trigger origin;
// at 58, 59, 60, 64 and 65 in the test class, both writers, a relay, 2 rows,
// a dynamic SObject, a flow and a null resource; and at 50, 55 and 57 in the
// test class.
// NATIVE territory-member-route-adjacent-grid internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:2-4 istest 61,63,66
// NATIVE territory-member-route-far internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:5-7 istest 60,64,65
// NATIVE territory-member-standard-grid internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:8 istest 62
// NATIVE territory-member-standard-adjacent internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:9-11 istest 61,63,66
// NATIVE territory-member-far-routes internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:12-14 istest 60,64,65
// NATIVE territory-member-standard-routes internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:15-17 istest 61,63,66
// NATIVE territory-member-standard-far internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:18-20 istest 60,64,65
// NATIVE territory-member-low-grid internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:21-22 istest 58,59
// NATIVE territory-member-standard-low internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:23-24 istest 58,59
// NATIVE territory-member-below-grid internal/apextest/testdata/conformance/saved_territory_member_route_grid/org.tsv:25-27 istest 50,55,57
func TestSavedTerritoryMemberRouteGridNative(t *testing.T) {
	replaySavedTerritoryMemberNative(t, "testdata/conformance/saved_territory_member_route_grid", 26, true, true, nil)
}

// replaySavedTerritoryMemberNative runs each captured probe at its API. A
// fixture with a trigger records the trigger API; one without records n/a.
// With copies, every class and trigger in the fixture runs at the row's API,
// as the per-version copies of a rename-mode capture and the per-API deploys
// of a phase-mode capture did. unmodeled names, per
// id@api, the probe cells whose native result Glade does not model; the
// comparison drops them from both Actual texts.
func replaySavedTerritoryMemberNative(t *testing.T, fixture string, want int, trigger, copies bool, unmodeled map[string][]string) {
	t.Helper()
	sources := make(map[string]string)
	for _, probe := range readReleaseGateTSV(t, fixture+"/cases.tsv", "id,route,source,apis") {
		if probe[1] != "istest" {
			t.Fatalf("unexpected probe route %q", probe[1])
		}
		for _, api := range strings.Fields(probe[3]) {
			sources[probe[0]+"@"+api] = probe[2]
		}
	}
	rows := readReleaseGateTSV(t, fixture+"/org.tsv", "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if len(rows) != want {
		t.Fatalf("got %d native observations, want %d", len(rows), want)
	}
	for i, row := range rows {
		id, api := row[0], row[1]
		key := id + "@" + api
		source, ok := sources[key]
		triggerAPI := "n/a"
		if trigger {
			triggerAPI = api
		}
		if !ok || row[2] != "istest" || row[3] != "true" || row[6] != api || row[7] != triggerAPI || row[8] != "n/a" {
			t.Fatalf("unexpected or duplicate observation on line %d: %q", i+2, row)
		}
		delete(sources, key)
		t.Run(key, func(t *testing.T) {
			t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d istest %s", id, fixture, i+2, api)
			root := t.TempDir()
			if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(fixture+"/force-app")); err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
			if copies {
				metas, _ := filepath.Glob(filepath.Join(root, "force-app/main/default/classes/*.cls-meta.xml"))
				for _, meta := range metas {
					writeFile(t, meta, gapClassMeta(api))
				}
				triggers, _ := filepath.Glob(filepath.Join(root, "force-app/main/default/triggers/*.trigger-meta.xml"))
				for _, meta := range triggers {
					writeFile(t, meta, gapTriggerMeta(api))
				}
			}
			path := filepath.Join(root, "force-app/main/default/classes", id+".cls")
			writeFile(t, path, readSavedApexFixture(t, filepath.Join(fixture, source)))
			writeFile(t, path+"-meta.xml", gapClassMeta(api))
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{id}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one probe result, got %+v", run.Summary())
			}
			c := run.Suites[0].Cases[0]
			if row[4] == "Passed" && row[5] == "probe=Pass" && c.Status == testreport.StatusPass && c.Problem == nil {
				return
			}
			if row[4] == "Failed" && c.Status == testreport.StatusFail && c.Problem != nil &&
				withoutProbeCells(row[5], unmodeled[key]) == withoutProbeCells("probe=Fail "+c.Problem.Type+": "+c.Problem.NativeResultMessage(), unmodeled[key]) {
				return
			}
			// A probe that passes in Glade gave its Expected text for every
			// cell. That matches when only unmodeled cells differ natively.
			if expected, actual, ok := probeCells(row[5], unmodeled[key]); ok && len(unmodeled[key]) > 0 &&
				row[4] == "Failed" && c.Status == testreport.StatusPass && c.Problem == nil && expected == actual {
				return
			}
			t.Fatalf("native %q, got %s %+v", row[5], c.Status, c.Problem)
		})
	}
	if len(sources) != 0 {
		t.Fatalf("missing native observations for %v", sources)
	}
}

// These controls pin the original required-field result outside the captured
// inactive-territory list insert. They make no additional native claims.
func TestSavedTerritoryMemberInsertBoundaries(t *testing.T) {
	const api = "68.0"
	const setup = `
		OperatingHours hours = new OperatingHours(Name='West', TimeZone='America/Los_Angeles');
		insert hours;
		ServiceTerritory zone = new ServiceTerritory(Name='West', OperatingHoursId=hours.Id);
		insert zone;
		ServiceTerritoryMember member = new ServiceTerritoryMember(
			ServiceTerritoryId=zone.Id, EffectiveStartDate=System.now());
		List<ServiceTerritoryMember> members = new List<ServiceTerritoryMember>{member};
	`
	missing := func(statement string) string {
		return `try { ` + statement + `; System.assert(false, 'Unexpected success'); }
			catch (DmlException ex) { System.assertEquals('REQUIRED_FIELD_MISSING', String.valueOf(ex.getDmlType(0))); }`
	}
	direct := missing("insert members")
	t.Run("other statements", func(t *testing.T) {
		checkLookupBoundary(t, api, plainLookupOrg, "", setup+
			missing("insert member")+missing("Database.insert(members)")+
			missing("insert as user members")+missing("upsert members"))
	})
	t.Run("active territory", func(t *testing.T) {
		checkLookupBoundary(t, api, plainLookupOrg, "", setup+"zone.IsActive=true; update zone;"+direct)
	})
	t.Run("field errors outside the inactive list insert", func(t *testing.T) {
		// Captured field errors precede only the inactive-territory result.
		fields := []string{"member.Latitude=95; member.Longitude=0;", "member.OperatingHoursId=UserInfo.getUserId();", "member.TerritoryType='Unknown';"}
		for _, field := range fields {
			checkLookupBoundary(t, api, plainLookupOrg, "", setup+field+"zone.IsActive=true; update zone;"+direct)
			checkLookupBoundary(t, api, plainLookupOrg, "", setup+field+missing("insert member"))
		}
	})
	t.Run("picklist precedence only for the captured pairs", func(t *testing.T) {
		// Only TerritoryType with Latitude or OperatingHoursId is captured.
		// Other pairings keep coordinate, then lookup type, then picklist.
		// The inactive territory is the setup default.
		first := func(code, field, fields string) string {
			return setup + fields + `try { insert members; System.assert(false, 'Unexpected success'); }
				catch (DmlException ex) { System.assertEquals('` + code + `', String.valueOf(ex.getDmlType(0)));
				System.assertEquals('` + field + `', String.join(ex.getDmlFieldNames(0), ',')); }`
		}
		const hours = "OperatingHoursId=UserInfo.getUserId();"
		for _, c := range []struct{ code, field, fields string }{
			{"NUMBER_OUTSIDE_VALID_RANGE", "Latitude", "member.GeocodeAccuracy='Bogus'; member.Latitude=95; member.Longitude=0;"},
			{"NUMBER_OUTSIDE_VALID_RANGE", "Longitude", "member.GeocodeAccuracy='Bogus'; member.Longitude=181;"},
			{"NUMBER_OUTSIDE_VALID_RANGE", "Longitude", "member.TerritoryType='Unknown'; member.Longitude=-181;"},
			{"FIELD_INTEGRITY_EXCEPTION", "OperatingHoursId", "member.GeocodeAccuracy='Bogus'; member." + hours},
			{"INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST", "TerritoryType", "member.TerritoryType='Unknown'; member.Latitude=95; member.Longitude=0;"},
			{"INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST", "TerritoryType", "member.TerritoryType='Unknown'; member." + hours},
		} {
			checkLookupBoundary(t, api, plainLookupOrg, "", first(c.code, c.field, c.fields))
		}
		// TerritoryType with a TravelModeId error alone is not captured. It
		// keeps the lookup error.
		checkLookupBoundary(t, api, plainLookupOrg, "", first("FIELD_INTEGRITY_EXCEPTION", "TravelModeId",
			"member.TerritoryType='Unknown'; member.TravelModeId=UserInfo.getUserId();"))
	})
	t.Run("one result for several bad lookups", func(t *testing.T) {
		// The same row gives the same answer on every insert.
		// NATIVE territory-type-lookup-pair internal/apextest/testdata/conformance/saved_territory_member_type_precedence/org.tsv:5-7 istest 62,67,68
		repeat := func(code, field, fields string) string {
			return setup + fields + `for (Integer i = 0; i < 24; i++) {
				try { insert members; System.assert(false, 'Unexpected success'); }
				catch (DmlException ex) { System.assertEquals('` + code + `/` + field + `', String.valueOf(ex.getDmlType(0)) + '/' + String.join(ex.getDmlFieldNames(0), ',')); } }`
		}
		const lookups = "member.OperatingHoursId=UserInfo.getUserId(); member.TravelModeId=UserInfo.getUserId();"
		checkLookupBoundary(t, api, plainLookupOrg, "", repeat("INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST", "TerritoryType", "member.TerritoryType='Unknown'; "+lookups))
		checkLookupBoundary(t, api, plainLookupOrg, "", repeat("FIELD_INTEGRITY_EXCEPTION", "OperatingHoursId", lookups))
	})
	t.Run("valid field inputs keep the inactive territory", func(t *testing.T) {
		inactive := `try { insert members; System.assert(false, 'Unexpected success'); }
			catch (DmlException ex) { System.assertEquals('INVALID_FIELD', String.valueOf(ex.getDmlType(0))); }`
		checkLookupBoundary(t, api, plainLookupOrg, "", setup+
			"member.TerritoryType='P'; member.Latitude=90; member.Longitude=-180; member.OperatingHoursId=hours.Id;"+inactive)
	})
	t.Run("other edition", func(t *testing.T) {
		checkLookupBoundary(t, api, `{"edition":"Enterprise"}`, "", setup+direct)
	})
	t.Run("anonymous", func(t *testing.T) {
		index := nativeBoundaryIndexWithClassAPIs(t, api, nil, nil, nil, nativeBoundaryMetadata{scratchDefinition: plainLookupOrg})
		org := orgFromIndex(index)
		org.APIVersion = api
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
		if _, err := runEdgeAnonymous(t, runner.newMachine(), index, api, setup+direct, vm.LimitModeStrict); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("different executing API", func(t *testing.T) {
		// Unlike the callback, the insert itself runs in the older class.
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"primary","default":true},{"path":"support"}]}`)
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
		entry := filepath.Join(root, "primary/main/default/classes/MemberWithSharing.cls")
		writeFile(t, entry, `@IsTest private with sharing class MemberWithSharing {
			@IsTest static void probe() { MemberWriter.save(); }
		}`)
		writeFile(t, entry+"-meta.xml", gapClassMeta(api))
		helper := filepath.Join(root, "support/main/default/classes/MemberWriter.cls")
		writeFile(t, helper, `@IsTest public without sharing class MemberWriter {
			public static void save() { `+setup+direct+` }
		}`)
		writeFile(t, helper+"-meta.xml", gapClassMeta("62.0"))
		run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"MemberWithSharing"}, NoDiskCache: true, Parallelism: 1})
		if run.Summary().Passed != 1 {
			t.Fatalf("expected missing resource in older writer: %+v", run.Suites)
		}
	})
}

// withoutProbeCells drops the label:value cells named in labels from the
// Expected and Actual parts of a probe assertion message.
func withoutProbeCells(message string, labels []string) string {
	expected, actual, ok := probeCells(message, labels)
	if !ok || len(labels) == 0 {
		return message
	}
	head, _, _ := strings.Cut(message, "Expected: ")
	return head + "Expected: " + expected + ", Actual: " + actual
}

// probeCells splits an assertion message into its Expected and Actual cell
// lists, each without the cells named in labels.
func probeCells(message string, labels []string) (string, string, bool) {
	_, rest, found := strings.Cut(message, "Expected: ")
	if !found {
		return "", "", false
	}
	expected, actual, found := strings.Cut(rest, ", Actual: ")
	if !found {
		return "", "", false
	}
	drop := func(cells string) string {
		kept := make([]string, 0)
		for _, cell := range strings.Split(cells, " ") {
			label, _, _ := strings.Cut(cell, ":")
			if !slices.Contains(labels, label) {
				kept = append(kept, cell)
			}
		}
		return strings.TrimSuffix(strings.Join(kept, " "), ";")
	}
	return drop(expected), drop(actual), true
}
