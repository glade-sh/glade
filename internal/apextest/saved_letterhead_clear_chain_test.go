package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestSavedLetterheadClearChainNative replays the clear() and clone chain
// probes: clear() on the loaded record itself, a shallow clone of a cleared
// copy, deep copies anywhere in the chain, list row order and size, null
// versus omitted content, and with and without sharing.
//
// NATIVE letterhead-clear-chain internal/apextest/testdata/conformance/letterhead_clear_chain/org.tsv:2-4 istest 62.0,67.0,68.0
// NATIVE letterhead-clear-rows internal/apextest/testdata/conformance/letterhead_clear_chain/org.tsv:5-7 istest 62.0,67.0,68.0
// NATIVE letterhead-clear-null internal/apextest/testdata/conformance/letterhead_clear_chain/org.tsv:8-10 istest 62.0,67.0,68.0
// NATIVE letterhead-clear-sharing internal/apextest/testdata/conformance/letterhead_clear_chain/org.tsv:11-16 istest 62.0,67.0,68.0
func TestSavedLetterheadClearChainNative(t *testing.T) {
	replayLetterheadMethodRows(t, "testdata/conformance/letterhead_clear_chain", 5, 15, 48)
}

// TestSavedLetterheadClearedCopiesNative replays the copies of cleared
// records: the cleared original on both routes, under runAs, typed and
// without a header; shallow clones at any depth on both routes and their
// catchability; deep SObject.clone and List.deepClone copies on the partial
// route; with sharing; and APIs 50.0 through 66.0.
//
// NATIVE letterhead-cleared-original internal/apextest/testdata/conformance/letterhead_cleared_copies/org.tsv:2-4 istest 62.0,67.0,68.0
// NATIVE letterhead-cleared-copy internal/apextest/testdata/conformance/letterhead_cleared_copies/org.tsv:5-7 istest 62.0,67.0,68.0
// NATIVE letterhead-cleared-sharing internal/apextest/testdata/conformance/letterhead_cleared_copies/org.tsv:8-10 istest 62.0,67.0,68.0
// NATIVE letterhead-cleared-apis internal/apextest/testdata/conformance/letterhead_cleared_copies/org.tsv:11-14 istest 50.0,58.0,61.0,66.0
func TestSavedLetterheadClearedCopiesNative(t *testing.T) {
	replayLetterheadMethodRows(t, "testdata/conformance/letterhead_cleared_copies", 4, 13, 54)
}

