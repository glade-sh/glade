package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/testreport"
)

const childSemiJoinDeployFixture = "testdata/conformance/child_semi_join_deploy_position"

// NATIVE child-semi-join-deploy-position testdata/conformance/child_semi_join_deploy_position/org.tsv:2 deploy 50.0
// NATIVE child-semi-join-deploy-position testdata/conformance/child_semi_join_deploy_position/org.tsv:39 deploy 68.0
func TestChildSemiJoinPositionNativeConformance(t *testing.T) {
	rows := readSemaNativeTSV(t, childSemiJoinDeployFixture, "org.tsv")
	if len(rows) != 39 {
		t.Fatalf("got %d TSV rows, want 39", len(rows))
	}
	root := childSemiJoinPositionProject(t)
	want := make(map[string]nativeSemaProblem)
	for _, row := range rows[1:] {
		id, api := row[0], row[1]
		if row[2] != "deploy" {
			t.Fatalf("unexpected route %q", row[2])
		}
		suffix := strings.ReplaceAll(api, ".", "_")
		source, className := childSemiJoinPositionSource(t, id, suffix)
		writeNeighborOverrideClass(t, root, className, api, source)
		line, err := strconv.Atoi(row[3])
		if err != nil {
			t.Fatal(err)
		}
		column, err := strconv.Atoi(row[4])
		if err != nil {
			t.Fatal(err)
		}
		if _, exists := want[className]; exists {
			t.Fatalf("duplicate case %s", className)
		}
		want[className] = nativeSemaProblem{Line: line, Column: column, Message: row[5]}
	}
	got := childSemiJoinPositionDiagnostics(t, root)
	for className, expected := range want {
		t.Run(className, func(t *testing.T) {
			if rows := got[className]; len(rows) != 1 || rows[0] != expected {
				t.Errorf("got %+v, native %+v", rows, expected)
			}
		})
	}
	if len(got) != len(want) {
		t.Fatalf("diagnostics on %d classes, want %d", len(got), len(want))
	}
}

// Neighboring expressions report the opening bracket too (soql_semi_join_refusal).
func TestChildSemiJoinPositionBoundaryCases(t *testing.T) {
	edits := []struct{ name, old, replacement string }{
		{"CommentAssignment", "List<Account> rows = [", "List<Account> rows;\n/* load */ rows = ["},
		{"ConditionalAssignment", "List<Account> rows = [", "List<Account> rows;\nif (a != null) rows = ["},
		{"OrdinaryMethod", "@IsTest static void run()", "static void run()"},
		{"WithSharing", "private class ", "private with sharing class "},
		{"WithoutSharing", "private class ", "private without sharing class "},
		{"InheritedSharing", "private class ", "private inherited sharing class "},
		{"LeadingWhitespace", "[SELECT Id,", "[ SELECT Id,"},
		{"LeadingComment", "[SELECT Id,", "[/* note */ SELECT Id,"},
		{"LowerCase", "[SELECT Id,", "[select Id,"},
		{"DoubleSpace", "[SELECT Id,", "[SELECT  Id,"},
		{"Suffix", "WHERE Id = :a.Id];", "WHERE Id = :a.Id].clone();"},
		{"Array", "List<Account> rows = [", "Account[] rows = ["},
		{"OneMoreProjection", "[SELECT Id,", "[SELECT Id, Name,"},
		{"SiblingFirst", "[SELECT Id,", "[SELECT Id, (SELECT Id FROM Cases),"},
		{"AntiJoin", "WHERE Id IN (", "WHERE Id NOT IN ("},
		{"RightOperand", "Id IN (SELECT OpportunityId FROM OpportunityContactRole WHERE Role = 'Decision Maker') OR StageName = 'Closed Won'", "StageName = 'Closed Won' OR Id IN (SELECT OpportunityId FROM OpportunityContactRole WHERE Role = 'Decision Maker')"},
		{"SecurityMode", "WHERE Id = :a.Id];", "WHERE Id = :a.Id WITH USER_MODE];"},
		{"ChildNull", "StageName = 'Closed Won'", "StageName = null"},
	}
	root := childSemiJoinPositionProject(t)
	want := map[string]nativeSemaProblem{}
	for _, api := range []string{"50.0", "61.0", "68.0"} {
		for _, edit := range edits {
			source, className := childSemiJoinPositionSource(t, "direct", edit.name+strings.ReplaceAll(api, ".", "_"))
			if !strings.Contains(source, edit.old) {
				t.Fatalf("invalid edit %s", edit.name)
			}
			source = strings.Replace(source, edit.old, edit.replacement, 1)
			writeNeighborOverrideClass(t, root, className, api, source)
			for i, line := range strings.Split(source, "\n") {
				if !strings.Contains(strings.ToUpper(line), "SELECT ") {
					continue
				}
				if column := strings.LastIndex(strings.SplitN(line, "SELECT Id, (", 2)[0], "["); column >= 0 {
					want[className] = nativeSemaProblem{Line: i + 1, Column: column + 1, Message: "Semi join sub-selects are not allowed with the 'OR' operator"}
					break
				}
			}
		}
	}
	got := childSemiJoinPositionDiagnostics(t, root)
	for name, expected := range want {
		t.Run(name, func(t *testing.T) {
			rows := slices.DeleteFunc(got[name], func(row nativeSemaProblem) bool {
				return row.Message != expected.Message
			})
			if len(rows) != 1 || rows[0] != expected {
				t.Errorf("got %+v, parent %+v", rows, expected)
			}
		})
	}
}

