package apextest

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

const (
	workCapacityMultiRowFixture = "testdata/conformance/work_capacity_multirow_fault"
	workCapacityContextFixture  = "testdata/conformance/work_capacity_insert_contexts"
)

// The incident number varies per run. The bracketed code repeats.
var workCapacityIncident = regexp.MustCompile(`^Internal Salesforce Error: -?[0-9]+-[0-9]+ \((-?[0-9]+)\) \((-?[0-9]+)\)$`)

// workCapacityIncidentCode returns the repeated code of an internal error
// message, or "" when the message has another shape.
func workCapacityIncidentCode(message string) string {
	match := workCapacityIncident.FindStringSubmatch(message)
	if match == nil || match[1] != match[2] {
		return ""
	}
	return match[1]
}

// The key probe inserts three dynamically built children in a saved test on
// a default Developer org: an explicit null ServiceTerritoryId, then two new
// ServiceTerritory parents. WorkCapacityLimit (55-68) and
// WorkCapacityAvailability (58-68) end the test with an uncatchable internal
// error after the describe lines. Earlier APIs report the absent field or
// object; WorkCapacityUsage is the control.
//
// NATIVE work-capacity-multirow-absent work_capacity_multirow_fault/grid.tsv:2-16 istest 50.0-54.0
// NATIVE work-capacity-multirow-limit-fault work_capacity_multirow_fault/grid.tsv:18 istest 55.0
// NATIVE work-capacity-multirow-availability-absent work_capacity_multirow_fault/grid.tsv:17 istest 55.0
// NATIVE work-capacity-multirow-availability-absent work_capacity_multirow_fault/grid.tsv:23 istest 57.0
// NATIVE work-capacity-multirow-availability-fault work_capacity_multirow_fault/grid.tsv:26 istest 58.0
// NATIVE work-capacity-multirow-limit-fault work_capacity_multirow_fault/grid.tsv:27 istest 58.0
// NATIVE work-capacity-multirow-availability-fault work_capacity_multirow_fault/grid.tsv:38 istest 62.0
// NATIVE work-capacity-multirow-limit-fault work_capacity_multirow_fault/grid.tsv:39 istest 62.0
// NATIVE work-capacity-multirow-availability-fault work_capacity_multirow_fault/grid.tsv:53 istest 67.0
// NATIVE work-capacity-multirow-limit-fault work_capacity_multirow_fault/grid.tsv:54 istest 67.0
// NATIVE work-capacity-multirow-availability-fault work_capacity_multirow_fault/grid.tsv:56 istest 68.0
// NATIVE work-capacity-multirow-limit-fault work_capacity_multirow_fault/grid.tsv:57 istest 68.0
// NATIVE work-capacity-multirow-usage-control work_capacity_multirow_fault/grid.tsv:58 istest 68.0
func TestWorkCapacityMultiRowKeyProbeNative(t *testing.T) {
	rows := readNativeTSV(t, filepath.Join(workCapacityMultiRowFixture, "grid.tsv"))
	if len(rows) != 57 {
		t.Fatalf("found %d native rows, want 57", len(rows))
	}
	helper := readFixtureFile(t, filepath.Join("testdata/conformance/saved_lookup_inputs", "OracleNullOrder.cls"))
	byAPI := map[string][]map[string]string{}
	for _, row := range rows {
		byAPI[row["api"]] = append(byAPI[row["api"]], row)
	}
	faults := 0
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		native := byAPI[api]
		if len(native) != 3 {
			t.Fatalf("found %d native rows at %s, want 3", len(native), api)
		}
		t.Run(api, func(t *testing.T) {
			var methods strings.Builder
			for _, row := range native {
				object, field, _ := strings.Cut(row["method"], "_")
				fmt.Fprintf(&methods, "@IsTest static void %s(){OracleNullOrder.probe('%s','%s');}\n", row["method"], object, field)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
			for name, source := range map[string]string{
				"OracleNullOrder":  helper,
				"WorkCapacityKeys": "@IsTest private class WorkCapacityKeys{\n" + methods.String() + "}",
			} {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", gapClassMeta(api))
			}
			debug := map[string][]string{}
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1,
				debugSink: func(_, method string, lines []string) { debug[method] = slices.Clone(lines) }})
			results := map[string]*testreport.Problem{}
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					results[result.MethodName] = result.Problem
				}
			}
			for _, row := range native {
				method := row["method"]
				var want []string
				if err := json.Unmarshal([]byte(row["debug"]), &want); err != nil {
					t.Fatal(err)
				}
				problem, ran := results[method]
				if !ran {
					t.Errorf("%s did not run", method)
					continue
				}
				switch row["status"] {
				case "pass":
					if problem != nil {
						t.Errorf("%s: Glade failed %q; native passed", method, problem.Message)
					}
				case "fail":
					faults++
					wantCode := workCapacityIncidentCode(row["message"])
					if wantCode == "" {
						t.Fatalf("unexpected native message %q", row["message"])
					}
					if problem == nil || workCapacityIncidentCode(problem.Message) != wantCode {
						got := "<passed>"
						if problem != nil {
							got = problem.Message
						}
						t.Errorf("%s: Glade %q; native %q", method, got, row["message"])
					}
				default:
					t.Fatalf("unexpected native status %q", row["status"])
				}
				if !slices.Equal(debug[method], want) {
					t.Errorf("%s debug\n got %q\nwant %q", method, debug[method], want)
				}
			}
		})
	}
	if faults != 25 {
		t.Fatalf("checked %d native faults, want 25", faults)
	}
}

// workCapacityStepOutcome splits one captured outcome column into the
// per-method result text. A DmlException message contains "; ", so methods
// are split on the method-name boundary.
var workCapacityStepName = regexp.MustCompile(`(?:^|; )(s[0-9]{2}[A-Za-z]+)=Fail `)

func workCapacityStepOutcomes(t *testing.T, outcome string) map[string]string {
	t.Helper()
	marks := workCapacityStepName.FindAllStringSubmatchIndex(outcome, -1)
	out := make(map[string]string, len(marks))
	for i, mark := range marks {
		end := len(outcome)
		if i+1 < len(marks) {
			end = marks[i+1][0]
		}
		out[outcome[mark[2]:mark[3]]] = outcome[mark[1]:end]
	}
	if len(out) != 14 {
		t.Fatalf("parsed %d step outcomes, want 14: %q", len(out), outcome)
	}
	return out
}

