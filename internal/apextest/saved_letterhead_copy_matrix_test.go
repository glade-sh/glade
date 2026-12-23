package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestSavedLetterheadCopyMatrixNative replays cleared-letterhead copies over
// the axes of the list-statement and List.deepClone rules: APIs 50.0 to 66.0
// outside 62.0, list length and row order, explicit and restored null
// content, clone and insert forms, writer sharing, same-API relays and
// factories, records prepared inside runAs, an invocable action that
// Flow.Interview.start runs, and @TestSetup. The capture ran in phase mode,
// so every class, the relay and factory classes included, ran at the row
// API; the Flow stayed at 68.0.
//
// NATIVE letterhead-copy-apis internal/apextest/testdata/conformance/letterhead_copy_matrix/org.tsv:2-17 istest 50.0-61.0,63.0-66.0
// NATIVE letterhead-copy-order internal/apextest/testdata/conformance/letterhead_copy_matrix/org.tsv:18-20 istest 62.0,67.0,68.0
// NATIVE letterhead-copy-content internal/apextest/testdata/conformance/letterhead_copy_matrix/org.tsv:21-23 istest 62.0,67.0,68.0
// NATIVE letterhead-copy-forms internal/apextest/testdata/conformance/letterhead_copy_matrix/org.tsv:24-26 istest 62.0,67.0,68.0
// NATIVE letterhead-copy-writer-sharing internal/apextest/testdata/conformance/letterhead_copy_matrix/org.tsv:27-29 istest 62.0,67.0,68.0
// NATIVE letterhead-copy-same-api-calls internal/apextest/testdata/conformance/letterhead_copy_matrix/org.tsv:30-32 istest 62.0,67.0,68.0
// NATIVE letterhead-copy-runas-origin internal/apextest/testdata/conformance/letterhead_copy_matrix/org.tsv:33-35 istest 62.0,67.0,68.0
// NATIVE letterhead-copy-flow-interview internal/apextest/testdata/conformance/letterhead_copy_matrix/org.tsv:36 istest 68.0
// NATIVE letterhead-copy-test-setup internal/apextest/testdata/conformance/letterhead_copy_matrix/org.tsv:37-39 istest 62.0,67.0,68.0
func TestSavedLetterheadCopyMatrixNative(t *testing.T) {
	replayLetterheadMethodRows(t, "testdata/conformance/letterhead_copy_matrix", 9, 38, 149)
}

// letterheadCopyClass is one class of a boundary project: its API and source.
type letterheadCopyClass struct{ api, source string }

// runLetterheadCopyProbe runs probe in a project of the given classes and
// flows and checks each method: an empty want passes, any other want is
// text the failure must contain.
func runLetterheadCopyProbe(t *testing.T, classes map[string]letterheadCopyClass, flows map[string]string, probe string, want map[string]string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
	for name, class := range classes {
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls"), class.source)
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls-meta.xml"),
			"<ApexClass><apiVersion>"+class.api+"</apiVersion><status>Active</status></ApexClass>")
	}
	for name, flow := range flows {
		writeFile(t, filepath.Join(root, "force-app/main/default/flows", name+".flow-meta.xml"), flow)
	}
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{probe}, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != len(want) {
		t.Fatalf("expected %d results: %+v", len(want), run.Summary())
	}
	for _, result := range run.Suites[0].Cases {
		expected, ok := want[result.MethodName]
		if !ok {
			t.Fatalf("unexpected method %s", result.MethodName)
		}
		switch {
		case expected == "" && result.Problem != nil:
			t.Errorf("%s: merge base passes; Glade = %+v", result.MethodName, result.Problem)
		case expected != "" && result.Problem == nil:
			t.Errorf("%s: want failure containing %q; Glade passed", result.MethodName, expected)
		case expected != "" && !strings.Contains(result.Problem.Type+": "+result.Problem.Message, expected):
			t.Errorf("%s: want failure containing %q; Glade = %+v", result.MethodName, expected, result.Problem)
		}
	}
}

const letterheadCopyProbeHelpers = `
	static SObject cleared() {
		SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
		item.put('Name', 'Initial sheet');
		item.put('LetterheadHeader', 'Banner');
		item.clear();
		item.put('Name', 'Revised sheet');
		return item;
	}
	static String saveRows(List<SObject> items) {
		insert items;
		return 'SUCCESS';
	}`