const (
	childSemiJoinDirectMessage  = "Semi join sub-selects are not allowed with the 'OR' operator"
	childSemiJoinGroupedMessage = "Semi join sub-selects are only allowed at the top level WHERE expressions and not in nested WHERE expressions."
)

// MERGE-BASE PIN. Versions outside 50.0 through 68.0, and classes without a
// valid saved API declaration, were not captured. They follow the same rule.
func TestChildSemiJoinPositionUncapturedAPIs(t *testing.T) {
	root := childSemiJoinPositionProject(t)
	cases := []struct{ name, api string }{
		{"Floor", "49.0"}, {"Invalid", "68.1"}, {"Future", "69.0"},
		{"Blank", ""}, {"Malformed", "</ApexClass>"},
	}
	for _, tc := range cases {
		source, name := childSemiJoinPositionSource(t, "direct", tc.name)
		writeNeighborOverrideClass(t, root, name, tc.api, source)
	}
	source, name := childSemiJoinPositionSource(t, "direct", "NoSidecar")
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls"), source)
	got := childSemiJoinPositionDiagnostics(t, root)
	checkChildSemiJoinPositionPin(t, got[name], nativeSemaProblem{Line: 9, Column: 22, Message: childSemiJoinDirectMessage})
	for _, tc := range cases {
		name := "ChildDirectOr" + tc.name
		checkChildSemiJoinPositionPin(t, got[name], nativeSemaProblem{Line: 9, Column: 22, Message: childSemiJoinDirectMessage})
	}
}

