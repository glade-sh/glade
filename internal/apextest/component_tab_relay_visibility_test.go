package apextest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

const componentTabRelayDir = "testdata/conformance/component_tab_relay_visibility"

// componentTabRelayProject deploys the Road app and component tabs with no
// permission set and no assignment, as the native grid did.
func componentTabRelayProject(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	conformance := "testdata/conformance"
	copyTreePlain(t, filepath.Join(conformance, "case159_component_tab_identity/project/force-app"), filepath.Join(root, "force-app"))
	base := filepath.Join(root, "force-app/main/default")
	if err := os.RemoveAll(filepath.Join(base, "permissionsets")); err != nil {
		t.Fatal(err)
	}
	copyTreePlain(t, filepath.Join(conformance, "case159_component_tabs/project/force-app/main/default/classes/Case159TabProbe.cls"), filepath.Join(base, "classes/Case159TabProbe.cls"))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","orgName":"Conformance"}`)
	return root, base
}

func setComponentTabRelayAPI(t *testing.T, root, base, api string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(base, "classes"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if name, ok := strings.CutSuffix(entry.Name(), ".cls"); ok {
			writeFile(t, filepath.Join(base, "classes", name+".cls-meta.xml"), gapClassMeta(api))
		}
	}
	if triggers, err := os.ReadDir(filepath.Join(base, "triggers")); err == nil {
		for _, entry := range triggers {
			if name, ok := strings.CutSuffix(entry.Name(), ".trigger"); ok {
				writeFile(t, filepath.Join(base, "triggers", name+".trigger-meta.xml"), gapTriggerMeta(api))
			}
		}
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
}

func runComponentTabRelay(t *testing.T, root, class string, methods int) map[string][]string {
	t.Helper()
	got := map[string][]string{}
	opts := Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) { got[method] = slices.Clone(lines) }}
	result := Run(loadTestIndex(t, root), opts)
	if result.Summary().Passed != methods {
		t.Fatalf("%s: %+v %+v %+v", class, result.Summary(), result.ExcludedClasses, result.Suites)
	}
	return got
}

// runComponentTabAnonymous runs one anonymous block at api against the
// project with its configured permission sets and returns the debug lines.
func runComponentTabAnonymous(t *testing.T, root, api, source string) []string {
	t.Helper()
	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	org := capturedFixtureOrg(t, index, api)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	machine := runner.newMachine()
	triggers, failures := compileProjectTriggers(index)
	if len(failures) != 0 {
		t.Fatalf("trigger compile: %v", failures)
	}
	for _, trigger := range triggers {
		if err := machine.RegisterTrigger(trigger); err != nil {
			t.Fatal(err)
		}
	}
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	// Run the jobs the block enqueued, as the CLI does after the block.
	if err := machine.DrainAsync(&result); err != nil {
		t.Fatal(err)
	}
	return result.Debug
}

