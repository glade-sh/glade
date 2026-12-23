package apextest

import (
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// NATIVE lookup sweep WorkOrder parent
// historical_lookup_debug/workorder-parent/org.tsv:2-11 saved @IsTest 50.0-68.0:
// the setup helper creates WorkOrder parents with newSObject(null, true) and a
// default-mode insert statement. At 50-66 the parents are created; at 67-68
// the insert reports CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY and setup stops.
func TestSavedWorkOrderParentLookupNative(t *testing.T) {
	testHistoricalLookupTraces(t, "workorder-parent/org.tsv", []string{
		"Expense_WorkOrderId",
		"ProductRequest_WorkOrderId",
		"ProductRequest_WorkOrderLineItemId",
		"ProductRequestLineItem_WorkOrderId",
		"ProductRequestLineItem_WorkOrderLineItemId",
	})
}

// NATIVE lookup sweep WorkOrder parent
// historical_lookup_debug/workorder-parent/secure-default.tsv:2-5 saved @IsTest
// 67.0-68.0. The 50-66 traces of these methods depend on other setup
// parents and stay outside this test.
func TestSavedWorkOrderParentSecureDefaultNative(t *testing.T) {
	testHistoricalLookupTraces(t, "workorder-parent/secure-default.tsv", []string{
		"TimeSheetEntry_WorkOrderId",
		"TimeSheetEntry_WorkOrderLineItemId",
		"WorkPlan_WorkOrderId",
		"WorkPlan_WorkOrderLineItemId",
	}, 67, 68)
}

const workOrderParentConstructorProbe = `@IsTest private class WorkOrderLoadedInputs {
    static String attempt(String mode) {
        Savepoint sp = Database.setSavepoint();
        try {
            List<SObject> rows = new List<SObject>{Schema.getGlobalDescribe().get('workorder').newSObject(null, true)};
            if (mode == 'statement') {
                insert rows;
                return '[]';
            }
            List<Database.SaveResult> results;
            if (mode == 'user') results = Database.insert(rows, false, AccessLevel.USER_MODE);
            else if (mode == 'system') results = Database.insert(rows, false, AccessLevel.SYSTEM_MODE);
            else results = Database.insert(rows, false);
            if (results[0].isSuccess()) return '[]';
            Database.Error error = results[0].getErrors()[0];
            if (!error.getMessage().contains('fields being inaccessible on Sobject')) return 'other';
            return JSON.serialize(error.getFields());
        } catch (DmlException e) {
            if (!e.getMessage().contains('fields being inaccessible on Sobject')) return 'other';
            return JSON.serialize(e.getDmlFieldNames(0));
        } finally {
            Database.rollback(sp);
        }
    }
    @IsTest static void probe() {
        for (String mode : new List<String>{'statement', 'default', 'user', 'system'}) {
            System.debug('OBS|' + mode + '|' + attempt(mode));
        }
    }
}`

// NATIVE loaded WorkOrder insert inputs
// historical_lookup_debug/workorder-parent/constructor-fields.tsv:2-70 saved
// @IsTest 50.0-68.0. A row names a loaded field that the insert rejected as
// inaccessible, with its position in the error. No row means no rejection.
func TestSavedWorkOrderLoadedInsertInputsNative(t *testing.T) {
	rows := tier2NativeRows(t, "testdata/conformance/historical_lookup_debug/workorder-parent/constructor-fields.tsv")
	type key struct {
		api  int
		mode string
	}
	rejected := map[key]map[int]string{}
	for i, row := range rows {
		if len(row) != 9 || row[0] != "WorkOrder" {
			t.Fatalf("invalid constructor row %d", i+2)
		}
		api, errAPI := strconv.Atoi(row[2])
		position, errPosition := strconv.Atoi(row[4])
		if errAPI != nil || errPosition != nil || row[7] != "0" || row[8] != "1" {
			t.Fatalf("invalid constructor row %d", i+2)
		}
		k := key{api, row[3]}
		if rejected[k] == nil {
			rejected[k] = map[int]string{}
		}
		rejected[k][position] = row[1]
	}
	classes := map[string]string{"WorkOrderLoadedInputs": workOrderParentConstructorProbe}
	for api := 50; api <= 68; api++ {
		t.Run(strconv.Itoa(api), func(t *testing.T) {
			var want []string
			for _, mode := range []string{"statement", "default", "user", "system"} {
				fields := rejected[key{api, mode}]
				positions := make([]int, 0, len(fields))
				for position := range fields {
					positions = append(positions, position)
				}
				sort.Ints(positions)
				names := make([]string, 0, len(positions))
				for _, position := range positions {
					names = append(names, strconv.Quote(fields[position]))
				}
				want = append(want, "OBS|"+mode+"|["+strings.Join(names, ",")+"]")
			}
			got, problem := runTier2SavedProbe(t, fmt.Sprintf("%d.0", api), classes, "WorkOrderLoadedInputs", "probe")
			if problem != nil || strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Fatalf("problem %v\n got %q\nwant %q", problem, got, want)
			}
		})
	}
}

const workOrderParentMatrixHelper = `public %s class WorkOrderParentHelper {
    public static String fromTrigger;
    public static List<SObject> loaded(Integer count) {
        Schema.SObjectType token = Schema.getGlobalDescribe().get('workorder');
        List<SObject> rows = new List<SObject>();
        for (Integer i = 0; i < count; i++) rows.add(token.newSObject(null, true));
        return rows;
    }
    public static String run(List<SObject> rows, String mode) {
        Savepoint sp = Database.setSavepoint();
        try {
            if (mode == 'statement') {
                insert rows;
                return 'ok';
            }
            List<Database.SaveResult> results;
            if (mode == 'user') results = Database.insert(rows, false, AccessLevel.USER_MODE);
            else results = Database.insert(rows, false);
            List<String> parts = new List<String>();
            for (Database.SaveResult result : results) {
                parts.add(result.isSuccess() ? 'ok' : String.valueOf(result.getErrors()[0].getStatusCode()) + JSON.serialize(result.getErrors()[0].getFields()));
            }
            return String.join(parts, ',');
        } catch (DmlException e) {
            return String.valueOf(e.getDmlType(0)) + '@' + e.getDmlIndex(0) + JSON.serialize(e.getDmlFieldNames(0));
        } finally {
            Database.rollback(sp);
        }
    }
}`