// workCapacityStepFaults are the multi-row inserts the capture ran. Each one
// ends the saved test with an internal error that a catch block in the
// helper class does not see. The code inside the message depends on the
// calling stack; these rows prove only its shape.
var workCapacityStepFaults = map[string]string{
	"s06SystemNullLiveLive":  "insert as system, rows N,L,H",
	"s07PlainNullLiveLive":   "insert, rows N,L,H",
	"s11PlainNullLive":       "insert, rows N,L",
	"s13PartialNullLiveLive": "Database.insert(rows, false), rows N,L,H",
}

// workCapacityUnmodeledSteps disagree with Glade for reasons outside this
// rule, and stay at merge-base behavior:
//   - the single-row inserts, where native reports a catchable validation
//     error (StartDate or ServiceTerritoryId) that Glade does not model
//     (workCapacityKnownDivergences);
//   - newSObject(null, true) population, where Glade also populates
//     CurrencyIsoCode, and IsSvcTerrOnlyLimit before API 62.
var workCapacityUnmodeledSteps = []string{
	"s03NewSObject", "s04Filled",
	"s08PlainNullOne", "s09PlainLiveOne", "s10PlainOmittedOne", "s12SystemNullOne",
}

// workCapacityResult is the named test result as the capture prints it.
func workCapacityResult(problem *testreport.Problem) string {
	switch {
	case problem == nil:
		return "<passed>"
	case problem.Type == "" || workCapacityIncidentCode(problem.Message) != "":
		return problem.ResultMessage()
	}
	return problem.Type + ": " + problem.ResultMessage()
}

// The step capture runs the key probe's statement on each insert route. A
// public without sharing helper class builds rows with newSObject(null, true),
// fills the required fields and then puts ServiceTerritoryId. The @IsTest
// class reports each step through a failed assertion.
//
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:2 istest 55.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:3 istest 57.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:4 istest 58.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:5 istest 59.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:6 istest 62.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:7 istest 67.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:8 istest 68.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:9 istest 55.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:10 istest 57.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:11 istest 58.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:12 istest 59.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:13 istest 62.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:14 istest 67.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:15 istest 68.0
func TestWorkCapacityMultiRowStepsNative(t *testing.T) {
	rows := readNativeTSV(t, filepath.Join(workCapacityMultiRowFixture, "steps.tsv"))
	classes := tier2ProbeClasses(t, filepath.Join(workCapacityMultiRowFixture, "classes"))
	checked, faults := 0, 0
	for line, row := range rows {
		if row["route"] != "istest" {
			continue
		}
		class := map[string]string{"wcap_limit_steps": "WcapLimitSteps", "wcap_avail_steps": "WcapAvailSteps"}[row["id"]]
		if class == "" || row["class_api"] != row["api"] {
			t.Fatalf("unexpected native row %d: %v", line+2, row)
		}
		native := workCapacityStepOutcomes(t, row["outcome"])
		t.Run(class+"/"+row["api"], func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, row["api"], classes, nil, nil, nativeBoundaryMetadata{scratchDefinition: plainLookupOrg})
			run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			got := map[string]string{}
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					got[result.MethodName] = workCapacityResult(result.Problem)
				}
			}
			for method, want := range native {
				if slices.Contains(workCapacityUnmodeledSteps, method) {
					continue
				}
				checked++
				if _, fault := workCapacityStepFaults[method]; fault && workCapacityIncidentCode(want) != "" {
					faults++
					if workCapacityIncidentCode(got[method]) == "" {
						t.Errorf("%s (%s): Glade %q; native %q", method, workCapacityStepFaults[method], got[method], want)
					}
					continue
				}
				if got[method] != want {
					t.Errorf("%s: Glade %q; native %q", method, got[method], want)
				}
			}
		})
	}
	// 14 rows; 8 compared steps each. Faults: 7 Limit APIs and 5
	// Availability APIs, four routes each.
	if checked != 112 || faults != 48 {
		t.Fatalf("checked %d steps and %d faults, want 112 and 48", checked, faults)
	}
}

// workCapacityBoundaryCase is one saved project built from the capture's
// helper and extra sources.
type workCapacityBoundaryCase struct {
	name    string
	api     string
	classes map[string]string
	// classAPIs pins individual classes to another API (relay chain).
	classAPIs map[string]string
	scratch   string
	trigger   bool
	// faultWanted marks a cell that must fault. Other cells keep the
	// merge-base result in workCapacityBoundaryMergeBase.
	faultWanted bool
}

const workCapacityReport = "static void report(String v) { System.assert(false, 'CAPTURE|' + v); }\n"

func workCapacityStepTest(body string) string {
	return "@IsTest private class WcapBoundary {\n" + workCapacityReport + body + "\n}"
}

// The callers the context capture ran, as saved sources. The with sharing
// class and the trigger run the helper's rows through their own frame.
const (
	workCapacityShared = `public with sharing class WcapShared { public static String run(String o, String shape) {
		List<SObject> r = WcapStep.rows(o, shape, WcapStep.territories());
		try { insert r; return 'inserted=' + r.size(); } catch (Exception e) { return 'EXC ' + e.getTypeName(); } } }`
	workCapacityInherited = `public inherited sharing class WcapInherited { public static String run(String o, String shape) {
		List<SObject> r = WcapStep.rows(o, shape, WcapStep.territories());
		try { insert r; return 'inserted=' + r.size(); } catch (Exception e) { return 'EXC ' + e.getTypeName(); } } }`
	workCapacityTriggerProbe = `public class WcapTriggerProbe { public static String target; public static String result; }`
	workCapacityTrigger      = `trigger WcapAccountTrigger on Account (after insert) {
		WcapTriggerProbe.result = WcapStep.plainInsert(WcapTriggerProbe.target, 'NLH'); }`
)

func workCapacityPlainMethod(name, object, shape string) string {
	return "@IsTest static void " + name + "() { report(WcapStep.plainInsert('" + object + "', '" + shape + "')); }\n"
}

func workCapacityUserModeMethod(name, object string) string {
	return "@IsTest static void " + name + `() {
		List<SObject> r = WcapStep.rows('` + object + `', 'NLH', WcapStep.territories());
		try { insert as user r; report('inserted'); } catch (Exception e) { report('EXC ' + e.getTypeName()); } }
`
}

func workCapacityRunAsMethod(name, object string) string {
	return "@IsTest static void " + name + `() {
		System.runAs(new User(Id = UserInfo.getUserId())) { report(WcapStep.plainInsert('` + object + `', 'NLH')); } }
`
}