// NATIVE describeTabs hides ungranted component tabs in a one-level relay
// testdata/conformance/component_tab_relay_visibility/org.tsv:2-39 istest 50.0-68.0
// (grid probes: identity and tabs helpers, every API from 50.0 to 68.0).
func TestComponentTabRelayDefaultVisibilityNative(t *testing.T) {
	rows, err := readTSV(filepath.Join(componentTabRelayDir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+19*2 || strings.Join(rows[0], ",") != "source_api,method,observation" {
		t.Fatal("incomplete native rows")
	}
	root, base := componentTabRelayProject(t)
	const class = "TabRelayProbe"
	writeFile(t, filepath.Join(base, "classes", class+".cls"), `@IsTest private class TabRelayProbe {
    @IsTest static void identity() {
        System.debug('OBSERVED|identity|' + JSON.serialize(Case159TabEquality.observe()));
    }
    @IsTest static void tabs() {
        System.debug('OBSERVED|tabs|' + JSON.serialize(Case159TabProbe.observe()));
    }
}`)
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		setComponentTabRelayAPI(t, root, base, api)
		got := runComponentTabRelay(t, root, class, 2)
		for _, row := range rows[1:] {
			if row[0] != api {
				continue
			}
			want := []string{"OBSERVED|" + row[1] + "|" + row[2]}
			if !slices.Equal(got[row[1]], want) {
				t.Errorf("API %s %s: Glade %q, native %q", api, row[1], got[row[1]], want)
			}
		}
	}
}

// componentTabGrantFixtures are the capnow captures of the grant filter. Each
// project deploys its classes and triggers at the row's API (the org reported
// class_api equal to api on every row) and assigns the permission sets in
// project/assign-permsets.txt to the running user before the run.
var componentTabGrantFixtures = []string{
	"testdata/conformance/component_tab_grant_contexts",
	"testdata/conformance/component_tab_grant_shapes",
	"testdata/conformance/component_tab_grant_origins",
}

// NATIVE describeTabs grant filter on component tabs
//   - testdata/conformance/component_tab_grant_contexts/org.tsv:2-101 istest
//     and anonymous 50.0 58.0 62.0 66.0 68.0: relay, public test class,
//     @TestSetup, SeeAllData, startTest/stopTest, virtual, abstract and
//     @TestVisible helpers, property getter, Flow action, testMethod, two
//     ungranted apps, with sharing helper and test class, runAs self, depth
//     two, instance method, Queueable, trigger, anonymous helper.
//   - testdata/conformance/component_tab_grant_shapes/org.tsv:2-71 istest and
//     anonymous 50.0 58.0 62.0 66.0 68.0: without and inherited sharing,
//     global helper, inner-class method, helper in the same or another test
//     class, runAs a Standard User, future, batch, partial grants (app only,
//     tabs only, app plus one tab, full) through a helper, in the test method
//     and in anonymous Apex, anonymous direct and helper calls.
//   - testdata/conformance/component_tab_grant_origins/org.tsv:2-21 istest and
//     anonymous 50.0 58.0 62.0 66.0 68.0: Schedulable and platform-event
//     origins, anonymous sharing, depth, instance and property shapes, and an
//     anonymous trigger origin.
//
// An istest row is Passed when Salesforce returned the probe's asserted value;
// a Failed row carries the native value in its assertion message.
func TestComponentTabGrantContextsNative(t *testing.T) {
	for _, dir := range componentTabGrantFixtures {
		t.Run(filepath.Base(dir), func(t *testing.T) { replayComponentTabGrantRows(t, dir) })
	}
}

func replayComponentTabGrantRows(t *testing.T, dir string) {
	t.Helper()
	rows, err := readTSV(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 || strings.Join(rows[0], ",") != "id,api,route,compiled,success,outcome,class_api,trigger_api,residue" {
		t.Fatal("incomplete native rows")
	}
	assignments, err := os.ReadFile(filepath.Join(dir, "project/assign-permsets.txt"))
	if err != nil {
		t.Fatal(err)
	}
	cases, err := readTSV(filepath.Join(dir, "project/cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, row := range cases[1:] {
		files[row[0]] = row[2]
	}
	var apis []string
	for _, row := range rows[1:] {
		if files[row[0]] == "" {
			t.Fatalf("no probe for native row %q", row)
		}
		// An anonymous row reports no class API when the block calls no class.
		if !strings.EqualFold(row[3], "true") || (row[6] != row[1] && !(row[2] == "anonymous" && row[6] == "n/a")) {
			t.Fatalf("row is not same-API compiled evidence: %q", row)
		}
		if !slices.Contains(apis, row[1]) {
			apis = append(apis, row[1])
		}
	}
	// The capture deployed every phase with the highest phase API as the
	// project's sourceApiVersion; each class and trigger carried the phase API.
	manifest := slices.MaxFunc(apis, func(a, b string) int {
		x, _ := apexversion.Major(a)
		y, _ := apexversion.Major(b)
		return x - y
	})
	for _, api := range apis {
		root := t.TempDir()
		copyTreePlain(t, filepath.Join(dir, "project/force-app"), filepath.Join(root, "force-app"))
		err := filepath.WalkDir(filepath.Join(root, "force-app"), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, "-meta.xml") {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return os.WriteFile(path, []byte(strings.ReplaceAll(string(data), "__API__", api)), 0o600)
		})
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","orgName":"Conformance"}`)
		writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, manifest))
		writeCapturedAssignments(t, root, strings.Fields(string(assignments))...)
		var classes []string
		for _, row := range rows[1:] {
			if row[1] == api && row[2] == "istest" {
				classes = append(classes, files[row[0]])
			}
		}
		outcomes := map[string]*testreport.Problem{}
		ran := map[string]bool{}
		if len(classes) > 0 {
			report := Run(loadTestIndex(t, root), Options{SelectedClasses: classes, NoDiskCache: true, Parallelism: 1})
			for _, suite := range report.Suites {
				for _, result := range suite.Cases {
					ran[result.ClassName] = true
					outcomes[result.ClassName] = result.Problem
				}
			}
		}
		for line, row := range rows[1:] {
			if row[1] != api {
				continue
			}
			cite := fmt.Sprintf("NATIVE %s %s/org.tsv:%d %s %s", row[0], dir, line+2, row[2], api)
			switch row[2] {
			case "istest":
				class := files[row[0]]
				problem, ok := outcomes[class], ran[class]
				switch {
				case !ok:
					t.Errorf("%s: Glade did not run %s", cite, class)
				case row[4] == "Passed" && problem != nil:
					t.Errorf("%s: native Passed; Glade %s: %s", cite, problem.Type, problem.Message)
				case row[4] == "Failed" && problem == nil:
					t.Errorf("%s: native %q; Glade Passed", cite, row[5])
				case row[4] == "Failed" && !strings.Contains(row[5], problem.Type+": "+problem.Message):
					t.Errorf("%s: native %q; Glade %s: %s", cite, row[5], problem.Type, problem.Message)
				}
			case "anonymous":
				body, err := os.ReadFile(filepath.Join(dir, "project", files[row[0]]))
				if err != nil {
					t.Fatal(err)
				}
				want := strings.ReplaceAll(row[5], "&#124;", "|")
				if got := runComponentTabAnonymous(t, root, api, string(body)); !slices.Contains(got, want) {
					t.Errorf("%s: native %q; Glade %q", cite, want, got)
				}
			default:
				t.Fatalf("unknown route in %q", row)
			}
		}
	}
}