const workOrderParentMatrixTest = `@IsTest private class WorkOrderParentMatrix {
    @IsTest static void probe() {
        Schema.SObjectType token = Schema.getGlobalDescribe().get('workorder');
        System.debug('OBS|one|' + WorkOrderParentHelper.run(WorkOrderParentHelper.loaded(1), 'statement'));
        System.debug('OBS|three|' + WorkOrderParentHelper.run(WorkOrderParentHelper.loaded(3), 'statement'));
        System.debug('OBS|typedToken|' + WorkOrderParentHelper.run(new List<SObject>{WorkOrder.SObjectType.newSObject(null, true)}, 'statement'));
        System.debug('OBS|typedNew|' + WorkOrderParentHelper.run(new List<WorkOrder>{new WorkOrder()}, 'statement'));
        System.debug('OBS|omitted|' + WorkOrderParentHelper.run(new List<SObject>{token.newSObject(null, false)}, 'statement'));
        SObject nulled = token.newSObject(null, true);
        nulled.put('Subject', null);
        System.debug('OBS|explicitNull|' + WorkOrderParentHelper.run(new List<SObject>{nulled}, 'statement'));
        System.debug('OBS|partial|' + WorkOrderParentHelper.run(WorkOrderParentHelper.loaded(2), 'default'));
        System.debug('OBS|user|' + WorkOrderParentHelper.run(WorkOrderParentHelper.loaded(1), 'user'));
        System.runAs(new User(Id = UserInfo.getUserId())) {
            System.debug('OBS|runAs|' + WorkOrderParentHelper.run(WorkOrderParentHelper.loaded(1), 'statement'));
        }
        insert new Account(Name = 'Trigger origin');
        System.debug('OBS|trigger|' + WorkOrderParentHelper.fromTrigger);
    }
}`

const workOrderParentMatrixTrigger = `trigger WorkOrderParentOrigin on Account (after insert) {
    WorkOrderParentHelper.fromTrigger = WorkOrderParentHelper.run(WorkOrderParentHelper.loaded(1), 'statement');
}`

// runWorkOrderParentMatrix saves the test class and trigger at testAPI and the
// helper at helperAPI, then returns the OBS lines.
func runWorkOrderParentMatrix(t *testing.T, testAPI, helperAPI, sharing string) []string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	write := func(dir, name, ext, body, api, kind string) {
		path := filepath.Join(root, "force-app/main/default", dir, name+ext)
		writeFile(t, path, body)
		writeFile(t, path+"-meta.xml", fmt.Sprintf("<%s xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>%s</apiVersion><status>Active</status></%s>", kind, api, kind))
	}
	write("classes", "WorkOrderParentHelper", ".cls", fmt.Sprintf(workOrderParentMatrixHelper, sharing), helperAPI, "ApexClass")
	write("classes", "WorkOrderParentMatrix", ".cls", workOrderParentMatrixTest, testAPI, "ApexClass")
	write("triggers", "WorkOrderParentOrigin", ".trigger", workOrderParentMatrixTrigger, testAPI, "ApexTrigger")
	var debug []string
	run := Run(loadTestIndex(t, root), Options{
		SelectedClasses: []string{"WorkOrderParentMatrix"}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1,
		debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
	})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem != nil {
		t.Fatalf("matrix probe did not pass: %+v", run.Summary())
	}
	return debug
}

const (
	workOrderParentFields   = `["IsGeneratedFromMaintenancePlan","StatusCategory","IsClosed"]`
	workOrderParentRejected = "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY@0" + workOrderParentFields
	workOrderParentRowError = "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY" + workOrderParentFields
)

// workOrderParentMatrixWant lists the cells in probe order. Unless a case
// overrides a cell, a helper saved at 67 or 68 (secure) rejects every loaded
// default-mode insert and a helper saved earlier accepts it. The partial USER_MODE insert reports a row
// error at every API.
func workOrderParentMatrixWant(secure bool, override map[string]string) []string {
	cells := []string{"one", "three", "typedToken", "typedNew", "omitted", "explicitNull", "partial", "user", "runAs", "trigger"}
	want := make([]string, 0, len(cells))
	for _, cell := range cells {
		value := "ok"
		switch {
		case cell == "user":
			value = workOrderParentRowError
		case cell == "typedNew" || cell == "omitted":
		case cell == "partial" && secure:
			value = workOrderParentRowError + "," + workOrderParentRowError
		case cell == "partial":
			value = "ok,ok"
		case secure:
			value = workOrderParentRejected
		}
		if v, ok := override[cell]; ok {
			value = v
		}
		want = append(want, "OBS|"+cell+"|"+value)
	}
	return want
}