// MERGE-BASE PIN. The deployment evidence has no aliases or semi-join
// fields that fail the child reference constraint. The rejection stays the
// same and is at the opening bracket.
func TestChildSemiJoinPositionShapePins(t *testing.T) {
	root := childSemiJoinPositionProject(t)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Unrelated__c/Unrelated__c.object-meta.xml"),
		`<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Unrelated</label><pluralLabel>Unrelated</pluralLabel><nameField><type>Text</type><label>Name</label></nameField></CustomObject>`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Unrelated__c/fields/Account__c.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Account__c</fullName><label>Account</label><referenceTo>Account</referenceTo><relationshipName>Lines</relationshipName><type>Lookup</type></CustomField>`)
	edits := []struct{ name, old, replacement string }{
		{"Aliased", "FROM Account WHERE Id =", "FROM Account acc WHERE acc.Id ="},
		{"Picklist", "SELECT OpportunityId FROM OpportunityContactRole", "SELECT Role FROM OpportunityContactRole"},
		{"OtherReference", "SELECT OpportunityId FROM OpportunityContactRole", "SELECT ContactId FROM OpportunityContactRole"},
		{"PublicClass", "@IsTest private class ", "@IsTest public class "},
		{"DefaultClass", "@IsTest private class ", "@IsTest class "},
		{"MissingField", "OR StageName =", "OR NoSuchStage ="},
		{"MissingBind", "WHERE Id = :a.Id", "WHERE Id = :missing.Id"},
		{"TrailingNewline", "WHERE Id = :a.Id];", "WHERE Id = :a.Id\n];"},
		{"ExpiredLoopBind", "WHERE Id = :a.Id];", "WHERE Id = :expired.Id];"},
		{"ExpiredClassicLoopBind", "WHERE Id = :a.Id];", "WHERE Id = :c.Id];"},
	}
	expect := make(map[string]nativeSemaProblem)
	for _, fixture := range []struct{ name, message string }{
		{"direct", childSemiJoinDirectMessage}, {"grouped", childSemiJoinGroupedMessage},
	} {
		for _, edit := range edits {
			source, name := childSemiJoinPositionSource(t, fixture.name, edit.name)
			if !strings.Contains(source, edit.old) {
				t.Fatalf("invalid edit %s", edit.name)
			}
			source = strings.Replace(source, edit.old, edit.replacement, 1)
			if edit.name == "ExpiredLoopBind" {
				source = strings.Replace(source, "insert new Case(Subject='Example', AccountId=a.Id);",
					"for (Account expired : new List<Account>()) {}", 1)
			}
			if edit.name == "ExpiredClassicLoopBind" {
				source = strings.Replace(source, "insert a;", "insert a; for (Account c = a; c != null; c = null) {}", 1)
			}
			writeNeighborOverrideClass(t, root, name, "68.0", source)
			expect[name] = nativeSemaProblem{Line: 9, Column: 22, Message: fixture.message}
		}
	}
	for _, edit := range []struct{ name, old, replacement string }{
		{"AlternateComparison", "Name != null", "Name <> null"},
		{"RepeatedSibling", "FROM Cases)", "FROM Contacts)"},
		{"MissingSibling", "FROM Cases)", "FROM NoSuchChildren)"},
		{"UnrelatedSibling", "FROM Cases)", "FROM Unrelated__r)"},
		{"ForeignSibling", "FROM Cases)", "FROM ghost__Lines__r)"},
		{"UnfilterableField", "Name != null", "Description != null"},
		{"PicklistNullFilter", "Name != null", "StageName != null"},
		{"DoubleGroup", "WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole) OR StageName = 'Closed Won') AND", "WHERE ((Id IN (SELECT OpportunityId FROM OpportunityContactRole) OR StageName = 'Closed Won')) AND"},
	} {
		source, name := childSemiJoinPositionSource(t, "grouped", edit.name)
		if !strings.Contains(source, edit.old) {
			t.Fatalf("invalid edit %s", edit.name)
		}
		writeNeighborOverrideClass(t, root, name, "68.0", strings.Replace(source, edit.old, edit.replacement, 1))
		expect[name] = nativeSemaProblem{Line: 9, Column: 22, Message: childSemiJoinGroupedMessage}
	}
	source, name := childSemiJoinPositionSource(t, "grouped", "SiblingBeforeIntroduction")
	writeNeighborOverrideClass(t, root, name, "67.0", strings.Replace(source, "FROM Cases)", "FROM ContactPointOttSvcs)", 1))
	expect[name] = nativeSemaProblem{Line: 9, Column: 22, Message: childSemiJoinGroupedMessage}
	got := childSemiJoinPositionDiagnostics(t, root)
	for name, expected := range expect {
		t.Run(name, func(t *testing.T) { checkChildSemiJoinPositionPin(t, got[name], expected) })
	}
}

// MERGE-BASE PIN. The native deployment rows contain no simultaneous
// relationship-version, scalar-operand or subquery-object restriction.
func TestChildSemiJoinPositionSchemaPins(t *testing.T) {
	root := childSemiJoinPositionProject(t)
	const directChild = "(SELECT Id FROM Opportunities WHERE Id IN (SELECT OpportunityId FROM OpportunityContactRole WHERE Role = 'Decision Maker') OR StageName = 'Closed Won')"
	cases := []struct {
		name, fixture, api, message string
		edit                        func(string) string
	}{
		{"SiblingAPIFloor", "grouped", "60.0", childSemiJoinGroupedMessage, func(source string) string {
			lines := strings.Split(source, "\n")
			lines[1] = "User a = new User();"
			lines[8] = "List<User> rows = [SELECT Id, (SELECT Id FROM ContractsSigned WHERE (Id IN (SELECT ContractId FROM Order) OR Status = 'Draft') AND ContractNumber != null), (SELECT Id FROM PermissionSetAssignments), (SELECT Id FROM MessagingEndUsers) FROM User WHERE Id = :a.Id];"
			return strings.Join(lines, "\n")
		}},
		{"ScalarReference", "grouped", "68.0", childSemiJoinGroupedMessage, func(source string) string {
			source = strings.Replace(source, "insert new Case(Subject='Example', AccountId=a.Id);", "Product2 p = new Product2(ExternalId=o1.Id);", 1)
			return strings.Replace(source, "SELECT OpportunityId FROM OpportunityContactRole", "SELECT ExternalId FROM Product2", 1)
		}},
		{"SelfJoin", "direct", "68.0", childSemiJoinDirectMessage, func(source string) string {
			return strings.Replace(source, directChild, "(SELECT Id FROM Cases WHERE Id IN (SELECT ParentId FROM Case WHERE Origin = 'Phone') OR Status = 'Closed')", 1)
		}},
		{"UnsupportedObject", "direct", "68.0", childSemiJoinDirectMessage, func(source string) string {
			return strings.Replace(source, directChild, "(SELECT Id FROM ChildAccounts WHERE Id IN (SELECT AccountId FROM Task WHERE Status = 'Completed') OR Type = 'Prospect')", 1)
		}},
	}
	want := map[string]nativeSemaProblem{}
	for _, tc := range cases {
		source, name := childSemiJoinPositionSource(t, tc.fixture, tc.name)
		modified := tc.edit(source)
		if modified == source {
			t.Fatalf("invalid edit %s", tc.name)
		}
		writeNeighborOverrideClass(t, root, name, tc.api, modified)
		column := 22
		if tc.name == "SiblingAPIFloor" {
			column = 19
		}
		want[name] = nativeSemaProblem{Line: 9, Column: column, Message: tc.message}
	}
	got := childSemiJoinPositionDiagnostics(t, root)
	for name, expected := range want {
		t.Run(name, func(t *testing.T) { checkChildSemiJoinPositionPin(t, got[name], expected) })
	}
}

// MERGE-BASE PIN. No deployment row overrides the relationship operand with
// locally supplied field metadata.
func TestChildSemiJoinPositionAuthoredOperandPin(t *testing.T) {
	root := childSemiJoinPositionProject(t)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/OpportunityContactRole/fields/OpportunityId.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>OpportunityId</fullName><length>18</length><type>Text</type></CustomField>`)
	source, name := childSemiJoinPositionSource(t, "direct", "AuthoredOperand")
	writeNeighborOverrideClass(t, root, name, "68.0", source)
	got := childSemiJoinPositionDiagnostics(t, root)
	checkChildSemiJoinPositionPin(t, got[name], nativeSemaProblem{Line: 9, Column: 22, Message: childSemiJoinDirectMessage})
}