// MERGE-BASE PIN: every cell runs a 68.0 test through a 60.0 bridge. The
// capture tool deploys every class of a case at the row API, so no native
// row has a frame at another API: letterhead_copy_interviews/org.tsv:10
// reports class_api 68.0 for its bridge, and letterhead_copy_matrix ran its
// relay and factory at the row API. Rows cleared, shallow- or deep-copied
// through the 60.0 frame, and lists inserted through it, keep the ordinary
// insert and List.deepClone, as on merge base, where every cell passes.
func TestSavedLetterheadCopyAcrossAPIsBoundary(t *testing.T) {
	classes := map[string]letterheadCopyClass{
		"LhAcrossWriter": {"68.0", `@IsTest
		public class LhAcrossWriter {
			public static String saveRows(List<SObject> items) {
				insert items;
				return 'SUCCESS';
			}
		}`},
		"LhAcrossBridge": {"60.0", `@IsTest
		public class LhAcrossBridge {
			public static String forward(List<SObject> items) {
				return LhAcrossWriter.saveRows(items);
			}
			public static SObject clearedRow() {
				SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
				item.put('Name', 'Bridge');
				item.put('LetterheadHeader', 'Headline');
				item.clear();
				item.put('Name', 'New bridge');
				return item;
			}
			public static SObject deepRow() {
				return clearedRow().clone(false, true, false, false);
			}
			public static SObject clearedCopyRow() {
				SObject original = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
				original.put('Name', 'Bridge');
				original.put('LetterheadHeader', 'Headline');
				SObject copy = original.clone(false, false, false, false);
				copy.clear();
				copy.put('Name', 'Bridge copy');
				return copy;
			}
		}`},
		"LhAcrossProbe": {"68.0", `@IsTest
		private class LhAcrossProbe {` + letterheadCopyProbeHelpers + `
			@IsTest
			static void relayedDeep() {
				System.assertEquals('SUCCESS', LhAcrossBridge.forward(new List<SObject>{ cleared().clone(false, true, false, false) }));
			}
			@IsTest
			static void olderFactoryDeep() {
				System.assertEquals('SUCCESS', saveRows(new List<SObject>{ LhAcrossBridge.deepRow() }));
			}
			@IsTest
			static void olderClearDeep() {
				System.assertEquals('SUCCESS', saveRows(new List<SObject>{ LhAcrossBridge.clearedRow().clone(false, true, false, false) }));
			}
			@IsTest
			static void relayedClearedThenCopy() {
				System.assertEquals('SUCCESS', LhAcrossBridge.forward(new List<SObject>{ cleared(), cleared().clone(false, false, false, false) }));
			}
			@IsTest
			static void relayedClearedThenDeep() {
				System.assertEquals('SUCCESS', LhAcrossBridge.forward(new List<SObject>{ cleared(), cleared().clone(false, true, false, false) }));
			}
			@IsTest
			static void clearedThenOlderFactoryDeep() {
				System.assertEquals('SUCCESS', saveRows(new List<SObject>{ cleared(), LhAcrossBridge.deepRow() }));
			}
			@IsTest
			static void olderClearRaw() {
				System.assertEquals('SUCCESS', saveRows(new List<SObject>{ LhAcrossBridge.clearedRow() }));
			}
			@IsTest
			static void olderClearRawScalar() {
				System.assert(Database.insert(LhAcrossBridge.clearedRow(), false).isSuccess());
			}
			@IsTest
			static void olderClearShallow() {
				System.assertEquals('SUCCESS', saveRows(new List<SObject>{ LhAcrossBridge.clearedRow().clone(false, false, false, false) }));
			}
			@IsTest
			static void olderClearListDeepClone() {
				List<SObject> copies = new List<SObject>{ LhAcrossBridge.clearedRow() }.deepClone(false, false, false);
				System.assertEquals(1, copies.size());
			}
			@IsTest
			static void olderClearedCopyScalar() {
				System.assert(Database.insert(LhAcrossBridge.clearedCopyRow(), false).isSuccess());
			}
			@IsTest
			static void olderFactoryScalar() {
				System.assert(Database.insert(LhAcrossBridge.deepRow(), false).isSuccess());
			}
			@IsTest
			static void relayedSingleShallow() {
				System.assertEquals('SUCCESS', LhAcrossBridge.forward(new List<SObject>{ cleared().clone(false, false, false, false) }));
			}
			@IsTest
			static void relayedReverse() {
				System.assertEquals('SUCCESS', LhAcrossBridge.forward(new List<SObject>{ cleared().clone(false, false, false, false), cleared() }));
			}
			@IsTest
			static void relayedShortClone() {
				System.assertEquals('SUCCESS', LhAcrossBridge.forward(new List<SObject>{ cleared(), cleared().clone(false, true) }));
			}
			@IsTest
			static void relayedThree() {
				System.assertEquals('SUCCESS', LhAcrossBridge.forward(new List<SObject>{ cleared(), cleared().clone(false, true, false, false), cleared() }));
			}
		}`},
	}
	runLetterheadCopyProbe(t, classes, nil, "LhAcrossProbe", map[string]string{
		"relayedDeep":                 "",
		"olderFactoryDeep":            "",
		"olderClearDeep":              "",
		"relayedClearedThenCopy":      "",
		"relayedClearedThenDeep":      "",
		"clearedThenOlderFactoryDeep": "",
		"olderClearRaw":               "",
		"olderClearRawScalar":         "",
		"olderClearShallow":           "",
		"olderClearListDeepClone":     "",
		"olderClearedCopyScalar":      "",
		"olderFactoryScalar":          "",
		"relayedSingleShallow":        "",
		"relayedReverse":              "",
		"relayedShortClone":           "",
		"relayedThree":                "",
	})
}