// NATIVE code saved at 67 or 68 rejects loaded WorkOrder default inserts
// historical_lookup_debug/workorder-parent/matrix/org.tsv:2 @IsTest 67.0
// historical_lookup_debug/workorder-parent/matrix/org.tsv:3 @IsTest 68.0
// NATIVE code saved at 60 or 66 accepts loaded WorkOrder default inserts
// historical_lookup_debug/workorder-parent/matrix/org.tsv:4 @IsTest 60.0
// historical_lookup_debug/workorder-parent/matrix/org.tsv:5 @IsTest 66.0
// NATIVE explicit user mode rejects the loaded fields
// historical_lookup_debug/workorder-parent/constructor-fields.tsv:2-70 @IsTest 50.0-68.0
// NATIVE without sharing helper rejects at 67-68
// historical_lookup_debug/workorder-parent/org.tsv:2-11 @IsTest 50.0-68.0
// NATIVE a helper saved before 67 accepts under a test saved at 67 or 68
// historical_lookup_debug/workorder-parent/relay/org.tsv:10 @IsTest 67.0 (relayTo60)
// historical_lookup_debug/workorder-parent/relay/org.tsv:11 @IsTest 68.0 (relayTo60)
// NATIVE a helper saved at 68 rejects under a test saved at 60 or 66
// historical_lookup_debug/workorder-parent/cross/org.tsv:12 @IsTest 60.0 (relayTo68, runAsTo68)
// historical_lookup_debug/workorder-parent/cross-low/org.tsv:11 @IsTest 66.0 (relayTo68, runAsTo68)
//
// The code that runs the insert decides, not the test entry: secure means the
// helper is saved at 67 or 68. The relay and cross captures saved their
// helpers through tooling and listed the APIs the org reports, so their rows
// decide the relay cells. The matrix capture ran in phase mode and did not
// confirm the saved API of WoCapRelay60 and WoCapRelay68; its relay entries
// (matrix/org.tsv:2-5) match a helper saved at the case API.
// The 1-row, 3-row and 2-row partial cells, null versus omitted, typed
// versus dynamic, with sharing, runAs of self and trigger origin come from
// matrix/org.tsv.
func TestSavedWorkOrderParentMatrix(t *testing.T) {
	for _, tc := range []struct {
		name, testAPI, helperAPI, sharing string
		secure                            bool
		override                          map[string]string
	}{
		{"68", "68.0", "68.0", "", true, nil},
		{"67", "67.0", "67.0", "", true, nil},
		{"66", "66.0", "66.0", "", false, nil},
		{"60", "60.0", "60.0", "", false, nil},
		{"68 with sharing", "68.0", "68.0", "with sharing", true, nil},
		{"68 without sharing", "68.0", "68.0", "without sharing", true, nil},
		{"66 with sharing", "66.0", "66.0", "with sharing", false, nil},
		// Relays: the helper keeps its own API. It runs every insert, also
		// the runAs and trigger cells, so its API decides each cell.
		{"60 to 68", "60.0", "68.0", "", true, nil},
		{"66 to 68", "66.0", "68.0", "", true, nil},
		{"68 to 60", "68.0", "60.0", "", false, nil},
		{"67 to 60", "67.0", "60.0", "", false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := runWorkOrderParentMatrix(t, tc.testAPI, tc.helperAPI, tc.sharing)
			want := workOrderParentMatrixWant(tc.secure, tc.override)
			if strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

// NATIVE anonymous Apex accepts the loaded WorkOrder insert
// historical_lookup_debug/workorder-parent/matrix/org.tsv:6 anonymous 66.0
// historical_lookup_debug/workorder-parent/matrix/org.tsv:7 anonymous 67.0
// historical_lookup_debug/workorder-parent/matrix/org.tsv:8 anonymous 68.0
func TestAnonymousWorkOrderParentNative(t *testing.T) {
	index := loadTestIndex(t, writeWorkOrderParentAnonymousProject(t))
	for _, api := range []string{"66.0", "67.0", "68.0"} {
		if got := runAnonymousRouteProbe(t, index, api, workOrderParentAnonymous); got != "Assertion Failed: ok" {
			t.Fatalf("API %s: got %q, want ok", api, got)
		}
	}
}

const workOrderParentAnonymous = `Schema.SObjectType token = Schema.getGlobalDescribe().get('workorder');
List<SObject> rows = new List<SObject>{token.newSObject(null, true)};
Savepoint sp = Database.setSavepoint();
try {
    insert rows;
    System.debug('ok');
} catch (DmlException e) {
    System.debug(String.valueOf(e.getDmlType(0)) + JSON.serialize(e.getDmlFieldNames(0)));
}
Database.rollback(sp);`

func writeWorkOrderParentAnonymousProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/.keep"), "")
	return root
}

// workOrderOriginWork and workOrderOriginTest are the classes of
// historical_lookup_debug/workorder-parent/origin/cases.tsv. Each check
// asserts the value Glade returned before the capture, so a native Fail
// entry carries the native value.
const workOrderOriginWork = `public class WoAxisWork {
    public static String attempt(String shape) {
        Savepoint sp = Database.setSavepoint();
        try {
            SObject row = Schema.getGlobalDescribe().get('workorder').newSObject(null, true);
            if (shape == 'single') insert row;
            else if (shape == 'singleDb') Database.insert(row);
            else if (shape == 'allOrNone') Database.insert(new List<SObject>{row});
            else if (shape == 'asUser') insert as user row;
            else if (shape == 'asSystem') insert as system row;
            return 'ok';
        } catch (DmlException e) {
            return String.valueOf(e.getDmlType(0)) + JSON.serialize(e.getDmlFieldNames(0));
        } finally {
            Database.rollback(sp);
        }
    }
    public static void record(String label, String value) {
        insert new Account(Name = label + '=' + value);
    }
    public static String recorded(String label) {
        String prefix = label + '=%';
        for (Account a : [SELECT Name FROM Account WHERE Name LIKE :prefix]) return a.Name.substringAfter('=');
        return 'missing';
    }
    @future public static void fromFuture() { record('future', attempt('single')); }
    public class FromQueue implements Queueable {
        public void execute(QueueableContext ctx) { record('queue', attempt('single')); }
    }
}`

const workOrderOriginTest = `@IsTest private class WoAxisTest {
    static final String R = 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY["IsGeneratedFromMaintenancePlan","StatusCategory","IsClosed"]';
    @TestSetup static void setup() { WoAxisWork.record('setup', WoAxisWork.attempt('single')); }
    static void check(String name, String expected, String actual) {
        System.debug('OBS|' + name + '|' + actual);
        System.assertEquals(expected, actual, name);
    }
    @IsTest static void testSetupOrigin() { check('testSetupOrigin', R, WoAxisWork.recorded('setup')); }
    @IsTest static void futureOrigin() {
        Test.startTest(); WoAxisWork.fromFuture(); Test.stopTest();
        check('futureOrigin', 'ok', WoAxisWork.recorded('future'));
    }
    @IsTest static void queueableOrigin() {
        Test.startTest(); System.enqueueJob(new WoAxisWork.FromQueue()); Test.stopTest();
        check('queueableOrigin', 'ok', WoAxisWork.recorded('queue'));
    }
    @IsTest static void singleRow() { check('singleRow', R, WoAxisWork.attempt('single')); }
    @IsTest static void singleDatabase() { check('singleDatabase', R, WoAxisWork.attempt('singleDb')); }
    @IsTest static void allOrNoneList() { check('allOrNoneList', R, WoAxisWork.attempt('allOrNone')); }
    @IsTest static void insertAsUser() { check('insertAsUser', R, WoAxisWork.attempt('asUser')); }
    @IsTest static void insertAsSystem() { check('insertAsSystem', 'ok', WoAxisWork.attempt('asSystem')); }
}`

// workOrderSource is one saved source of a generated project.
type workOrderSource struct{ dir, name, ext, body, api, kind string }

// runWorkOrderProject saves sources in a plain Developer project, runs every
// method of testClass, and returns each method's problem message ("" when it
// passed) and the OBS values by name.
func runWorkOrderProject(t *testing.T, testClass string, sources ...workOrderSource) (map[string]string, map[string]string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	for _, s := range sources {
		path := filepath.Join(root, "force-app/main/default", s.dir, s.name+s.ext)
		writeFile(t, path, s.body)
		writeFile(t, path+"-meta.xml", fmt.Sprintf("<%s xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>%s</apiVersion><status>Active</status></%s>", s.kind, s.api, s.kind))
	}
	observed := map[string]string{}
	run := Run(loadTestIndex(t, root), Options{
		SelectedClasses: []string{testClass}, NoDiskCache: true, Parallelism: 1,
		debugSink: func(_, _ string, lines []string) {
			for _, line := range lines {
				if parts := strings.SplitN(line, "|", 3); len(parts) == 3 && parts[0] == "OBS" {
					observed[parts[1]] = parts[2]
				}
			}
		},
	})
	if len(run.Suites) != 1 {
		t.Fatalf("probe did not run: %+v", run.Summary())
	}
	problems := map[string]string{}
	for _, c := range run.Suites[0].Cases {
		problems[c.MethodName] = ""
		if c.Problem != nil {
			problems[c.MethodName] = c.Problem.Message
		}
	}
	return problems, observed
}

// NATIVE origins and insert shapes under a secure entry
// historical_lookup_debug/workorder-parent/origin/org.tsv:2 @IsTest 67.0
// historical_lookup_debug/workorder-parent/origin/org.tsv:3 @IsTest 68.0
//
// @TestSetup, @future and Queueable origins, the insert statement,
// Database.insert(row), Database.insert(rows) and `insert as user` reject the
// loaded fields; `insert as system` accepts. Each method's Glade outcome must
// equal the native Pass or Fail entry, and a Fail carries the same message.
func TestSavedWorkOrderParentOriginNative(t *testing.T) {
	rows := tier2NativeRows(t, "testdata/conformance/historical_lookup_debug/workorder-parent/origin/org.tsv")
	if len(rows) != 2 {
		t.Fatalf("want 2 origin rows, got %d", len(rows))
	}
	for i, row := range rows {
		if len(row) != 9 || row[0] != "WoAxisOrigin" || row[2] != "istest" || row[3] != "true" || row[6] != row[1] {
			t.Fatalf("invalid origin row %d", i+2)
		}
		api := row[1]
		native := map[string]string{}
		for _, entry := range strings.Split(row[5], "; ") {
			name, outcome, ok := strings.Cut(entry, "=")
			if !ok {
				t.Fatalf("row %d: invalid outcome %q", i+2, entry)
			}
			if outcome == "Pass" {
				native[name] = ""
				continue
			}
			message, ok := strings.CutPrefix(outcome, "Fail System.AssertException: ")
			if !ok {
				t.Fatalf("row %d: invalid outcome %q", i+2, entry)
			}
			native[name] = message
		}
		t.Run(api, func(t *testing.T) {
			problems, observed := runWorkOrderProject(t, "WoAxisTest",
				workOrderSource{"classes", "WoAxisWork", ".cls", workOrderOriginWork, api, "ApexClass"},
				workOrderSource{"classes", "WoAxisTest", ".cls", workOrderOriginTest, api, "ApexClass"})
			if len(problems) != len(native) {
				t.Fatalf("got methods %v, want %v (OBS %v)", problems, native, observed)
			}
			for method, want := range native {
				got, ran := problems[method]
				if !ran || (want == "") != (got == "") || !strings.Contains(got, want) {
					t.Errorf("%s: got problem %q, want %q (OBS %q)", method, got, want, observed[method])
				}
			}
		})
	}
}

// workOrderBoundaryTest runs the origin work class under a test whose cells
// no native row covers, plus the captured relay cell for comparison.
const workOrderBoundaryTest = `@IsTest private class WoBoundaryTest {
    @IsTest static void probe() {
        System.debug('OBS|relay|' + WoAxisWork.attempt('single'));
        Savepoint sp = Database.setSavepoint();
        List<SObject> mixed = new List<SObject>{Schema.getGlobalDescribe().get('workorder').newSObject(null, true), new Account(Name = 'Mixed')};
        List<String> parts = new List<String>();
        for (Database.SaveResult r : Database.insert(mixed, false)) {
            parts.add(r.isSuccess() ? 'ok' : String.valueOf(r.getErrors()[0].getStatusCode()) + JSON.serialize(r.getErrors()[0].getFields()));
        }
        Database.rollback(sp);
        System.debug('OBS|mixedPartial|' + String.join(parts, ','));
        Test.startTest();
        WoAxisWork.fromFuture();
        System.enqueueJob(new WoAxisWork.FromQueue());
        Test.stopTest();
        System.debug('OBS|future|' + WoAxisWork.recorded('future'));
        System.debug('OBS|queue|' + WoAxisWork.recorded('queue'));
        System.runAs(new User(Id = UserInfo.getUserId())) {
            insert new Contact(LastName = 'BdTrigger');
        }
        System.debug('OBS|triggerRunAs|' + WoAxisWork.recorded('trig68'));
        User other = new User(Alias = 'woother', Email = 'woother@example.com', EmailEncodingKey = 'UTF-8',
            LastName = 'Other', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = UserInfo.getProfileId(),
            TimeZoneSidKey = 'America/Los_Angeles', UserName = 'woother' + DateTime.now().getTime() + '@example.com');
        System.runAs(other) {
            System.debug('OBS|runAsOther|' + WoAxisWork.attempt('single'));
        }
    }
}`

// NATIVE a helper saved before 67 accepts under a test saved at 68
// historical_lookup_debug/workorder-parent/relay/org.tsv:11 @IsTest 68.0 (relayTo60)
// NATIVE a helper saved at 68 rejects under a test saved at 60
// historical_lookup_debug/workorder-parent/cross/org.tsv:12 @IsTest 60.0 (relayTo68)
// NATIVE an @future method or Queueable saved at 60 accepts under a test saved at 68
// historical_lookup_debug/workorder-parent/cross/org.tsv:14 @IsTest 68.0 (future60, queue60)
//
// relay runs the insert in WoAxisWork, so WoAxisWork's API decides it.
//
// mixedPartial inserts a loaded WorkOrder and an Account with
// Database.insert(rows, false) from the test class. Saved at 68, it keeps the
// user-mode route: the WorkOrder row fails, as each loaded row of the native
// partial cell does (matrix/org.tsv:3 partialTwo), and the Account saves.
// Saved at 60, both rows save (relay/org.tsv:11 mixedPartial60).
//
// These cells have no native row and stay at merge-base results: an @future
// or Queueable job class saved at 68 under a test saved at 60 (the async rows
// at 67 and 68 ran under a test saved at the same API), System.runAs of
// another user (the runAs rows ran as the running user), and a trigger saved
// at 68 fired inside System.runAs (the trigger rows fired outside runAs,
// cross/org.tsv:12-14 trigger68).
func TestSavedWorkOrderParentUncapturedBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, workAPI, testAPI string
		want                   map[string]string
	}{
		{"work 60 under test 68", "60.0", "68.0", map[string]string{
			"relay":        "ok",
			"mixedPartial": workOrderParentRowError + ",ok",
			"future":       "ok",
			"queue":        "ok",
			"runAsOther":   "ok",
			"triggerRunAs": "ok",
		}},
		{"work 68 under test 60", "68.0", "60.0", map[string]string{
			"relay":        workOrderParentRowError,
			"mixedPartial": "ok,ok",
			"future":       "ok",
			"queue":        "ok",
			"runAsOther":   "ok",
			"triggerRunAs": "ok",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, observed := runWorkOrderProject(t, "WoBoundaryTest",
				workOrderSource{"classes", "WoAxisWork", ".cls", workOrderOriginWork, tc.workAPI, "ApexClass"},
				workOrderSource{"classes", "WoBoundaryTest", ".cls", workOrderBoundaryTest, tc.testAPI, "ApexClass"},
				workOrderSource{"triggers", "WoRxContact68", ".trigger", workOrderCrossContactTrigger, "68.0", "ApexTrigger"})
			for cell, value := range tc.want {
				if observed[cell] != value {
					t.Errorf("%s: got %q, want %q", cell, observed[cell], value)
				}
			}
		})
	}
}