func checkChildSemiJoinPositionPin(t *testing.T, problems []nativeSemaProblem, expected nativeSemaProblem) {
	t.Helper()
	matching := slices.DeleteFunc(problems, func(row nativeSemaProblem) bool {
		return row.Message != expected.Message
	})
	if len(matching) != 1 || matching[0] != expected {
		t.Errorf("got %+v, parent %+v", matching, expected)
	}
}

// MERGE-BASE PIN. The native rows are deployment receipts with no test result.
func TestChildSemiJoinPositionRunnerPin(t *testing.T) {
	for _, fixture := range []struct{ name, message string }{
		{"direct", childSemiJoinDirectMessage}, {"grouped", childSemiJoinGroupedMessage},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			root := childSemiJoinPositionProject(t)
			source, name := childSemiJoinPositionSource(t, fixture.name, "")
			writeNeighborOverrideClass(t, root, name, "68.0", source)
			got := runSemaNativeTest(t, root, name, 1)
			if got.Problem == nil || !strings.Contains(got.Problem.ResultMessage(), "9:22: GLADESEMA_QUERY_CONTRACT: "+fixture.message) {
				t.Fatalf("unexpected runner problem %+v", got.Problem)
			}
		})
	}
}

// MERGE-BASE PIN. The captured deployment position does not select an
// anonymous diagnostic. The CLI reports these failures without a location.
func TestChildSemiJoinPositionAnonymousPin(t *testing.T) {
	root := childSemiJoinPositionProject(t)
	for _, fixture := range []struct{ name, message string }{
		{"direct", childSemiJoinDirectMessage}, {"grouped", childSemiJoinGroupedMessage},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			source, _ := childSemiJoinPositionSource(t, fixture.name, "")
			start := strings.Index(source, "List<Account> rows = ")
			end := start + strings.Index(source[start:], ";")
			var out bytes.Buffer
			exit := Run(context.Background(), []string{"exec", "--project", root, "--json", source[start : end+1]}, &out, io.Discard)
			var report struct {
				Diagnostics []struct {
					Message      string
					Severity     string
					Line, Column int
				}
			}
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatal(err)
			}
			if exit != 1 || len(report.Diagnostics) != 1 {
				t.Fatalf("unexpected anonymous compiler result: exit %d, %+v", exit, report.Diagnostics)
			}
			got := report.Diagnostics[0]
			if got.Severity != "error" || got.Line != 0 || got.Column != 0 || got.Message != "GLADESEMA_QUERY_CONTRACT: "+fixture.message {
				t.Fatalf("unexpected anonymous diagnostic %+v", got)
			}
		})
	}
}