// replayLetterheadMethodRows runs each captured probe class at its row API
// and compares every method with its native outcome. A class in classes/
// that cases.tsv does not name is a support class; it is deployed beside
// every probe. Deploy shared Flows in flows/ alongside the Flows in
// flows/<probe>/ for the selected probe.
func replayLetterheadMethodRows(t *testing.T, dir string, wantCases, wantRows, wantMethods int) {
	t.Helper()
	probes := map[string]string{}
	cases, err := os.ReadFile(filepath.Join(dir, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(cases)), "\n") {
		if fields := strings.Split(line, "\t"); len(fields) == 4 {
			probes[fields[0]] = fields[2]
		}
	}
	if len(probes) != wantCases {
		t.Fatalf("expected %d probe cases, got %d", wantCases, len(probes))
	}
	sources, err := filepath.Glob(filepath.Join(dir, "classes", "*.cls"))
	if err != nil {
		t.Fatal(err)
	}
	var support []string
	for _, source := range sources {
		name := strings.TrimSuffix(filepath.Base(source), ".cls")
		probe := false
		for _, class := range probes {
			probe = probe || class == name
		}
		if !probe {
			support = append(support, name)
		}
	}
	untyped := regexp.MustCompile(`^Internal Salesforce Error: -?[0-9]+-[0-9]+ (\(-?[0-9]+\) \(-?[0-9]+\))$`)
	system := regexp.MustCompile(`^Salesforce System Error: -?[0-9]+-[0-9]+ (\(-?[0-9]+\) \(-?[0-9]+\))$`)
	const unexpected = "System.UnexpectedException: "
	rows := tier2NativeRows(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != wantRows {
		t.Fatalf("expected %d native rows, got %d", wantRows, len(rows))
	}
	methods := 0
	for _, row := range rows {
		id, api := row[0], row[1]
		t.Run(id+"/"+api, func(t *testing.T) {
			class := probes[id]
			if class == "" || row[2] != "istest" || row[3] != "true" || row[4] != "Failed" || row[6] != api {
				t.Fatalf("unexpected native row %q", row)
			}
			native := map[string]string{}
			for _, entry := range strings.Split(row[5], "; ") {
				method, outcome, ok := strings.Cut(entry, "=")
				if !ok || outcome != "Pass" && !strings.HasPrefix(outcome, "Fail ") {
					t.Fatalf("unexpected native outcome %q", entry)
				}
				native[method] = strings.TrimPrefix(outcome, "Fail ")
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
			for _, deployed := range append([]string{class}, support...) {
				for _, file := range []string{deployed + ".cls", deployed + ".cls-meta.xml"} {
					data, err := os.ReadFile(filepath.Join(dir, "classes", file))
					if err != nil {
						t.Fatal(err)
					}
					writeFile(t, filepath.Join(root, "force-app/main/default/classes", file), strings.ReplaceAll(string(data), "__API__", api))
				}
			}
			flows, err := filepath.Glob(filepath.Join(dir, "flows", class, "*.flow-meta.xml"))
			if err != nil {
				t.Fatal(err)
			}
			shared, err := filepath.Glob(filepath.Join(dir, "flows", "*.flow-meta.xml"))
			if err != nil {
				t.Fatal(err)
			}
			for _, flow := range append(shared, flows...) {
				data, err := os.ReadFile(flow)
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(root, "force-app/main/default/flows", filepath.Base(flow)), string(data))
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != len(native) {
				t.Fatalf("expected %d results: %+v", len(native), run.Summary())
			}
			for _, result := range run.Suites[0].Cases {
				want, ok := native[result.MethodName]
				if !ok {
					t.Fatalf("no native outcome for %s", result.MethodName)
				}
				methods++
				problem := result.Problem
				if want == "Pass" {
					if problem != nil {
						t.Errorf("%s: native passed; Glade = %+v", result.MethodName, problem)
					}
					continue
				}
				if problem == nil {
					t.Errorf("%s: native failed with %q; Glade passed", result.MethodName, want)
					continue
				}
				if code := untyped.FindStringSubmatch(want); code != nil {
					got := untyped.FindStringSubmatch(problem.Message)
					if problem.Type != "" || got == nil || got[1] != code[1] {
						t.Errorf("%s: native %q; Glade = %+v", result.MethodName, want, problem)
					}
					continue
				}
				if code := system.FindStringSubmatch(strings.TrimPrefix(want, unexpected)); code != nil && strings.HasPrefix(want, unexpected) {
					got := system.FindStringSubmatch(problem.Message)
					if problem.Type != strings.TrimSuffix(unexpected, ": ") || got == nil || got[1] != code[1] {
						t.Errorf("%s: native %q; Glade = %+v", result.MethodName, want, problem)
					}
					continue
				}
				got := problem.Type + ": " + problem.Message
				// The saved-test export ends at the visible assertion text.
				// Compare that text only after checking the assertion failed.
				// Preserve all characters except the action line terminator.
				if strings.Contains(want, ", Actual: System.FlowException: An Apex error occurred: ") {
					got = strings.TrimSuffix(got, "\n")
				}
				if got != want {
					t.Errorf("%s: native %q; Glade %q", result.MethodName, want, got)
				}
			}
		})
	}
	if !t.Failed() && methods != wantMethods {
		t.Fatalf("expected %d replayed methods, got %d", wantMethods, methods)
	}
}

// TestSavedLetterheadClearedCopyApisNative replays the deep copies of a
// cleared record and a cleared original inside runAs of the running user at
// adjacent APIs. listDeepCloneOnly shows that List.deepClone itself raises
// the null-delegate fault, before any insert.
//
// NATIVE letterhead-cleared-copy-apis internal/apextest/testdata/conformance/letterhead_cleared_copy_apis/org.tsv:2-6 istest 50.0,58.0,61.0,62.0,66.0
func TestSavedLetterheadClearedCopyApisNative(t *testing.T) {
	replayLetterheadMethodRows(t, "testdata/conformance/letterhead_cleared_copy_apis", 1, 5, 20)
}

// TestSavedLetterheadStatementCopiesNative replays cleared letterheads and
// their copies on the list statement in both row orders, in catch blocks,
// in typed, two-argument and no-argument forms, and List.deepClone in a
// non-test helper and an @IsTest helper class called from the saved test.
//
// NATIVE letterhead-statement-catch internal/apextest/testdata/conformance/letterhead_statement_copies/org.tsv:2-4 istest 62.0,67.0,68.0
// NATIVE letterhead-statement-copy-order internal/apextest/testdata/conformance/letterhead_statement_copies/org.tsv:5-7 istest 62.0,67.0,68.0
// NATIVE letterhead-statement-forms internal/apextest/testdata/conformance/letterhead_statement_copies/org.tsv:8-10 istest 62.0,67.0,68.0
// NATIVE letterhead-deepclone-helper internal/apextest/testdata/conformance/letterhead_statement_copies/org.tsv:11-13 istest 62.0,67.0,68.0
func TestSavedLetterheadStatementCopiesNative(t *testing.T) {
	replayLetterheadMethodRows(t, "testdata/conformance/letterhead_statement_copies", 4, 12, 60)
}

// TestSavedLetterheadDeepStatementNative replays deep SObject.clone copies of
// cleared letterheads on the list statement: alone, before and after a
// cleared row, after a shallow copy, and the deep clone of a cleared copy.
//
// NATIVE letterhead-deep-statement internal/apextest/testdata/conformance/letterhead_deep_statement/org.tsv:2-4 istest 62.0,67.0,68.0
func TestSavedLetterheadDeepStatementNative(t *testing.T) {
	replayLetterheadMethodRows(t, "testdata/conformance/letterhead_deep_statement", 1, 3, 21)
}

// TestSavedLetterheadHelperSharingNative replays List.deepClone of a cleared
// letterhead in a non-test helper with no sharing declaration, with sharing,
// without sharing and inherited sharing, at the test's API.
//
// NATIVE letterhead-deepclone-helper-sharing internal/apextest/testdata/conformance/letterhead_helper_sharing/org.tsv:2-4 istest 62.0,67.0,68.0
func TestSavedLetterheadHelperSharingNative(t *testing.T) {
	replayLetterheadMethodRows(t, "testdata/conformance/letterhead_helper_sharing", 1, 3, 15)
}

// TestSavedLetterheadDeepCloneHelperBoundary pins List.deepClone of a cleared
// letterhead in a helper class where no native row covers the call chain.
// The captured helper (letterhead_statement_copies/org.tsv:11-13) had the
// test's API on every frame and ran outside runAs. A helper at another API,
// a relay back to the test's API through another API, and a helper inside
// runAs of the running user keep the merge-base copy.
func TestSavedLetterheadDeepCloneHelperBoundary(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
	classes := map[string][2]string{
		"LhRelayHelper": {"68.0", `public class LhRelayHelper {
			public static List<SObject> deepCopies(List<SObject> items) {
				return items.deepClone(false, false, false);
			}
		}`},
		"LhRelayOlderHelper": {"62.0", `public class LhRelayOlderHelper {
			public static List<SObject> deepCopies(List<SObject> items) {
				return items.deepClone(false, false, false);
			}
			public static List<SObject> relay(List<SObject> items) {
				return LhRelayHelper.deepCopies(items);
			}
		}`},
		"LhRelayProbe": {"68.0", `@IsTest
		private class LhRelayProbe {
			static List<SObject> cleared() {
				SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
				item.put('Name', 'Original sheet');
				item.put('LetterheadHeader', 'Sample header');
				item.clear();
				item.put('Name', 'Reused sheet');
				return new List<SObject>{ item };
			}
			@IsTest
			static void olderHelper() {
				System.assert(Database.insert(LhRelayOlderHelper.deepCopies(cleared())[0], false).isSuccess());
			}
			@IsTest
			static void relayThroughOlderHelper() {
				System.assert(Database.insert(LhRelayOlderHelper.relay(cleared())[0], false).isSuccess());
			}
			@IsTest
			static void helperInRunAs() {
				System.runAs(new User(Id = UserInfo.getUserId())) {
					System.assert(Database.insert(LhRelayHelper.deepCopies(cleared())[0], false).isSuccess());
				}
			}
		}`},
	}
	for name, class := range classes {
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls"), class[1])
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls-meta.xml"),
			"<ApexClass><apiVersion>"+class[0]+"</apiVersion><status>Active</status></ApexClass>")
	}
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"LhRelayProbe"}, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 3 {
		t.Fatalf("expected 3 results: %+v", run.Summary())
	}
	for _, result := range run.Suites[0].Cases {
		if result.Problem != nil {
			t.Errorf("%s: %+v", result.MethodName, result.Problem)
		}
	}
}