// The classes and trigger of historical_lookup_debug/workorder-parent/setup.
// The probe's check line printed 'OBS ' + name + '=' + actual; here it prints
// the OBS|name|value form runWorkOrderProject reads. Phase mode saved
// WoTsWork and WoTsContact at the case API (the helperApi and triggerApi
// outcomes report it), so every row runs all code at the test's own API.
const (
	workOrderSetupTest = `@IsTest private class WoTsTest {
    static final String R = 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY["IsGeneratedFromMaintenancePlan","StatusCategory","IsClosed"]';
    @TestSetup static void setup() {
        insert new Account(Name = 'setup=' + WoTsWork.attempt());
        insert new Contact(LastName = 'WoTs');
    }
    static void check(String name, Object expected, Object actual) {
        System.debug('OBS|' + name + '|' + actual);
        System.assertEquals(expected, actual, name);
    }
    @IsTest static void setupHelper68() { check('setupHelper68', R, WoTsWork.recorded('setup')); }
    @IsTest static void setupTrigger68() { check('setupTrigger68', R, WoTsWork.recorded('trig')); }
}`
	workOrderSetupWork = `public class WoTsWork {
    public static String attempt() {
        Savepoint sp = Database.setSavepoint();
        try {
            insert Schema.getGlobalDescribe().get('workorder').newSObject(null, true);
            return 'ok';
        } catch (DmlException e) {
            return String.valueOf(e.getDmlType(0)) + JSON.serialize(e.getDmlFieldNames(0));
        } finally {
            Database.rollback(sp);
        }
    }
    public static String recorded(String label) {
        String prefix = label + '=%';
        for (Account a : [SELECT Name FROM Account WHERE Name LIKE :prefix]) return a.Name.substringAfter('=');
        return 'missing';
    }
}`
	workOrderSetupContactTrigger = `trigger WoTsContact on Contact (after insert) {
    String value = 'ok';
    try {
        insert Schema.getGlobalDescribe().get('workorder').newSObject(null, true);
    } catch (DmlException e) {
        value = String.valueOf(e.getDmlType(0)) + JSON.serialize(e.getDmlFieldNames(0));
    }
    insert new Account(Name = 'trig=' + value);
}`
)