const letterheadFlowCopyAction = `public class LhFlowCopyAction {
	@InvocableMethod(label='Copy a sheet')
	public static void copySheet() {
		SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
		item.put('Name', 'Start');
		item.put('LetterheadHeader', 'Banner');
		item.clear();
		item.put('Name', 'After clear');
		List<SObject> copies = new List<SObject>{ item }.deepClone(false, false, false);
	}
}`

func letterheadFlowCopyFlow(api, start string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
    <apiVersion>` + api + `</apiVersion>
    <actionCalls>
        <name>CopySheet</name>
        <label>Copy sheet</label>
        <locationX>0</locationX>
        <locationY>0</locationY>
        <actionName>LhFlowCopyAction</actionName>
        <actionType>apex</actionType>
        <flowTransactionModel>CurrentTransaction</flowTransactionModel>
        <nameSegment>LhFlowCopyAction</nameSegment>
    </actionCalls>
    <interviewLabel>Copy automation</interviewLabel>
    <label>Copy automation</label>
    <processType>AutoLaunchedFlow</processType>
    <start>
        <locationX>0</locationX>
        <locationY>0</locationY>
        <connector><targetReference>CopySheet</targetReference></connector>` + start + `
    </start>
    <status>Active</status>
</Flow>`
}

// TestSavedLetterheadFlowActionBoundary pins the List.deepClone fault inside
// invocable Apex actions where no native row covers the route. The captured
// action (letterhead_copy_matrix/org.tsv:36) ran at API 68.0 from
// Flow.Interview.start of an API 68.0 Flow. An action at 62.0 or 67.0, an
// API 67.0 Flow, and an action that a record-triggered Flow runs keep the
// merge-base copy and complete.
func TestSavedLetterheadFlowActionBoundary(t *testing.T) {
	interviewProbe := `@IsTest
	private class LhFlowCopyProbe {
		@IsTest
		static void flowCopy() {
			Flow.Interview.createInterview('LhFlowCopyAutomation', new Map<String, Object>()).start();
		}
	}`
	for _, tc := range []struct{ name, classAPI, flowAPI string }{
		{"action62", "62.0", "68.0"},
		{"action67", "67.0", "68.0"},
		{"flow67", "68.0", "67.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runLetterheadCopyProbe(t, map[string]letterheadCopyClass{
				"LhFlowCopyAction": {tc.classAPI, letterheadFlowCopyAction},
				"LhFlowCopyProbe":  {tc.classAPI, interviewProbe},
			}, map[string]string{"LhFlowCopyAutomation": letterheadFlowCopyFlow(tc.flowAPI, "")}, "LhFlowCopyProbe", map[string]string{"flowCopy": ""})
		})
	}
	t.Run("recordTriggered", func(t *testing.T) {
		runLetterheadCopyProbe(t, map[string]letterheadCopyClass{
			"LhFlowCopyAction": {"68.0", letterheadFlowCopyAction},
			"LhFlowCopyRecordProbe": {"68.0", `@IsTest
			private class LhFlowCopyRecordProbe {
				@IsTest
				static void recordCopy() {
					insert new Account(Name = 'Paper');
				}
			}`},
		}, map[string]string{"LhFlowCopyAutomation": letterheadFlowCopyFlow("68.0",
			"\n        <object>Account</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordAfterSave</triggerType>")},
			"LhFlowCopyRecordProbe", map[string]string{"recordCopy": ""})
	})
}

// The saved tests compare the complete exception from a top-level 68.0
// autolaunched Flow against the visible diagnostic. Every equality fails.
// The last probe inserts lists that start with a cleared original through
// a relay, or with a copy from a factory. The capture ran every class at
// 68.0 (class_api), so the bridge is replayed at 68.0.
//
// NATIVE letterhead-action-sharing internal/apextest/testdata/conformance/letterhead_copy_interviews/org.tsv:2 istest 68.0
// NATIVE letterhead-action-rows internal/apextest/testdata/conformance/letterhead_copy_interviews/org.tsv:3 istest 68.0
// NATIVE letterhead-action-clone-forms internal/apextest/testdata/conformance/letterhead_copy_interviews/org.tsv:4 istest 68.0
// NATIVE letterhead-action-content internal/apextest/testdata/conformance/letterhead_copy_interviews/org.tsv:5 istest 68.0
// NATIVE letterhead-action-relay internal/apextest/testdata/conformance/letterhead_copy_interviews/org.tsv:6 istest 68.0
// NATIVE letterhead-action-setup internal/apextest/testdata/conformance/letterhead_copy_interviews/org.tsv:7 istest 68.0
// NATIVE letterhead-action-mode internal/apextest/testdata/conformance/letterhead_copy_interviews/org.tsv:8 istest 68.0
// NATIVE letterhead-action-runas-origin internal/apextest/testdata/conformance/letterhead_copy_interviews/org.tsv:9 istest 68.0
// NATIVE letterhead-mixed-list internal/apextest/testdata/conformance/letterhead_copy_interviews/org.tsv:10 istest 68.0
func TestSavedLetterheadInterviewAndMixedListsNative(t *testing.T) {
	replayLetterheadMethodRows(t, "testdata/conformance/letterhead_copy_interviews", 9, 9, 24)
}

// MERGE-BASE PIN: letterhead_copy_matrix/org.tsv:30-32 ran the bridge at
// the probe API. A single deep copy through a 60.0 relay or factory has
// no native row; the capture tool cannot deploy a class at another API.
func TestSavedLetterheadMixedRelayBoundary(t *testing.T) {
	const dir = "testdata/conformance/letterhead_copy_matrix/classes/"
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			classes := map[string]letterheadCopyClass{
				"SheetOldBridge":  {"60.0", readFixtureFile(t, dir+"SheetOldBridge.cls")},
				"SheetOpenWriter": {api, readFixtureFile(t, dir+"SheetOpenWriter.cls")},
				"RelayProbe": {api, `@IsTest private class RelayProbe {` + letterheadCopyProbeHelpers + `
					@IsTest static void crossApiRelay() {
						System.assertEquals('SUCCESS', SheetOldBridge.forward(new List<SObject>{ cleared().clone(false, true, false, false) }));
					}
					@IsTest static void olderFactory() {
						System.assertEquals('SUCCESS', saveRows(new List<SObject>{ SheetOldBridge.build() }));
					}
				}`},
			}
			runLetterheadCopyProbe(t, classes, nil, "RelayProbe", map[string]string{"crossApiRelay": "", "olderFactory": ""})
		})
	}
}

// MERGE-BASE PIN: no interview row shows three entries, a trailing
// Account, a one-argument overload, mixed flags or two distinct sheets.
func TestSavedLetterheadInterviewCopyBoundary(t *testing.T) {
	const probe = `@IsTest private class FlowControl {
		@IsTest static void startFlow() {
			Flow.Interview.createInterview('ControlFlow', new Map<String, Object>()).start();
		}
	}`
	for _, tc := range []struct{ name, items, flags string }{
		{"three", "item, item, item", "false, false, false"},
		{"accountLast", "item, new Account(Name='Card')", "false, false, false"},
		{"preserveId", "item", "true"},
		{"mixedFlags", "item", "true, false, true"},
		{"distinct", "item, other", "false, false, false"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			action := strings.Replace(letterheadFlowCopyAction, "List<SObject> copies", `
				SObject other = EnhancedLetterhead.SObjectType.newSObject(null, true);
				other.clear();
				other.put('Name', 'Second');
				List<SObject> copies`, 1)
			action = strings.Replace(action, "{ item }.deepClone(false, false, false)", "{ "+tc.items+" }.deepClone("+tc.flags+")", 1)
			runLetterheadCopyProbe(t, map[string]letterheadCopyClass{
				"LhFlowCopyAction": {"68.0", action},
				"FlowControl":      {"68.0", probe},
			}, map[string]string{"ControlFlow": letterheadFlowCopyFlow("68.0", "")}, "FlowControl", map[string]string{"startFlow": ""})
		})
	}
}