const componentTabRelayCount = `
        Set<String> names = new Set<String>{'RoadLwc','RoadLwcAgain','RoadLwcTwo','RoadAura','RoadAuraTwo'};
        Set<String> seen = new Set<String>();
        for (Schema.DescribeTabSetResult app : Schema.describeTabs()) {
            for (Schema.DescribeTabResult tab : app.getTabs()) {
                if (names.contains(tab.getName())) seen.add(tab.getName());
            }
        }
        return seen.size();`

// TestComponentTabGrantViewBoundaries pins the shapes outside the native rows
// at the merge-base result (all five Road tabs visible): a test class and its
// helper saved at different APIs, an anonymous block and its helper at
// different APIs, every class at API 49.0, a non-en_US running user, a
// namespaced org, and a Queueable enqueued by an anonymous block. The same-API cells are the native
// controls (component_tab_relay_visibility/org.tsv and the grant fixtures).
func TestComponentTabGrantViewBoundaries(t *testing.T) {
	root, base := componentTabRelayProject(t)
	writeFile(t, filepath.Join(base, "classes", "TabGrantHelper.cls"), "public class TabGrantHelper {\n    public static Integer count() {"+componentTabRelayCount+"\n    }\n}")
	writeFile(t, filepath.Join(base, "classes", "TabGrantJob.cls"), "public class TabGrantJob implements Queueable {\n    public void execute(QueueableContext context) { System.debug('COUNT|anonQueueable|' + TabGrantHelper.count()); }\n}")
	writeFile(t, filepath.Join(base, "classes", "TabGrantBoundaryTest.cls"), `@IsTest private class TabGrantBoundaryTest {
    static void emit(String cell, Integer value) { System.debug('COUNT|' + cell + '|' + value); }
    @IsTest static void relay() { emit('relay', TabGrantHelper.count()); }
    @IsTest static void direct() {`+strings.ReplaceAll(componentTabRelayCount, "return seen.size();", "emit('direct', seen.size());")+`
    }
    @IsTest static void foreignLocale() {
        User me = [SELECT ProfileId FROM User WHERE Id = :UserInfo.getUserId()];
        User other = new User(Alias = 'tgde', Email = 'tab.grant.de@example.com', EmailEncodingKey = 'UTF-8', LastName = 'Tab',
            LanguageLocaleKey = 'de', LocaleSidKey = 'de_DE', ProfileId = me.ProfileId, TimeZoneSidKey = 'Europe/Berlin',
            UserName = 'tab.grant.de@example.com');
        insert other;
        Integer value;
        System.runAs(other) { value = TabGrantHelper.count(); }
        emit('foreignLocale', value);
    }
}`)
	check := func(t *testing.T, got map[string][]string, cell, want string) {
		t.Helper()
		if line := "COUNT|" + cell + "|" + want; !slices.Contains(got[cell], line) {
			t.Errorf("%s: Glade %q, want %q", cell, got[cell], line)
		}
	}
	for _, chain := range []struct{ test, helper, relay string }{
		{"62.0", "62.0", "0"}, // same-API control (native)
		{"68.0", "60.0", "5"},
		{"60.0", "68.0", "5"},
		{"50.0", "60.0", "5"},
		{"50.0", "50.0", "0"}, // same-API control (native)
		{"49.0", "49.0", "0"}, // both run at 50.0 (docs/RELEASE_POLICY.md)
	} {
		t.Run("test"+chain.test+"-helper"+chain.helper, func(t *testing.T) {
			setComponentTabRelayAPI(t, root, base, chain.test)
			writeFile(t, filepath.Join(base, "classes", "TabGrantHelper.cls-meta.xml"), gapClassMeta(chain.helper))
			got := runComponentTabRelay(t, root, "TabGrantBoundaryTest", 3)
			check(t, got, "relay", chain.relay)
			if chain.test == chain.helper {
				check(t, got, "direct", chain.relay)
				// Same API, non-en_US runAs user: merge base.
				check(t, got, "foreignLocale", "5")
			}
		})
	}
	t.Run("namespacedOrg", func(t *testing.T) {
		setComponentTabRelayAPI(t, root, base, "62.0")
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"tgns","sourceApiVersion":"62.0"}`)
		got := runComponentTabRelay(t, root, "TabGrantBoundaryTest", 3)
		check(t, got, "relay", "5")
		check(t, got, "direct", "5")
	})
	for _, chain := range []struct{ anonymous, helper, want string }{
		{"62.0", "62.0", "0"}, // same-API control (native)
		{"68.0", "60.0", "5"},
		{"49.0", "49.0", "5"},
	} {
		t.Run("anonymous"+chain.anonymous+"-helper"+chain.helper, func(t *testing.T) {
			setComponentTabRelayAPI(t, root, base, chain.anonymous)
			writeFile(t, filepath.Join(base, "classes", "TabGrantHelper.cls-meta.xml"), gapClassMeta(chain.helper))
			got := runComponentTabAnonymous(t, root, chain.anonymous, "System.debug('COUNT|anonymous|' + TabGrantHelper.count());")
			if line := "COUNT|anonymous|" + chain.want; !slices.Contains(got, line) {
				t.Errorf("Glade %q, want %q", got, line)
			}
		})
	}
	t.Run("anonymousQueueable", func(t *testing.T) {
		setComponentTabRelayAPI(t, root, base, "62.0")
		got := runComponentTabAnonymous(t, root, "62.0", "System.enqueueJob(new TabGrantJob());")
		if !slices.Contains(got, "COUNT|anonQueueable|5") {
			t.Errorf("anonymous Queueable: Glade %q, merge base COUNT|anonQueueable|5", got)
		}
	})
}

// TestComponentTabRelayGrants replays the grant filter through a helper on
// the Road app. Full grants show every tab: NATIVE component-tab-relay-granted
// testdata/conformance/case159_component_tab_identity/org.tsv:2-4 istest 62.0
// 67.0 68.0. Partial grants follow the same app-and-tab rule as the direct
// route: NATIVE relayPartialGrants
// testdata/conformance/component_tab_grant_shapes/org.tsv:47-51 istest 50.0
// 58.0 62.0 66.0 68.0 (app only 0, tabs only 0, app plus one tab 1, full 2).
func TestComponentTabRelayGrants(t *testing.T) {
	for _, route := range []struct{ name, want string }{{"granted", "5"}, {"AppOnly", "0"}, {"TabOnly", "0"}, {"AppOneTab", "1"}} {
		t.Run(route.name, func(t *testing.T) {
			root, base := componentTabRelayProject(t)
			writeFile(t, filepath.Join(base, "classes", "TabRelayGrantHelper.cls"), "public class TabRelayGrantHelper {\n    public static Integer count() {"+componentTabRelayCount+"\n    }\n}")
			writeFile(t, filepath.Join(base, "classes", "TabRelayGrantTest.cls"), "@IsTest private class TabRelayGrantTest {\n    @IsTest static void relay() { System.debug('COUNT|relay|' + TabRelayGrantHelper.count()); }\n}")
			var settings strings.Builder
			if route.name != "TabOnly" {
				settings.WriteString("<applicationVisibilities><application>RoadClassic</application><visible>true</visible></applicationVisibilities>")
			}
			settings.WriteString("<label>Relay Tab Access</label>")
			tabs := []string{"RoadLwc", "RoadLwcAgain", "RoadLwcTwo", "RoadAura", "RoadAuraTwo"}
			if route.name == "AppOneTab" {
				tabs = tabs[:1]
			}
			if route.name != "AppOnly" {
				for _, tab := range tabs {
					fmt.Fprintf(&settings, "<tabSettings><tab>%s</tab><visibility>Visible</visibility></tabSettings>", tab)
				}
			}
			writeFile(t, filepath.Join(base, "permissionsets", "RelayTabAccess.permissionset-meta.xml"), `<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata">`+settings.String()+"</PermissionSet>")
			writeCapturedAssignments(t, root, "RelayTabAccess")
			for _, api := range []string{"50.0", "62.0", "68.0"} {
				setComponentTabRelayAPI(t, root, base, api)
				got := runComponentTabRelay(t, root, "TabRelayGrantTest", 1)
				if want := []string{"COUNT|relay|" + route.want}; !slices.Equal(got["relay"], want) {
					t.Errorf("API %s %s: Glade %q, want %q", api, route.name, got["relay"], want)
				}
			}
		})
	}
}