// TestSavedLetterheadClearedCopyUncapturedBoundary pins copies of cleared
// letterheads that no native row covers at merge-base behavior: copies of
// copies that mix deep and shallow clones, List.deepClone of a list that
// holds a shallow copy, and the routes outside the partial scalar
// Database.insert and the default-mode list statement. List.deepClone of a
// cleared row that has header content again does not fail.
func TestSavedLetterheadClearedCopyUncapturedBoundary(t *testing.T) {
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", `
		System.assert(Database.insert(clearedCopy().clone(false, false, false, false).clone(false, true, false, false), false).isSuccess());
		System.assert(Database.insert(clearedCopy().clone(false, true, false, false).clone(false, false, false, false), false).isSuccess());
		System.assert(Database.insert(new List<SObject>{ clearedCopy().clone(false, false, false, false) }.deepClone(false, false, false)[0], false).isSuccess());
		System.assert(Database.insert(clearedCopy().clone(false, false, false, false)).isSuccess());
		insert clearedCopy().clone(false, false, false, false);
		insert as system new List<SObject>{ clearedCopy().clone(false, false, false, false) };
		System.assert(Database.insert(new List<SObject>{ clearedCopy().clone(false, false, false, false) }, false)[0].isSuccess());
		SObject withHeader = clearedCopy();
		withHeader.put('LetterheadHeader', 'Second header');
		System.assertEquals(1, new List<SObject>{ withHeader }.deepClone(false, false, false).size());
	`, `
		static SObject clearedCopy() {
			SObject copy = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
			copy.put('Name', 'Original sheet');
			copy.put('LetterheadHeader', 'Sample header');
			copy = copy.clone(false, false, false, false);
			copy.clear();
			copy.put('Name', 'Reused copy');
			return copy;
		}
	`)
}

// TestSavedLetterheadRunAsInsertBoundary pins the runAs cells without a
// native row at merge-base behavior. Inside one runAs block of the running
// user, only a cleared row on the partial scalar Database.insert is captured
// (letterhead_cleared_copies/org.tsv:2-4, originalRunAs). An empty loaded
// row, a copy of a cleared row, the list statement, List.deepClone and a
// nested block keep the ordinary insert.
func TestSavedLetterheadRunAsInsertBoundary(t *testing.T) {
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", `
		User self = new User(Id = UserInfo.getUserId());
		System.runAs(self) {
			System.assert(Database.insert(loaded('Loaded in block'), false).isSuccess());
			System.assert(Database.insert(cleared().clone(false, false, false, false), false).isSuccess());
			insert new List<SObject>{ cleared() };
			System.assert(Database.insert(new List<SObject>{ cleared() }.deepClone(false, false, false)[0], false).isSuccess());
			System.runAs(self) {
				System.assert(Database.insert(cleared(), false).isSuccess());
			}
		}
	`, `
		static SObject loaded(String name) {
			SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
			item.put('Name', name);
			return item;
		}
		static SObject cleared() {
			SObject item = loaded('Original sheet');
			item.put('LetterheadHeader', 'Sample header');
			item.clear();
			item.put('Name', 'Reused sheet');
			return item;
		}
	`)
}