func workCapacityTriggerMethod(name, object string) string {
	return "@IsTest static void " + name + `() {
		WcapTriggerProbe.target = '` + object + `';
		insert new Account(Name = 'WC trigger'); report(WcapTriggerProbe.result); }
`
}

// workCapacityNativeMethods rebuilds the capture's saved methods. The probe
// sources were not kept with the rows (RUN-FACTS.txt); the method name and
// the review that ran the capture give the object, the rows and the caller.
var workCapacityNativeMethods = map[string]string{
	"availLN":       workCapacityPlainMethod("availLN", "WorkCapacityAvailability", "LN"),
	"availN":        workCapacityPlainMethod("availN", "WorkCapacityAvailability", "N"),
	"availNLL":      workCapacityPlainMethod("availNLL", "WorkCapacityAvailability", "NLL"),
	"limitLN":       workCapacityPlainMethod("limitLN", "WorkCapacityLimit", "LN"),
	"limitN":        workCapacityPlainMethod("limitN", "WorkCapacityLimit", "N"),
	"limitNLHL":     workCapacityPlainMethod("limitNLHL", "WorkCapacityLimit", "NLHL"),
	"limitNLL":      workCapacityPlainMethod("limitNLL", "WorkCapacityLimit", "NLL"),
	"limitNN":       workCapacityPlainMethod("limitNN", "WorkCapacityLimit", "NN"),
	"limitNO":       workCapacityPlainMethod("limitNO", "WorkCapacityLimit", "NO"),
	"limitOLH":      workCapacityPlainMethod("limitOLH", "WorkCapacityLimit", "OLH"),
	"usageNLH":      workCapacityPlainMethod("usageNLH", "WorkCapacityUsage", "NLH"),
	"runAsAdmin":    workCapacityRunAsMethod("runAsAdmin", "WorkCapacityLimit"),
	"userMode":      workCapacityUserModeMethod("userMode", "WorkCapacityLimit"),
	"triggerOrigin": workCapacityTriggerMethod("triggerOrigin", "WorkCapacityLimit"),
	"withSharing":   "@IsTest static void withSharing() { report(WcapShared.run('WorkCapacityLimit', 'NLH')); }\n",
}

// workCapacityKnownDivergences are captured cells where Salesforce raises a
// catchable error that this change does not model: the single-row validation
// messages, the WorkCapacityUsage feature check on this helper's route, and
// the API 55 user-mode SecurityException. Glade still inserts the rows. The
// test checks only that the multi-row fault does not reach them.
var workCapacityKnownDivergences = map[string]string{
	"limitN":   "INVALID_FIELD, Enter a start date that is after Today date. : [StartDate]",
	"availN":   "FIELD_INTEGRITY_EXCEPTION, Make a selection: [ServiceTerritoryId]",
	"usageNLH": "FIELD_INTEGRITY_EXCEPTION, Your changes can't be saved because the Work Capacity feature is disabled.",
	"userMode": "Actual: EXC System.SecurityException",
}

var workCapacityNativeName = regexp.MustCompile(`(?:^|; )([A-Za-z]+)=Fail `)

// TestWorkCapacityInsertContextsNative replays the shape and caller capture.
// Every multi-row insert the capture ran ends the saved test with an
// internal error: two to four rows, null, omitted and live values in any
// captured order, from a without sharing helper, a with sharing class, a
// runAs block for the running user, a trigger, and `insert as user` from 58.
//
// NATIVE work-capacity-multirow-shapes work_capacity_insert_contexts/org.tsv:2 istest 55.0
// NATIVE work-capacity-multirow-shapes work_capacity_insert_contexts/org.tsv:3 istest 58.0
// NATIVE work-capacity-multirow-shapes work_capacity_insert_contexts/org.tsv:4 istest 62.0
// NATIVE work-capacity-multirow-shapes work_capacity_insert_contexts/org.tsv:5 istest 67.0
// NATIVE work-capacity-multirow-shapes work_capacity_insert_contexts/org.tsv:6 istest 68.0
// NATIVE work-capacity-multirow-context work_capacity_insert_contexts/org.tsv:7 istest 55.0
// NATIVE work-capacity-multirow-context work_capacity_insert_contexts/org.tsv:8 istest 58.0
// NATIVE work-capacity-multirow-context work_capacity_insert_contexts/org.tsv:9 istest 62.0
// NATIVE work-capacity-multirow-context work_capacity_insert_contexts/org.tsv:10 istest 67.0
// NATIVE work-capacity-multirow-context work_capacity_insert_contexts/org.tsv:11 istest 68.0
func TestWorkCapacityInsertContextsNative(t *testing.T) {
	rows := readNativeTSV(t, filepath.Join(workCapacityContextFixture, "org.tsv"))
	helper := tier2ProbeClasses(t, filepath.Join(workCapacityMultiRowFixture, "classes"))["WcapStep"]
	faults, equal, divergent := 0, 0, 0
	for line, row := range rows {
		if row["route"] != "istest" {
			continue
		}
		if (row["id"] != "rvcap_shapes" && row["id"] != "rvcap_context") || row["class_api"] != row["api"] || row["success"] != "Failed" {
			t.Fatalf("unexpected native row %d: %v", line+2, row)
		}
		native := map[string]string{}
		marks := workCapacityNativeName.FindAllStringSubmatchIndex(row["outcome"], -1)
		for i, mark := range marks {
			end := len(row["outcome"])
			if i+1 < len(marks) {
				end = marks[i+1][0]
			}
			native[row["outcome"][mark[2]:mark[3]]] = row["outcome"][mark[1]:end]
		}
		if want := map[string]int{"rvcap_shapes": 11, "rvcap_context": 4}[row["id"]]; len(native) != want {
			t.Fatalf("row %d: parsed %d methods, want %d", line+2, len(native), want)
		}
		t.Run(row["id"]+"/"+row["api"], func(t *testing.T) {
			var body strings.Builder
			for method := range native {
				source, known := workCapacityNativeMethods[method]
				if !known {
					t.Fatalf("no replay for native method %s", method)
				}
				body.WriteString(source)
			}
			c := workCapacityBoundaryCase{api: row["api"], trigger: row["id"] == "rvcap_context", classes: map[string]string{
				"WcapStep": helper, "WcapShared": workCapacityShared, "WcapTriggerProbe": workCapacityTriggerProbe,
				"WcapBoundary": workCapacityStepTest(body.String()),
			}}
			got := runWorkCapacityBoundary(t, c)
			for method, want := range native {
				glade, ran := got[method]
				if !ran {
					t.Errorf("%s did not run", method)
					continue
				}
				_, divergence := workCapacityKnownDivergences[method]
				switch {
				case workCapacityIncidentCode(want) != "":
					faults++
					if workCapacityIncidentCode(glade) == "" {
						t.Errorf("%s: Glade %q; native %q", method, glade, want)
					}
				case divergence && strings.Contains(want, workCapacityKnownDivergences[method]):
					divergent++
					if workCapacityIncidentCode(glade) != "" {
						t.Errorf("%s: Glade %q; native %q", method, glade, want)
					}
				default:
					equal++
					if glade != want {
						t.Errorf("%s: Glade %q; native %q", method, glade, want)
					}
				}
			}
		})
	}
	// Shapes: 6 Limit faults at 5 APIs and 2 Availability faults at 4;
	// callers: 3 at 5 APIs plus user mode at 4. Equal: the three
	// Availability methods at 55, where the object is absent. Divergent:
	// limitN and usageNLH at 5 APIs, availN at 4, user mode at 55.
	if faults != 57 || equal != 3 || divergent != 15 {
		t.Fatalf("checked %d faults, %d equal and %d divergent cells, want 57, 3 and 15", faults, equal, divergent)
	}
}