func runWorkOrderSetup(t *testing.T, testAPI, codeAPI string) map[string]string {
	t.Helper()
	_, observed := runWorkOrderProject(t, "WoTsTest",
		workOrderSource{"classes", "WoTsTest", ".cls", workOrderSetupTest, testAPI, "ApexClass"},
		workOrderSource{"classes", "WoTsWork", ".cls", workOrderSetupWork, codeAPI, "ApexClass"},
		workOrderSource{"triggers", "WoTsContact", ".trigger", workOrderSetupContactTrigger, codeAPI, "ApexTrigger"})
	return observed
}

// NATIVE @TestSetup code saved at the test API accepts before 67
// historical_lookup_debug/workorder-parent/setup/org.tsv:2 @IsTest 50.0
// historical_lookup_debug/workorder-parent/setup/org.tsv:3 @IsTest 60.0
// historical_lookup_debug/workorder-parent/setup/org.tsv:4 @IsTest 66.0
// NATIVE @TestSetup code saved at the test API rejects at 67
// historical_lookup_debug/workorder-parent/setup/org.tsv:5 @IsTest 67.0
//
// A helper and a Contact trigger called from @TestSetup insert a loaded
// WorkOrder. The probe asserted the rejection, so a Pass carries it and a Fail
// carries the native value as Actual.
func TestSavedWorkOrderParentSetupNative(t *testing.T) {
	asserted := map[string]string{
		"setupHelper68": workOrderParentRowError, "setupTrigger68": workOrderParentRowError,
		"helperApi": "68.0", "triggerApi": "68.0",
	}
	byAPI := workOrderToolingNative(t, "setup/org.tsv", "WoTsSetup", asserted, nil)
	if len(byAPI) != 4 {
		t.Fatalf("want 4 setup rows, got %d", len(byAPI))
	}
	for _, api := range []string{"50.0", "60.0", "66.0", "67.0"} {
		native := byAPI[api]
		if native["helperApi"] != api || native["triggerApi"] != api {
			t.Fatalf("API %s: the row saved the helper at %s and the trigger at %s", api, native["helperApi"], native["triggerApi"])
		}
		t.Run(api, func(t *testing.T) {
			observed := runWorkOrderSetup(t, api, api)
			for _, method := range []string{"setupHelper68", "setupTrigger68"} {
				if observed[method] != native[method] {
					t.Errorf("%s: got %q, want native %q", method, observed[method], native[method])
				}
			}
		})
	}
}

// A helper and a trigger saved at 68, called from @TestSetup of a test saved
// before 67, have no native row: the setup rows saved all code at the test API
// (setup/org.tsv:2-5, origin/org.tsv:2-3), and the cross rows ran only a helper
// saved at 60 from setup (cross/org.tsv:10-14 testSetupTo60). These cells stay
// at the merge-base "ok".
func TestSavedWorkOrderParentSetupUncaptured(t *testing.T) {
	for _, api := range []string{"50.0", "60.0", "66.0"} {
		t.Run(api, func(t *testing.T) {
			observed := runWorkOrderSetup(t, api, "68.0")
			for _, method := range []string{"setupHelper68", "setupTrigger68"} {
				if observed[method] != "ok" {
					t.Errorf("%s: got %q, want merge-base ok", method, observed[method])
				}
			}
		})
	}
}