func TestChildSemiJoinPositionSharesSemanticDiskCache(t *testing.T) {
	t.Setenv("GLADE_DISABLE_DISK_CACHE", "")
	t.Cleanup(apextest.EnableDiskCacheForTesting())
	t.Cleanup(checkSemanticResults.Reset)
	t.Cleanup(apextest.InvalidateRuntimeCaches)

	for _, first := range []string{"test", "check"} {
		t.Run(first+"-first", func(t *testing.T) {
			root := childSemiJoinPositionProject(t)
			source, name := childSemiJoinPositionSource(t, "direct", "")
			writeNeighborOverrideClass(t, root, name, "68.0", source)
			perf := t.TempDir()

			check := func(wantSource string) {
				checkSemanticResults.Reset()
				perfPath := filepath.Join(perf, "check.json")
				result, err := runCheck(context.Background(), []string{
					"--project", root, "--json", "--no-progress", "--perf-json", perfPath,
				}, io.Discard, io.Discard)
				if err != nil || len(result.Diagnostics) != 1 {
					t.Fatalf("check diagnostics = %+v, error = %v", result.Diagnostics, err)
				}
				d := result.Diagnostics[0]
				if d.Message != childSemiJoinDirectMessage || d.Range == nil || d.Range.Start.Line != 9 || d.Range.Start.Column != 22 {
					t.Fatalf("check diagnostic = %+v, range = %+v", d, d.Range)
				}
				if cache := requireJSONObject(t, readPerfJSONObject(t, perfPath), "semanticCache"); cache["source"] != wantSource {
					t.Fatalf("check semantic cache = %+v, want %s", cache, wantSource)
				}
			}

			test := func(wantDiskHits float64) {
				apextest.InvalidateRuntimeCaches()
				perfPath := filepath.Join(perf, "test.json")
				var out, stderr bytes.Buffer
				exit := Run(context.Background(), []string{
					"test", "--project", root, "--class", name, "--json", "--no-progress",
					"--no-serve", "--no-parallel-methods", "--parallelism", "1", "--perf-json", perfPath,
				}, &out, &stderr)
				var report struct {
					Tests []testreport.Case `json:"tests"`
				}
				if err := json.Unmarshal(out.Bytes(), &report); err != nil || exit != 1 || len(report.Tests) != 1 {
					t.Fatalf("test exit = %d, report = %s, stderr = %s, decode = %v", exit, &out, &stderr, err)
				}
				if problem := report.Tests[0].Problem; problem == nil || !strings.Contains(problem.ResultMessage(), "9:22: GLADESEMA_QUERY_CONTRACT: "+childSemiJoinDirectMessage) {
					t.Fatalf("test compile problem = %+v", problem)
				}
				phases := requireJSONObject(t, requireJSONObject(t, readPerfJSONObject(t, perfPath), "apexPerf"), "phases")
				if hits := requireJSONNumber(t, phases, "semanticDiskCacheHits"); hits != wantDiskHits {
					t.Fatalf("test disk hits = %v, want %v", hits, wantDiskHits)
				}
			}

			if first == "test" {
				test(0)
				check("disk")
			} else {
				check("build")
				test(1)
			}
			paths, err := filepath.Glob(filepath.Join(root, ".glade", "semantic", "result-*.json"))
			if err != nil || len(paths) != 1 {
				t.Fatalf("shared semantic cache files = %v, error = %v", paths, err)
			}
		})
	}
}