// TestWorkCapacityMultiRowBoundaries checks captured cells at APIs between
// the captured ones, and holds every cell without a native row at its
// merge-base result.
//
// MERGE-BASE PIN: each entry of workCapacityBoundaryMergeBase is a cell no
// native row covers. The capture budget was spent before a request for them
// could run (work_capacity_insert_contexts/RUN-FACTS.txt), so the values are
// the merge base's, not Salesforce's.
func TestWorkCapacityMultiRowBoundaries(t *testing.T) {
	helper := tier2ProbeClasses(t, filepath.Join(workCapacityMultiRowFixture, "classes"))["WcapStep"]
	project := func(body string) map[string]string {
		return map[string]string{
			"WcapStep": helper, "WcapShared": workCapacityShared, "WcapInherited": workCapacityInherited,
			"WcapTriggerProbe": workCapacityTriggerProbe, "WcapBoundary": workCapacityStepTest(body),
		}
	}
	plain := func(object, shape string) map[string]string {
		return project(workCapacityPlainMethod("probe", object, shape))
	}
	const limit, availability = "WorkCapacityLimit", "WorkCapacityAvailability"
	helperCall := func(method, object, shape string) map[string]string {
		return project("@IsTest static void probe() { report(WcapStep." + method + "('" + object + "', '" + shape + "')); }")
	}
	direct := func(object, statement string) map[string]string {
		return project(`@IsTest static void probe() {
			List<SObject> r = WcapStep.rows('` + object + `', 'NLH', WcapStep.territories());
			try { ` + statement + `; report('inserted=' + r.size()); } catch (Exception e) { report('EXC ' + e.getTypeName()); } }`)
	}
	cases := []workCapacityBoundaryCase{
		// Captured statements at APIs between the captured ones
		// (steps.tsv:2-15 bracket each).
		{name: "limit-NLH-55", api: "55.0", classes: plain(limit, "NLH"), faultWanted: true},
		{name: "limit-NL-61", api: "61.0", classes: plain(limit, "NL"), faultWanted: true},
		{name: "availability-NLH-58", api: "58.0", classes: plain(availability, "NLH"), faultWanted: true},
		{name: "availability-NL-66", api: "66.0", classes: plain(availability, "NL"), faultWanted: true},
		// Below each object's first API (grid.tsv:14-25 show the object
		// or field absent there).
		{name: "limit-NLH-54", api: "54.0", classes: plain(limit, "NLH")},
		{name: "availability-NLH-57", api: "57.0", classes: plain(availability, "NLH")},
		// Row compositions outside the captured set.
		{name: "limit-OO-62", api: "62.0", classes: plain(limit, "OO")},
		{name: "limit-LH-62", api: "62.0", classes: plain(limit, "LH")},
		{name: "limit-NLHLH-62", api: "62.0", classes: plain(limit, "NLHLH")},
		{name: "availability-NO-62", api: "62.0", classes: plain(availability, "NO")},
		{name: "availability-OLH-62", api: "62.0", classes: plain(availability, "OLH")},
		{name: "availability-NN-62", api: "62.0", classes: plain(availability, "NN")},
		{name: "availability-NLHL-62", api: "62.0", classes: plain(availability, "NLHL")},
		// DML forms captured with rows N, L, H only, or not at all.
		{name: "limit-system-NL-62", api: "62.0", classes: helperCall("systemInsert", limit, "NL")},
		{name: "limit-partial-NL-62", api: "62.0", classes: helperCall("partialInsert", limit, "NL")},
		{name: "limit-database-all-or-none-62", api: "62.0", classes: direct(limit, "Database.insert(r)")},
		// User mode: captured for WorkCapacityLimit in the test method at
		// every API from 55 (TestWorkCapacityAnonymousFloorsNative).
		{name: "availability-user-mode-62", api: "62.0", classes: project(workCapacityUserModeMethod("probe", availability))},
		// Callers captured for WorkCapacityLimit rows N, L, H only.
		{name: "availability-runas-62", api: "62.0", classes: project(workCapacityRunAsMethod("probe", availability))},
		{name: "availability-with-sharing-62", api: "62.0", classes: project("@IsTest static void probe() { report(WcapShared.run('" + availability + "', 'NLH')); }")},
		{name: "availability-trigger-62", api: "62.0", trigger: true, classes: project(workCapacityTriggerMethod("probe", availability))},
		{name: "limit-with-sharing-NL-62", api: "62.0", classes: project("@IsTest static void probe() { report(WcapShared.run('" + limit + "', 'NL')); }")},
		// Sharing declarations and callers with no row.
		{name: "limit-inherited-sharing-62", api: "62.0", classes: project("@IsTest static void probe() { report(WcapInherited.run('" + limit + "', 'NLH')); }")},
		{name: "limit-test-method-62", api: "62.0", classes: direct(limit, "insert r")},
		// Typed rows, a relay through an older class, and an org with the
		// feature.
		{name: "limit-relay-older-helper-68", api: "68.0", classAPIs: map[string]string{"WcapStep": "66.0"}, classes: plain(limit, "NLH")},
		{name: "limit-typed-62", api: "62.0", classes: project(`@IsTest static void probe() {
			List<Id> ids = WcapStep.territories();
			List<WorkCapacityLimit> r = new List<WorkCapacityLimit>();
			for (Integer i = 0; i < 3; i++) r.add(new WorkCapacityLimit(LimitationValue = 1, StartDate = Date.today(), ServiceTerritoryId = i == 0 ? null : ids[i - 1]));
			try { insert r; report('inserted=' + r.size()); } catch (Exception e) { report('EXC ' + e.getTypeName()); } }`)},
		{name: "limit-feature-org-62", api: "62.0", scratch: `{"edition":"Developer","features":["WorkCapacity"]}`, classes: plain(limit, "NLH")},
	}
	if len(cases)-4 != len(workCapacityBoundaryMergeBase) {
		t.Fatalf("%d pinned cells, %d merge-base results", len(cases)-4, len(workCapacityBoundaryMergeBase))
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := runWorkCapacityBoundary(t, c)["probe"]
			if c.faultWanted {
				if workCapacityIncidentCode(got) == "" {
					t.Errorf("Glade %q; want the internal error", got)
				}
				return
			}
			want, pinned := workCapacityBoundaryMergeBase[c.name]
			if !pinned {
				t.Fatalf("no merge-base result pinned; Glade %q", got)
			}
			if got != want {
				t.Errorf("Glade %q; merge base %q", got, want)
			}
		})
	}
}