// Anonymous Apex has no test entry. A saved class at 68 called from it has
// no native row and stays at merge-base "ok", like the anonymous rows
// (matrix/org.tsv:6-8).
func TestAnonymousWorkOrderParentSavedCallee(t *testing.T) {
	root := writeWorkOrderParentAnonymousProject(t)
	path := filepath.Join(root, "force-app/main/default/classes/WoAxisWork.cls")
	writeFile(t, path, workOrderOriginWork)
	writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>`)
	index := loadTestIndex(t, root)
	for _, api := range []string{"66.0", "68.0"} {
		if got := runAnonymousRouteProbe(t, index, api, `System.debug(WoAxisWork.attempt('single'));`); got != "Assertion Failed: ok" {
			t.Fatalf("API %s: got %q, want ok", api, got)
		}
	}
}

// The classes and triggers of historical_lookup_debug/workorder-parent/relay.
// The capture saved the three helpers and WoRlContact60 through tooling at
// 50, 60, 66 and 60; WoRlBack, WoRlTest and WoRlNoop take the case API.
const (
	workOrderRelayTest = `@IsTest private class WoRlTest {
    static final String R = 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY["IsGeneratedFromMaintenancePlan","StatusCategory","IsClosed"]';
    static String via(String cls, String action) {
        Type t = Type.forName(cls);
        if (t == null) return 'missing class ' + cls;
        return (String) ((System.Callable) t.newInstance()).call(action, null);
    }
    static void check(String name, String expected, String actual) {
        System.debug('OBS|' + name + '|' + actual);
        System.assertEquals(expected, actual, name);
    }
    @IsTest static void relayTo50() { check('relayTo50', R, via('WoRlHelper50', 'single')); }
    @IsTest static void relayTo60() { check('relayTo60', R, via('WoRlHelper60', 'single')); }
    @IsTest static void relayTo66() { check('relayTo66', R, via('WoRlHelper66', 'single')); }
    @IsTest static void relay60Back() { check('relay60Back', R, via('WoRlHelper60', 'back')); }
    @IsTest static void mixedStmt60() { check('mixedStmt60', R, via('WoRlHelper60', 'mixedStmt')); }
    @IsTest static void mixedPartial60() { check('mixedPartial60', R + ',ok', via('WoRlHelper60', 'mixedPartial')); }
    @IsTest static void sameApiControl() { check('sameApiControl', R, via('WoRlBack', 'single')); }
    @IsTest static void trigger60() {
        insert new Contact(LastName = 'RlTrigger');
        String value = 'missing';
        for (Account a : [SELECT Name FROM Account WHERE Name LIKE 'trig=%']) value = a.Name.substringAfter('=');
        check('trigger60', R, value);
    }
}`
	workOrderRelayBack = `public class WoRlBack implements System.Callable {
    public Object call(String action, Map<String, Object> args) {
        Savepoint sp = Database.setSavepoint();
        try {
            insert Schema.getGlobalDescribe().get('workorder').newSObject(null, true);
            return 'ok';
        } catch (DmlException e) {
            return String.valueOf(e.getDmlType(0)) + JSON.serialize(e.getDmlFieldNames(0));
        } finally {
            Database.rollback(sp);
        }
    }
}`
	workOrderRelayHelper = `public class %s implements System.Callable {
    public Object call(String action, Map<String, Object> args) {
        if (action == 'back') return ((System.Callable) Type.forName('WoRlBack').newInstance()).call('single', null);
        Savepoint sp = Database.setSavepoint();
        try {
            SObject row = Schema.getGlobalDescribe().get('workorder').newSObject(null, true);
            if (action == 'single') {
                insert row;
            } else if (action == 'mixedStmt') {
                insert new List<SObject>{new Account(Name = 'RlMixed'), row};
            } else if (action == 'mixedPartial') {
                List<String> parts = new List<String>();
                for (Database.SaveResult r : Database.insert(new List<SObject>{row, new Account(Name = 'RlMixed')}, false)) {
                    parts.add(r.isSuccess() ? 'ok' : String.valueOf(r.getErrors()[0].getStatusCode()) + JSON.serialize(r.getErrors()[0].getFields()));
                }
                return String.join(parts, ',');
            }
            return 'ok';
        } catch (DmlException e) {
            return String.valueOf(e.getDmlType(0)) + JSON.serialize(e.getDmlFieldNames(0));
        } finally {
            Database.rollback(sp);
        }
    }
}`
	workOrderRelayContactTrigger = `trigger WoRlContact60 on Contact (after insert) {
    String value = 'ok';
    try {
        insert Schema.getGlobalDescribe().get('workorder').newSObject(null, true);
    } catch (DmlException e) {
        value = String.valueOf(e.getDmlType(0)) + JSON.serialize(e.getDmlFieldNames(0));
    }
    insert new Account(Name = 'trig=' + value);
}`
	workOrderRelayNoopTrigger = `trigger WoRlNoop on Case (after insert) {
}`
)

// NATIVE the inserting code's API decides under a secure entry
// historical_lookup_debug/workorder-parent/relay/org.tsv:10 @IsTest 67.0
// historical_lookup_debug/workorder-parent/relay/org.tsv:11 @IsTest 68.0
// NATIVE helper and trigger APIs confirmed by the org
// historical_lookup_debug/workorder-parent/relay/org.tsv:6-9 tooling 67.0,68.0
//
// Under a test saved at 67 or 68, a loaded WorkOrder inserted by a helper
// saved at 50, 60 or 66 or by a trigger saved at 60 is accepted, also in a
// mixed statement and a mixed partial insert. A class saved at the test API
// rejects it, also when a helper saved at 60 calls it (relay60Back).
// Each method asserts the value Glade returned before the capture, so a Pass
// carries the asserted value and a Fail carries the native value as Actual.
func TestSavedWorkOrderParentRelayNative(t *testing.T) {
	asserted := map[string]string{
		"relayTo50": workOrderParentRowError, "relayTo60": workOrderParentRowError,
		"relayTo66": workOrderParentRowError, "relay60Back": workOrderParentRowError,
		"mixedStmt60": workOrderParentRowError, "mixedPartial60": workOrderParentRowError + ",ok",
		"sameApiControl": workOrderParentRowError, "trigger60": workOrderParentRowError,
	}
	byAPI := workOrderToolingNative(t, "relay/org.tsv", "WoRlRelay", asserted, []string{
		`"Name":"WoRlHelper50","ApiVersion":50}`, `"Name":"WoRlHelper60","ApiVersion":60}`,
		`"Name":"WoRlHelper66","ApiVersion":66}`, `"Name":"WoRlContact60","ApiVersion":60}`,
	})
	if len(byAPI) != 2 {
		t.Fatalf("want 2 relay rows, got %d", len(byAPI))
	}
	for _, api := range []string{"67.0", "68.0"} {
		native := byAPI[api]
		t.Run(api, func(t *testing.T) {
			_, observed := runWorkOrderProject(t, "WoRlTest",
				workOrderSource{"classes", "WoRlTest", ".cls", workOrderRelayTest, api, "ApexClass"},
				workOrderSource{"classes", "WoRlBack", ".cls", workOrderRelayBack, api, "ApexClass"},
				workOrderSource{"classes", "WoRlHelper50", ".cls", fmt.Sprintf(workOrderRelayHelper, "WoRlHelper50"), "50.0", "ApexClass"},
				workOrderSource{"classes", "WoRlHelper60", ".cls", fmt.Sprintf(workOrderRelayHelper, "WoRlHelper60"), "60.0", "ApexClass"},
				workOrderSource{"classes", "WoRlHelper66", ".cls", fmt.Sprintf(workOrderRelayHelper, "WoRlHelper66"), "66.0", "ApexClass"},
				workOrderSource{"triggers", "WoRlContact60", ".trigger", workOrderRelayContactTrigger, "60.0", "ApexTrigger"},
				workOrderSource{"triggers", "WoRlNoop", ".trigger", workOrderRelayNoopTrigger, api, "ApexTrigger"})
			for method, want := range native {
				if observed[method] != want {
					t.Errorf("%s: got %q, want native %q", method, observed[method], want)
				}
			}
		})
	}
}

// workOrderToolingNative reads the istest rows of caseID from a capture under
// historical_lookup_debug/workorder-parent whose tooling rows saved classes
// and triggers at fixed APIs. It checks that the class and trigger listings
// contain each saved entry, and returns each method's native value by API:
// the asserted value for a Pass, the Actual value for a Fail.
func workOrderToolingNative(t *testing.T, path, caseID string, asserted map[string]string, saved []string) map[string]map[string]string {
	t.Helper()
	listings := ""
	byAPI := map[string]map[string]string{}
	for _, row := range tier2NativeRows(t, filepath.Join("testdata/conformance/historical_lookup_debug/workorder-parent", path)) {
		if row[2] == "tooling" && strings.Contains(row[5], `"entityTypeName":"Apex`) {
			listings += row[5]
		}
		if row[0] != caseID {
			continue
		}
		if len(row) != 9 || row[2] != "istest" || row[3] != "true" || row[6] != row[1] {
			t.Fatalf("invalid %s row %q", caseID, row)
		}
		api := row[1]
		native := map[string]string{}
		for _, entry := range strings.Split(row[5], "; ") {
			name, outcome, ok := strings.Cut(entry, "=")
			if !ok || asserted[name] == "" {
				t.Fatalf("API %s: invalid outcome %q", api, entry)
			}
			if outcome == "Pass" {
				native[name] = asserted[name]
				continue
			}
			_, actual, ok := strings.Cut(outcome, ", Actual: ")
			if !ok || !strings.HasPrefix(outcome, "Fail System.AssertException: ") {
				t.Fatalf("API %s: invalid outcome %q", api, entry)
			}
			native[name] = actual
		}
		if len(native) != len(asserted) {
			t.Fatalf("API %s: got %d outcomes, want %d", api, len(native), len(asserted))
		}
		byAPI[api] = native
	}
	for _, want := range saved {
		if !strings.Contains(listings, want) {
			t.Fatalf("%s listings do not confirm %s", path, want)
		}
	}
	return byAPI
}