// A missing type gives a deployment more problems than the partial-project
// analysis that a test run reads, so the order of the two must not matter.
func TestCheckMissingTypeDoesNotShareTestDiagnostics(t *testing.T) {
	t.Setenv("GLADE_DISABLE_DISK_CACHE", "")
	t.Cleanup(apextest.EnableDiskCacheForTesting())
	t.Cleanup(checkSemanticResults.Reset)
	t.Cleanup(apextest.InvalidateRuntimeCaches)

	project := func(t *testing.T) string {
		root := childSemiJoinPositionProject(t)
		writeNeighborOverrideClass(t, root, "MissingUse", "68.0", "@IsTest\nprivate class MissingUse {\n  @IsTest static void go() {\n    Zork z;\n    z.run();\n    Object o = new Zork();\n  }\n}\n")
		return root
	}
	check := func(t *testing.T, root string) string {
		checkSemanticResults.Reset()
		result, err := runCheck(context.Background(), []string{"--project", root, "--json", "--no-progress"}, io.Discard, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		for _, d := range result.Diagnostics {
			if d.Severity == diagnostic.Error {
				fmt.Fprintf(&out, "%d:%d %s\n", d.Range.Start.Line, d.Range.Start.Column, d.Message)
			}
		}
		return out.String()
	}
	test := func(t *testing.T, root string) string {
		apextest.InvalidateRuntimeCaches()
		var out, stderr bytes.Buffer
		Run(context.Background(), []string{"test", "--project", root, "--class", "MissingUse", "--json", "--no-progress", "--no-serve", "--no-parallel-methods", "--parallelism", "1"}, &out, &stderr)
		var report struct {
			Tests []testreport.Case `json:"tests"`
		}
		if err := json.Unmarshal(out.Bytes(), &report); err != nil || len(report.Tests) != 1 || report.Tests[0].Problem == nil {
			t.Fatalf("test report = %s, stderr = %s, decode = %v", &out, &stderr, err)
		}
		return report.Tests[0].Problem.ResultMessage()
	}

	checkFirst, testFirst := project(t), project(t)
	wantCheck := check(t, checkFirst)
	wantTest := test(t, testFirst)
	if want := "4:5 Invalid type: Zork\n5:5 Variable does not exist: z\n6:16 Invalid type: Zork\n"; wantCheck != want {
		t.Errorf("check = %q, want %q", wantCheck, want)
	}
	if got := test(t, checkFirst); strings.ReplaceAll(got, checkFirst, testFirst) != wantTest {
		t.Errorf("test after check = %q, want %q", got, wantTest)
	}
	for range 2 {
		if got := check(t, testFirst); got != wantCheck {
			t.Errorf("check after test = %q, want %q", got, wantCheck)
		}
	}
}

func childSemiJoinPositionProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	return root
}

func childSemiJoinPositionSource(t *testing.T, name, suffix string) (string, string) {
	t.Helper()
	source, err := os.ReadFile(filepath.Join(childSemiJoinDeployFixture, name+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	original := "ChildDirectOr"
	if name == "grouped" {
		original = "ChildGroupedOr"
	}
	return strings.ReplaceAll(string(source), original, original+suffix), original + suffix
}

func childSemiJoinPositionDiagnostics(t *testing.T, root string) map[string][]nativeSemaProblem {
	t.Helper()
	result, err := runCheck(context.Background(), []string{"--project", root, "--json", "--no-cache"}, io.Discard, io.Discard)
	if err != nil || !result.HasErrors() {
		t.Fatalf("unexpected project check result: %v, %v", err, result.Summary)
	}
	got := make(map[string][]nativeSemaProblem)
	for _, d := range result.Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		if d.Range == nil {
			t.Fatalf("missing range for %s: %s", d.File, d.Message)
		}
		className := strings.TrimSuffix(filepath.Base(d.File), ".cls")
		got[className] = append(got[className], nativeSemaProblem{Line: d.Range.Start.Line, Column: d.Range.Start.Column, Message: d.Message})
	}
	return got
}