// runWorkCapacityBoundary runs the case's WcapBoundary class and returns
// each method's result as the capture prints it.
func runWorkCapacityBoundary(t *testing.T, c workCapacityBoundaryCase) map[string]string {
	t.Helper()
	scratch := c.scratch
	if scratch == "" {
		scratch = plainLookupOrg
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, c.api))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), scratch)
	for name, source := range c.classes {
		api := c.api
		if fixed := c.classAPIs[name]; fixed != "" {
			api = fixed
		}
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", gapClassMeta(api))
	}
	if c.trigger {
		path := filepath.Join(root, "force-app/main/default/triggers", "WcapAccountTrigger.trigger")
		writeFile(t, path, workCapacityTrigger)
		writeFile(t, path+"-meta.xml", gapTriggerMeta(c.api))
	}
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"WcapBoundary"}, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) == 0 {
		t.Fatalf("unexpected selection: %+v", run.Summary())
	}
	out := map[string]string{}
	for _, result := range run.Suites[0].Cases {
		out[result.MethodName] = workCapacityResult(result.Problem)
	}
	return out
}

// workCapacityBoundaryMergeBase holds the merge-base result of each cell
// without a native row. MERGE-BASE PIN: see TestWorkCapacityMultiRowBoundaries.
var workCapacityBoundaryMergeBase = map[string]string{
	"limit-NLH-54":                  "System.NullPointerException: Attempt to de-reference a null object",
	"availability-NLH-57":           "System.NullPointerException: Attempt to de-reference a null object",
	"limit-OO-62":                   "System.AssertException: Assertion Failed: CAPTURE|inserted=2",
	"limit-LH-62":                   "System.AssertException: Assertion Failed: CAPTURE|inserted=2",
	"limit-NLHLH-62":                "System.AssertException: Assertion Failed: CAPTURE|inserted=5",
	"availability-NO-62":            "System.AssertException: Assertion Failed: CAPTURE|inserted=2",
	"availability-OLH-62":           "System.AssertException: Assertion Failed: CAPTURE|inserted=3",
	"availability-NN-62":            "System.AssertException: Assertion Failed: CAPTURE|inserted=2",
	"availability-NLHL-62":          "System.AssertException: Assertion Failed: CAPTURE|inserted=4",
	"limit-system-NL-62":            "System.AssertException: Assertion Failed: CAPTURE|inserted=2",
	"limit-partial-NL-62":           "System.AssertException: Assertion Failed: CAPTURE|ok;ok",
	"limit-database-all-or-none-62": "System.AssertException: Assertion Failed: CAPTURE|inserted=3",
	"availability-user-mode-62":     "System.AssertException: Assertion Failed: CAPTURE|inserted",
	"availability-runas-62":         "System.AssertException: Assertion Failed: CAPTURE|inserted=3",
	"availability-with-sharing-62":  "System.AssertException: Assertion Failed: CAPTURE|inserted=3",
	"availability-trigger-62":       "System.AssertException: Assertion Failed: CAPTURE|inserted=3",
	"limit-with-sharing-NL-62":      "System.AssertException: Assertion Failed: CAPTURE|inserted=2",
	"limit-inherited-sharing-62":    "System.AssertException: Assertion Failed: CAPTURE|inserted=3",
	"limit-test-method-62":          "System.AssertException: Assertion Failed: CAPTURE|inserted=3",
	"limit-relay-older-helper-68":   "System.AssertException: Assertion Failed: CAPTURE|inserted=3",
	"limit-typed-62":                "System.AssertException: Assertion Failed: CAPTURE|inserted=3",
	"limit-feature-org-62":          "System.AssertException: Assertion Failed: CAPTURE|inserted=3",
}

// runWorkCapacityAnonymous runs anonymous Apex and returns the OBS lines it
// printed, or the error that ended the run.
func runWorkCapacityAnonymous(t *testing.T, api string, classes map[string]string, apex string) (string, *vm.RuntimeError) {
	t.Helper()
	return runWorkCapacityAnonymousAt(t, api, classes, nil, apex)
}

// runWorkCapacityAnonymousAt runs apex at api; a class named in classAPIs is
// saved at that API instead.
func runWorkCapacityAnonymousAt(t *testing.T, api string, classes, classAPIs map[string]string, apex string) (string, *vm.RuntimeError) {
	t.Helper()
	index := nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, classAPIs, nativeBoundaryMetadata{scratchDefinition: plainLookupOrg})
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	program, err := vm.CompileAnonymousWithOptions(routeProbeBody(apex), vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	_, err = runner.newMachine().Execute(program)
	var failure *vm.RuntimeError
	if !errors.As(err, &failure) {
		t.Fatalf("anonymous probe did not report: %v", err)
	}
	if flowRefsExceptionType(failure.Type) == "System.AssertException" {
		return strings.TrimPrefix(failure.ExceptionMessage(), "Assertion Failed: "), nil
	}
	return "", failure
}

func workCapacityAnonymousInsert(object, shape string) string {
	return "try { System.debug('OBS plain=' + WcapStep.plainInsert('" + object + "', '" + shape + "')); }\n" +
		"catch (Exception e) { System.debug('OBS caught=' + e.getTypeName()); }"
}

var workCapacityAnonymousFault = regexp.MustCompile(`^UNKNOWN_EXCEPTION: An unexpected error occurred\. Please include this ErrorId if you contact support: -?[0-9]+-[0-9]+ \((-?[0-9]+)\)`)