// The classes and triggers of historical_lookup_debug/workorder-parent/cross
// and cross-low. The capture saved WoRxHelper60, WoRxHelper68, WoRxJob60 and
// the Contact trigger WoRxContact68 through tooling at 60, 68, 60 and 68;
// WoRxTest and WoRxNoop take the case API.
const (
	workOrderCrossTest = `@IsTest private class WoRxTest {
    static String via(String cls) {
        Type t = Type.forName(cls);
        if (t == null) return 'missing class ' + cls;
        return (String) ((System.Callable) t.newInstance()).call('single', null);
    }
    static String recorded(String label) {
        String prefix = label + '=%';
        for (Account a : [SELECT Name FROM Account WHERE Name LIKE :prefix]) return a.Name.substringAfter('=');
        return 'missing';
    }
    static void check(String name, String actual) {
        System.debug('OBS|' + name + '|' + actual);
        System.assertEquals('ok', actual, name);
    }
    @TestSetup static void setup() { insert new Account(Name = 'setup=' + via('WoRxHelper60')); }
    @IsTest static void testSetupTo60() { check('testSetupTo60', recorded('setup')); }
    @IsTest static void relayTo68() { check('relayTo68', via('WoRxHelper68')); }
    @IsTest static void runAsTo60() {
        String value;
        System.runAs(new User(Id = UserInfo.getUserId())) { value = via('WoRxHelper60'); }
        check('runAsTo60', value);
    }
    @IsTest static void runAsTo68() {
        String value;
        System.runAs(new User(Id = UserInfo.getUserId())) { value = via('WoRxHelper68'); }
        check('runAsTo68', value);
    }
    @IsTest static void future60() {
        Test.startTest(); ((System.Callable) Type.forName('WoRxJob60').newInstance()).call('future', null); Test.stopTest();
        check('future60', recorded('future'));
    }
    @IsTest static void queue60() {
        Test.startTest(); ((System.Callable) Type.forName('WoRxJob60').newInstance()).call('queue', null); Test.stopTest();
        check('queue60', recorded('queue'));
    }
    @IsTest static void trigger68() {
        insert new Contact(LastName = 'RxTrigger');
        check('trigger68', recorded('trig68'));
    }
    @IsTest static void sameApiControl() {
        Savepoint sp = Database.setSavepoint();
        String value = 'ok';
        try {
            insert Schema.getGlobalDescribe().get('workorder').newSObject(null, true);
        } catch (DmlException e) {
            value = String.valueOf(e.getDmlType(0)) + JSON.serialize(e.getDmlFieldNames(0));
        }
        Database.rollback(sp);
        check('sameApiControl', value);
    }
}`
	workOrderCrossHelper = `public class %s implements System.Callable {
    public Object call(String action, Map<String, Object> args) {
        Savepoint sp = Database.setSavepoint();
        try {
            insert Schema.getGlobalDescribe().get('workorder').newSObject(null, true);
            return 'ok';
        } catch (DmlException e) {
            return String.valueOf(e.getDmlType(0)) + JSON.serialize(e.getDmlFieldNames(0));
        } finally {
            Database.rollback(sp);
        }
    }
}`
	workOrderCrossJob = `public class WoRxJob60 implements Queueable, System.Callable {
    static String attempt() {
        Savepoint sp = Database.setSavepoint();
        try {
            insert Schema.getGlobalDescribe().get('workorder').newSObject(null, true);
            return 'ok';
        } catch (DmlException e) {
            return String.valueOf(e.getDmlType(0)) + JSON.serialize(e.getDmlFieldNames(0));
        } finally {
            Database.rollback(sp);
        }
    }
    static void record(String label, String value) {
        insert new Account(Name = label + '=' + value);
    }
    @future public static void fromFuture() { record('future', attempt()); }
    public void execute(QueueableContext ctx) { record('queue', attempt()); }
    public Object call(String action, Map<String, Object> args) {
        if (action == 'future') fromFuture();
        else System.enqueueJob(new WoRxJob60());
        return null;
    }
}`
	workOrderCrossContactTrigger = `trigger WoRxContact68 on Contact (after insert) {
    String value = 'ok';
    try {
        insert Schema.getGlobalDescribe().get('workorder').newSObject(null, true);
    } catch (DmlException e) {
        value = String.valueOf(e.getDmlType(0)) + JSON.serialize(e.getDmlFieldNames(0));
    }
    insert new Account(Name = 'trig68=' + value);
}`
	workOrderCrossNoopTrigger = `trigger WoRxNoop on Case (after insert) {
}`
)

// NATIVE the inserting code's API decides, whatever the test entry API
// historical_lookup_debug/workorder-parent/cross-low/org.tsv:10 @IsTest 50.0
// historical_lookup_debug/workorder-parent/cross/org.tsv:12 @IsTest 60.0
// historical_lookup_debug/workorder-parent/cross-low/org.tsv:11 @IsTest 66.0
// historical_lookup_debug/workorder-parent/cross/org.tsv:13 @IsTest 67.0
// historical_lookup_debug/workorder-parent/cross/org.tsv:14 @IsTest 68.0
// NATIVE helper, job and trigger APIs confirmed by the org
// historical_lookup_debug/workorder-parent/cross/org.tsv:6-11 tooling 60.0,67.0,68.0
// historical_lookup_debug/workorder-parent/cross-low/org.tsv:6-9 tooling 50.0,66.0
//
// Under a test saved at 50, 60, 66, 67 or 68, a helper saved at 68 rejects the
// loaded WorkOrder, also in System.runAs of the running user, and so does a
// trigger saved at 68. A helper saved at 60 accepts, also in runAs and from
// @TestSetup, and an @future method or Queueable saved at 60 accepts. The
// test class's own insert rejects at 67 and 68 only. Each method asserted
// "ok" at capture time.
func TestSavedWorkOrderParentCrossNative(t *testing.T) {
	asserted := map[string]string{}
	for _, method := range []string{"testSetupTo60", "relayTo68", "runAsTo60", "runAsTo68", "future60", "queue60", "trigger68", "sameApiControl"} {
		asserted[method] = "ok"
	}
	saved := []string{
		`"Name":"WoRxHelper60","ApiVersion":60}`, `"Name":"WoRxHelper68","ApiVersion":68}`,
		`"Name":"WoRxJob60","ApiVersion":60}`, `"Name":"WoRxContact68","ApiVersion":68}`,
	}
	byAPI := workOrderToolingNative(t, "cross/org.tsv", "WoRxCross", asserted, saved)
	for api, native := range workOrderToolingNative(t, "cross-low/org.tsv", "WoRxCross", asserted, saved) {
		byAPI[api] = native
	}
	if len(byAPI) != 5 {
		t.Fatalf("want 5 cross rows, got %d", len(byAPI))
	}
	for _, api := range []string{"50.0", "60.0", "66.0", "67.0", "68.0"} {
		native := byAPI[api]
		t.Run(api, func(t *testing.T) {
			_, observed := runWorkOrderProject(t, "WoRxTest",
				workOrderSource{"classes", "WoRxTest", ".cls", workOrderCrossTest, api, "ApexClass"},
				workOrderSource{"classes", "WoRxHelper60", ".cls", fmt.Sprintf(workOrderCrossHelper, "WoRxHelper60"), "60.0", "ApexClass"},
				workOrderSource{"classes", "WoRxHelper68", ".cls", fmt.Sprintf(workOrderCrossHelper, "WoRxHelper68"), "68.0", "ApexClass"},
				workOrderSource{"classes", "WoRxJob60", ".cls", workOrderCrossJob, "60.0", "ApexClass"},
				workOrderSource{"triggers", "WoRxContact68", ".trigger", workOrderCrossContactTrigger, "68.0", "ApexTrigger"},
				workOrderSource{"triggers", "WoRxNoop", ".trigger", workOrderCrossNoopTrigger, api, "ApexTrigger"})
			for method, want := range native {
				if observed[method] != want {
					t.Errorf("%s: got %q, want native %q", method, observed[method], want)
				}
			}
		})
	}
}

// The classes of historical_lookup_debug/workorder-parent/shapes. The capture
// saved WoRyShapes60 and WoRyShapes68 through tooling at 60 and 68; WoRyTest
// and the Case trigger WoRyNoop take the case API.
const (
	workOrderShapesTest = `@IsTest private class WoRyTest {
    static final String REJ = 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY["IsGeneratedFromMaintenancePlan","StatusCategory","IsClosed"]';
    static String via(String cls, String action) {
        Type t = Type.forName(cls);
        if (t == null) return 'missing class ' + cls;
        return (String) ((System.Callable) t.newInstance()).call(action, null);
    }
    static void check(String name, String expected, String actual) {
        System.debug('OBS|' + name + '|' + actual);
        System.assertEquals(expected, actual, name);
    }
    @IsTest static void dbSingle68() { check('dbSingle68', REJ, via('WoRyShapes68', 'dbSingle')); }
    @IsTest static void dbPartialTwo68() { check('dbPartialTwo68', REJ + ',' + REJ, via('WoRyShapes68', 'dbPartialTwo')); }
    @IsTest static void dbPartialMixed68() { check('dbPartialMixed68', REJ + ',ok', via('WoRyShapes68', 'dbPartialMixed')); }
    @IsTest static void dbSingle60() { check('dbSingle60', 'ok', via('WoRyShapes60', 'dbSingle')); }
    @IsTest static void dbPartialTwo60() { check('dbPartialTwo60', 'ok,ok', via('WoRyShapes60', 'dbPartialTwo')); }
    @IsTest static void dbPartialMixed60() { check('dbPartialMixed60', 'ok,ok', via('WoRyShapes60', 'dbPartialMixed')); }
}`
	workOrderShapesHelper = `public class %s implements System.Callable {
    static String row(Database.SaveResult r) {
        return r.isSuccess() ? 'ok' : String.valueOf(r.getErrors()[0].getStatusCode()) + JSON.serialize(r.getErrors()[0].getFields());
    }
    static SObject loaded() {
        return Schema.getGlobalDescribe().get('workorder').newSObject(null, true);
    }
    public Object call(String action, Map<String, Object> args) {
        Savepoint sp = Database.setSavepoint();
        try {
            List<String> parts = new List<String>();
            if (action == 'dbSingle') {
                parts.add(row(Database.insert(loaded())));
            } else if (action == 'dbPartialTwo') {
                for (Database.SaveResult r : Database.insert(new List<SObject>{loaded(), loaded()}, false)) parts.add(row(r));
            } else if (action == 'dbPartialMixed') {
                for (Database.SaveResult r : Database.insert(new List<SObject>{loaded(), new Account(Name = 'RyMixed')}, false)) parts.add(row(r));
            } else {
                return 'unknown ' + action;
            }
            return String.join(parts, ',');
        } catch (DmlException e) {
            return String.valueOf(e.getDmlType(0)) + JSON.serialize(e.getDmlFieldNames(0));
        } finally {
            Database.rollback(sp);
        }
    }
}`
	workOrderShapesNoopTrigger = `trigger WoRyNoop on Case (after insert) {
}`
)

// NATIVE a helper saved at 68 rejects Database.insert shapes under older tests
// historical_lookup_debug/workorder-parent/shapes/org.tsv:6 @IsTest 60.0
// historical_lookup_debug/workorder-parent/shapes/org.tsv:7 @IsTest 66.0
// NATIVE helper APIs confirmed by the org
// historical_lookup_debug/workorder-parent/shapes/org.tsv:4-5 tooling 60.0,66.0
//
// Under a test saved at 60 or 66, a helper saved at 68 rejects
// Database.insert(row), fails both rows of Database.insert([WO, WO], false),
// and fails only the WorkOrder row of Database.insert([WO, Account], false).
// A helper saved at 60 accepts all three. Each method asserted the value
// shown at capture time.
func TestSavedWorkOrderParentShapesNative(t *testing.T) {
	asserted := map[string]string{
		"dbSingle68":       workOrderParentRowError,
		"dbPartialTwo68":   workOrderParentRowError + "," + workOrderParentRowError,
		"dbPartialMixed68": workOrderParentRowError + ",ok",
		"dbSingle60":       "ok",
		"dbPartialTwo60":   "ok,ok",
		"dbPartialMixed60": "ok,ok",
	}
	saved := []string{`"Name":"WoRyShapes60","ApiVersion":60}`, `"Name":"WoRyShapes68","ApiVersion":68}`}
	byAPI := workOrderToolingNative(t, "shapes/org.tsv", "WoRyShapes", asserted, saved)
	if len(byAPI) != 2 {
		t.Fatalf("want 2 shapes rows, got %d", len(byAPI))
	}
	for _, api := range []string{"60.0", "66.0"} {
		native := byAPI[api]
		t.Run(api, func(t *testing.T) {
			_, observed := runWorkOrderProject(t, "WoRyTest",
				workOrderSource{"classes", "WoRyTest", ".cls", workOrderShapesTest, api, "ApexClass"},
				workOrderSource{"classes", "WoRyShapes60", ".cls", fmt.Sprintf(workOrderShapesHelper, "WoRyShapes60"), "60.0", "ApexClass"},
				workOrderSource{"classes", "WoRyShapes68", ".cls", fmt.Sprintf(workOrderShapesHelper, "WoRyShapes68"), "68.0", "ApexClass"},
				workOrderSource{"triggers", "WoRyNoop", ".trigger", workOrderShapesNoopTrigger, api, "ApexTrigger"})
			for method, want := range native {
				if observed[method] != want {
					t.Errorf("%s: got %q, want native %q", method, observed[method], want)
				}
			}
		})
	}
}