// TestWorkCapacityAnonymousNative replays the anonymous rows. The field is
// readable, writable and sortable in the anonymous body from 55. A captured
// multi-row insert fails the whole request with UNKNOWN_EXCEPTION past both
// catch blocks; the code in the message is fixed per object.
//
// NATIVE work-capacity-anonymous-field work_capacity_insert_contexts/org.tsv:12 anonymous 55.0
// NATIVE work-capacity-anonymous-field work_capacity_insert_contexts/org.tsv:13 anonymous 56.0
// NATIVE work-capacity-anonymous-field work_capacity_insert_contexts/org.tsv:14 anonymous 57.0
// NATIVE work-capacity-anonymous-field work_capacity_insert_contexts/org.tsv:15 anonymous 58.0
// NATIVE work-capacity-anonymous-field work_capacity_insert_contexts/org.tsv:16 anonymous 59.0
// NATIVE work-capacity-multirow-anonymous work_capacity_insert_contexts/org.tsv:17 anonymous 58.0
// NATIVE work-capacity-multirow-anonymous work_capacity_insert_contexts/org.tsv:18 anonymous 62.0
// NATIVE work-capacity-multirow-anonymous work_capacity_insert_contexts/org.tsv:19 anonymous 67.0
// NATIVE work-capacity-multirow-anonymous work_capacity_insert_contexts/org.tsv:20 anonymous 68.0
// NATIVE work-capacity-multirow-anonymous work_capacity_insert_contexts/org.tsv:21 anonymous 62.0
// NATIVE work-capacity-multirow-anonymous work_capacity_insert_contexts/org.tsv:22 anonymous 68.0
// NATIVE work-capacity-multirow-anonymous work_capacity_insert_contexts/org.tsv:23 anonymous 62.0
// NATIVE work-capacity-multirow-anonymous work_capacity_insert_contexts/org.tsv:24 anonymous 68.0
func TestWorkCapacityAnonymousNative(t *testing.T) {
	rows := readNativeTSV(t, filepath.Join(workCapacityContextFixture, "org.tsv"))
	helper := map[string]string{"WcapStep": tier2ProbeClasses(t, filepath.Join(workCapacityMultiRowFixture, "classes"))["WcapStep"]}
	fields := readFixtureFile(t, filepath.Join(workCapacityContextFixture, "wcap_anon_fields.apex"))
	inserts := map[string]string{
		"rvcap_anon_limit_nlh": workCapacityAnonymousInsert("WorkCapacityLimit", "NLH"),
		"rvcap_anon_limit_nl":  workCapacityAnonymousInsert("WorkCapacityLimit", "NL"),
		"rvcap_anon_avail_nlh": workCapacityAnonymousInsert("WorkCapacityAvailability", "NLH"),
	}
	checked := 0
	for line, row := range rows {
		if row["route"] != "anonymous" {
			continue
		}
		checked++
		t.Run(row["id"]+"/"+row["api"], func(t *testing.T) {
			if row["id"] == "rvcap_anon_fields" {
				if row["success"] != "True" {
					t.Fatalf("unexpected native row %d: %v", line+2, row)
				}
				got, failure := runWorkCapacityAnonymous(t, row["api"], helper, fields)
				if failure != nil || got != row["outcome"] {
					t.Errorf("Glade %q (%v); native %q", got, failure, row["outcome"])
				}
				return
			}
			apex, known := inserts[row["id"]]
			native := regexp.MustCompile(`<faultstring>([^<]+)</faultstring>`).FindStringSubmatch(row["outcome"])
			if !known || native == nil || row["success"] != "" {
				t.Fatalf("unexpected native row %d: %v", line+2, row)
			}
			want := workCapacityAnonymousFault.FindStringSubmatch(native[1])
			if want == nil {
				t.Fatalf("unexpected native fault %q", native[1])
			}
			got, failure := runWorkCapacityAnonymous(t, row["api"], helper, apex)
			if failure == nil || !failure.PlatformFault {
				t.Fatalf("Glade %q (%v); native %q", got, failure, native[1])
			}
			if code := workCapacityAnonymousFault.FindStringSubmatch(failure.Message); code == nil || code[1] != want[1] {
				t.Errorf("Glade %q; native %q", failure.Message, native[1])
			}
		})
	}
	if checked != 13 {
		t.Fatalf("checked %d anonymous rows, want 13", checked)
	}
}

// TestWorkCapacityAnonymousFloorsNative replays the all-version capture of
// the anonymous inserts, `insert as user` and runAs. Anonymous Apex that
// calls a without sharing class fails the request from each object's first
// API: 55 for WorkCapacityLimit rows N, L and N, L, H, and 58 for
// WorkCapacityAvailability rows N, L, H. Below that the object is absent.
// The called class writes ServiceTerritoryId at 55-57 too.
//
// Two native results are not modeled, and the test checks only that the
// multi-row fault does not reach them (workCapacityFloorDivergence):
//   - the API 55-57 user-mode SecurityException; Glade inserts the rows;
//   - the absent object below its first API in anonymous Apex and inside
//     runAs (NullPointerException from a null global describe token). The
//     merge base and HEAD still list the object on those two routes; that is
//     object visibility, which this change does not touch.
//
// NATIVE work-capacity-user-mode-security work_capacity_anonymous_floors/org.tsv:2-4 istest 55.0-57.0
// NATIVE work-capacity-user-mode-fault work_capacity_anonymous_floors/org.tsv:5-15 istest 58.0-68.0
// NATIVE work-capacity-runas-absent work_capacity_anonymous_floors/org.tsv:16-20 istest 50.0-54.0
// NATIVE work-capacity-runas-fault work_capacity_anonymous_floors/org.tsv:21-34 istest 55.0-68.0
// NATIVE work-capacity-anonymous-limit-absent work_capacity_anonymous_floors/org.tsv:35-39 anonymous 50.0-54.0
// NATIVE work-capacity-anonymous-limit-fault work_capacity_anonymous_floors/org.tsv:40-53 anonymous 55.0-68.0
// NATIVE work-capacity-anonymous-limit-absent work_capacity_anonymous_floors/org.tsv:54-58 anonymous 50.0-54.0
// NATIVE work-capacity-anonymous-limit-fault work_capacity_anonymous_floors/org.tsv:59-72 anonymous 55.0-68.0
// NATIVE work-capacity-anonymous-availability-absent work_capacity_anonymous_floors/org.tsv:73-80 anonymous 50.0-57.0
// NATIVE work-capacity-anonymous-availability-fault work_capacity_anonymous_floors/org.tsv:81-91 anonymous 58.0-68.0
func TestWorkCapacityAnonymousFloorsNative(t *testing.T) {
	const fixture = "testdata/conformance/work_capacity_anonymous_floors"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 90 {
		t.Fatalf("found %d native rows, want 90", len(rows))
	}
	classes := tier2ProbeClasses(t, filepath.Join(fixture, "classes"))
	helper := map[string]string{"Wc3Step": classes["Wc3Step"]}
	tests := map[string]struct{ class, method string }{
		"wc3_user_mode": {"Wc3UserModeTest", "userModeNLH"},
		"wc3_runas":     {"Wc3RunAsTest", "runAsRunnerNLH"},
	}
	faults, divergent := 0, 0
	for line, row := range rows {
		if row["class_api"] != row["api"] {
			t.Fatalf("unexpected native row %d: %v", line+2, row)
		}
		t.Run(row["id"]+"/"+row["api"], func(t *testing.T) {
			if probe, saved := tests[row["id"]]; saved {
				want, found := strings.CutPrefix(row["outcome"], probe.method+"=Fail ")
				if row["route"] != "istest" || row["success"] != "Failed" || !found {
					t.Fatalf("unexpected native row %d: %v", line+2, row)
				}
				index := nativeBoundaryIndexWithClassAPIs(t, row["api"], map[string]string{
					"Wc3Step": classes["Wc3Step"], probe.class: classes[probe.class],
				}, nil, nil, nativeBoundaryMetadata{scratchDefinition: plainLookupOrg})
				run := Run(index, Options{SelectedClasses: []string{probe.class}, NoDiskCache: true, Parallelism: 1})
				got, ran := "", false
				for _, suite := range run.Suites {
					for _, result := range suite.Cases {
						if result.MethodName == probe.method {
							got, ran = workCapacityResult(result.Problem), true
						}
					}
				}
				switch {
				case !ran:
					t.Fatalf("%s did not run", probe.method)
				case workCapacityIncidentCode(want) != "":
					faults++
					if workCapacityIncidentCode(got) == "" {
						t.Errorf("Glade %q; native %q", got, want)
					}
				case workCapacityFloorDivergence(want):
					divergent++
					if workCapacityIncidentCode(got) != "" {
						t.Errorf("Glade %q; native %q", got, want)
					}
				default:
					t.Fatalf("unexpected native outcome %q", want)
				}
				return
			}
			if row["route"] != "anonymous" {
				t.Fatalf("unexpected native row %d: %v", line+2, row)
			}
			apex := readFixtureFile(t, filepath.Join(fixture, row["id"]+".apex"))
			got, failure := runWorkCapacityAnonymous(t, row["api"], helper, apex)
			if row["success"] == "True" {
				if !workCapacityFloorDivergence(row["outcome"]) {
					t.Fatalf("unexpected native row %d: %v", line+2, row)
				}
				divergent++
				if failure != nil && failure.PlatformFault {
					t.Errorf("Glade %q; native %q", failure.Message, row["outcome"])
				}
				return
			}
			native := regexp.MustCompile(`<faultstring>([^<]+)</faultstring>`).FindStringSubmatch(row["outcome"])
			if row["success"] != "" || native == nil {
				t.Fatalf("unexpected native row %d: %v", line+2, row)
			}
			want := workCapacityAnonymousFault.FindStringSubmatch(native[1])
			if want == nil {
				t.Fatalf("unexpected native fault %q", native[1])
			}
			faults++
			if failure == nil || !failure.PlatformFault {
				t.Fatalf("Glade %q (%v); native %q", got, failure, native[1])
			}
			if code := workCapacityAnonymousFault.FindStringSubmatch(failure.Message); code == nil || code[1] != want[1] {
				t.Errorf("Glade %q; native %q", failure.Message, native[1])
			}
		})
	}
	// Faults: user mode 11, runAs 14, anonymous Limit 14 + 14,
	// Availability 11. Divergent: user mode 55-57, runAs 50-54, anonymous
	// Limit 50-54 twice, Availability 50-57.
	if faults != 64 || divergent != 26 {
		t.Fatalf("checked %d faults and %d divergent cells, want 64 and 26", faults, divergent)
	}
}

// TestWorkCapacityCalledClassFieldsNative replays a saved class that anonymous
// Apex calls at the same API: it puts, gets and sorts by
// WorkCapacityLimit.ServiceTerritoryId from 55 on. Below 55 the object is
// absent; Glade still lists it there (merge-base object visibility, not
// modeled here), so those rows check only that the field band does not reach
// below 55.
//
// NATIVE work-capacity-called-class-absent work_capacity_called_class_fields/org.tsv:2-6 anonymous 50.0-54.0
// NATIVE work-capacity-called-class-field work_capacity_called_class_fields/org.tsv:7-20 anonymous 55.0-68.0
func TestWorkCapacityCalledClassFieldsNative(t *testing.T) {
	const fixture = "testdata/conformance/work_capacity_called_class_fields"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 19 {
		t.Fatalf("found %d native rows, want 19", len(rows))
	}
	classes := tier2ProbeClasses(t, filepath.Join(fixture, "classes"))
	apex := readFixtureFile(t, filepath.Join(fixture, "wc4_anon_called_fields.apex"))
	equal, absent := 0, 0
	for line, row := range rows {
		if row["route"] != "anonymous" || row["success"] != "True" || row["class_api"] != row["api"] {
			t.Fatalf("unexpected native row %d: %v", line+2, row)
		}
		t.Run(row["api"], func(t *testing.T) {
			got, failure := runWorkCapacityAnonymous(t, row["api"], classes, apex)
			if failure != nil {
				t.Fatalf("Glade failed %v; native %q", failure, row["outcome"])
			}
			if row["outcome"] == "OBS called=object=absent" {
				absent++
				if strings.Contains(got, "put=ok") {
					t.Errorf("Glade %q; native %q", got, row["outcome"])
				}
				return
			}
			equal++
			if got != row["outcome"] {
				t.Errorf("Glade %q; native %q", got, row["outcome"])
			}
		})
	}
	if equal != 14 || absent != 5 {
		t.Fatalf("checked %d equal and %d absent rows, want 14 and 5", equal, absent)
	}
}

// TestWorkCapacityCalledClassPairNative replays two saved classes that
// anonymous Apex calls in one request. The capture saved both classes at the
// case API (class_api == api), so every row is a same-API chain. Both put,
// get and sort by WorkCapacityLimit.ServiceTerritoryId from 55 on. Below 55
// the object is absent; Glade still lists it there (merge-base object
// visibility, not modeled here), so those rows check only that the field
// band does not reach below 55.
//
// NATIVE work-capacity-called-pair-absent work_capacity_called_class_pair/org.tsv:2-6 anonymous 50.0-54.0
// NATIVE work-capacity-called-pair-field work_capacity_called_class_pair/org.tsv:7-20 anonymous 55.0-68.0
func TestWorkCapacityCalledClassPairNative(t *testing.T) {
	const fixture = "testdata/conformance/work_capacity_called_class_pair"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 19 {
		t.Fatalf("found %d native rows, want 19", len(rows))
	}
	classes := tier2ProbeClasses(t, filepath.Join(fixture, "classes"))
	apex := readFixtureFile(t, filepath.Join(fixture, "wc5_relay_called_band.apex"))
	equal, absent := 0, 0
	for line, row := range rows {
		if row["route"] != "anonymous" || row["success"] != "True" || row["class_api"] != row["api"] {
			t.Fatalf("unexpected native row %d: %v", line+2, row)
		}
		t.Run(row["api"], func(t *testing.T) {
			got, failure := runWorkCapacityAnonymous(t, row["api"], classes, apex)
			if failure != nil {
				t.Fatalf("Glade failed %v; native %q", failure, row["outcome"])
			}
			if row["outcome"] == "OBS at55=object=absent at57=object=absent" {
				absent++
				if strings.Contains(got, "put=ok") {
					t.Errorf("Glade %q; native %q", got, row["outcome"])
				}
				return
			}
			equal++
			if got != row["outcome"] {
				t.Errorf("Glade %q; native %q", got, row["outcome"])
			}
		})
	}
	if equal != 14 || absent != 5 {
		t.Fatalf("checked %d equal and %d absent rows, want 14 and 5", equal, absent)
	}
}

// TestWorkCapacityCalledClassMixedAPIMergeBase runs the same probe with the
// classes saved at 55.0 and 57.0 and the anonymous block at each API 50-68.
// A class whose API equals the block's API is a same-API chain
// (work_capacity_called_class_pair/org.tsv:7-9, 55.0 and 57.0). Every other
// cell is a mixed-API chain.
//
// MERGE-BASE PIN: no native row shows anonymous Apex calling a class saved
// at another API. The capture tooling rewrites each class's meta apiVersion
// to the case API (work_capacity_called_class_pair/RUN-FACTS.txt), so the
// review's mixed-API case ran as same-API chains. Mixed-API cells keep the
// merge-base result: the saved-band field is not visible to the class.
//
// NATIVE work-capacity-called-pair-field work_capacity_called_class_pair/org.tsv:7 anonymous 55.0
// NATIVE work-capacity-called-pair-field work_capacity_called_class_pair/org.tsv:9 anonymous 57.0
func TestWorkCapacityCalledClassMixedAPIMergeBase(t *testing.T) {
	const fixture = "testdata/conformance/work_capacity_called_class_pair"
	classes := tier2ProbeClasses(t, filepath.Join(fixture, "classes"))
	apex := readFixtureFile(t, filepath.Join(fixture, "wc5_relay_called_band.apex"))
	fixed := map[string]string{"Wc5RelayAt55": "55.0", "Wc5RelayAt57": "57.0"}
	const native, mergeBase = "put=ok null;query=0", "put=EXC System.SObjectException;query=EXC System.QueryException"
	cell := func(api, classAPI string) string {
		if api == classAPI {
			return native
		}
		return mergeBase
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			got, failure := runWorkCapacityAnonymousAt(t, api, classes, fixed, apex)
			if failure != nil {
				t.Fatalf("Glade failed %v", failure)
			}
			if want := "OBS at55=" + cell(api, "55.0") + " at57=" + cell(api, "57.0"); got != want {
				t.Errorf("Glade %q; want %q", got, want)
			}
		})
	}
}

// workCapacityFloorDivergence reports a captured outcome this change does not
// model: the user-mode SecurityException, or the absent object's
// NullPointerException.
func workCapacityFloorDivergence(native string) bool {
	return strings.HasSuffix(native, "Actual: EXC System.SecurityException") ||
		strings.Contains(native, "EXC System.NullPointerException: Attempt to de-reference a null object")
}

// TestWorkCapacityAnonymousMergeBase holds the anonymous cells without a
// native row at their merge-base result.
//
// MERGE-BASE PIN: the anonymous captures cover rows N, L and N, L, H of
// WorkCapacityLimit and rows N, L, H of WorkCapacityAvailability, through a
// without sharing class (TestWorkCapacityAnonymousFloorsNative). Nothing
// shows other rows, or an insert written in the anonymous body.
func TestWorkCapacityAnonymousMergeBase(t *testing.T) {
	helper := map[string]string{"WcapStep": tier2ProbeClasses(t, filepath.Join(workCapacityMultiRowFixture, "classes"))["WcapStep"]}
	body := `List<SObject> r = WcapStep.rows('WorkCapacityLimit', 'NLH', WcapStep.territories());
try { insert r; System.debug('OBS body=inserted=' + r.size()); } catch (Exception e) { System.debug('OBS caught=' + e.getTypeName()); }`
	cases := []struct{ name, api, apex string }{
		{"limit-LN-62", "62.0", workCapacityAnonymousInsert("WorkCapacityLimit", "LN")},
		{"availability-NL-62", "62.0", workCapacityAnonymousInsert("WorkCapacityAvailability", "NL")},
		{"limit-body-NLH-62", "62.0", body},
	}
	if len(cases) != len(workCapacityAnonymousMergeBase) {
		t.Fatalf("%d cells, %d merge-base results", len(cases), len(workCapacityAnonymousMergeBase))
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, failure := runWorkCapacityAnonymous(t, c.api, helper, c.apex)
			if failure != nil {
				got = failure.Type + ": " + failure.Message
			}
			if want := workCapacityAnonymousMergeBase[c.name]; got != want {
				t.Errorf("Glade %q; merge base %q", got, want)
			}
		})
	}
}

// MERGE-BASE PIN: see TestWorkCapacityAnonymousMergeBase.
var workCapacityAnonymousMergeBase = map[string]string{
	"limit-LN-62":        "OBS plain=inserted=2",
	"availability-NL-62": "OBS plain=inserted=2",
	"limit-body-NLH-62":  "OBS body=inserted=3",
}
