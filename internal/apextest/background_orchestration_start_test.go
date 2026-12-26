package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Rule O1 in docs/api68/api68-query-proj-orchestration.md. C lines 1467–1482 and
// 4166–4180 record a passing saved test with one STARTED event after two
// starts of the background flow; NATIVE query_projection_orchestration/org.tsv:34
// (QP_flow_early) records the same starts at APIs 50–52.
func TestSavedBackgroundOrchestrationStarts(t *testing.T) {
	const class = "BackgroundOrchestrationStartTest"
	for _, fixture := range []struct {
		family   string
		firstAPI int
	}{
		{"nulls_order_orchestration_workitem_related", 53},
		{"nulls_order_orchestration_workitem_parent", 54},
	} {
		dir := filepath.Join("testdata", "conformance", fixture.family)
		body := readSavedApexFixture(t, filepath.Join(dir, "start.apex"))
		source := fmt.Sprintf("@IsTest private class %s { @IsTest static void probe() { %s } }", class, body)
		for major := fixture.firstAPI; major <= 68; major++ {
			api := fmt.Sprintf("%d.0", major)
			t.Run(fixture.family+"/"+api, func(t *testing.T) {
				root := copyNativeBehaviorProject(t, filepath.Join(dir, "project"), api)
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
				path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				assertVMCoreSavedTest(t, root, class, backgroundOrchestrationStarted)
			})
		}
	}
	for _, api := range []string{"50.0", "51.0", "52.0"} {
		t.Run("NATIVE org.tsv:34 early/"+api, func(t *testing.T) {
			root, class := backgroundOrchestrationTestProject(t, api, backgroundOrchestrationStartBody(t))
			assertVMCoreSavedTest(t, root, class, backgroundOrchestrationStarted)
		})
	}
}

var (
	backgroundOrchestrationStarted     = vmCoreNativeObservation{Status: testreport.StatusPass, Method: "probe", Debug: []string{"STARTED"}}
	backgroundOrchestrationUnavailable = vmCoreNativeObservation{
		Status: testreport.StatusFail, Method: "probe", ExceptionType: "System.TypeException", Message: "Invalid type: SyntheticOrchestration",
	}
)

// Each NATIVE case cites the first row of its query_projection_orchestration/org.tsv
// block (saved tests at APIs 53–68). All of them fail on the merge base with
// the unavailable-type TypeException. The boundary cases change a shape no
// native row shows and keep that merge-base exception.
func TestBackgroundOrchestrationNativeShapes(t *testing.T) {
	const call = "'SyntheticOrchestration',new Map<String,Object>()"
	const counts = "System.assertEquals(2,[SELECT COUNT() FROM FlowOrchestrationInstance]);" +
		"System.assertEquals(2,[SELECT COUNT() FROM FlowOrchestrationStageInstance]);" +
		"System.assertEquals(2,[SELECT COUNT() FROM FlowOrchestrationStepInstance]);" +
		"System.assertEquals(0,[SELECT COUNT() FROM FlowInterview WHERE InterviewStatus='Paused']);"
	for _, tc := range []struct {
		name, api, file, old, replacement, body, args, helper, remove string
		seeAllData                                                    bool
		want                                                          vmCoreNativeObservation
	}{
		{name: "NATIVE org.tsv:37 parent decision", file: "SyntheticOrchestration", old: "<orchestratedStages>",
			replacement: "<decisions><name>Alternate</name><label>Alternate</label><locationX>0</locationX><locationY>0</locationY><defaultConnectorLabel>Default</defaultConnectorLabel></decisions><orchestratedStages>"},
		{name: "NATIVE org.tsv:53 draft child", file: "SyntheticFutureWait", old: "<status>Active", replacement: "<status>Draft"},
		{name: "NATIVE org.tsv:53 obsolete child", file: "SyntheticFutureWait", old: "<status>Active", replacement: "<status>Obsolete"},
		{name: "NATIVE org.tsv:69 child interview label expression", file: "SyntheticFutureWait",
			old:         "<interviewLabel>Synthetic Future Wait</interviewLabel>",
			replacement: "<interviewLabel>{!caption}</interviewLabel><variables><name>caption</name><dataType>String</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput><value><stringValue>child default</stringValue></value></variables>"},
		{name: "NATIVE org.tsv:85 committed rows", body: "for(Integer i=0;i<2;i++){Flow.Interview f=Flow.Interview.createInterview(" + call + ");f.start();}" + counts + "System.debug('STARTED');"},
		{name: "NATIVE org.tsv:101 single start", body: "Flow.Interview f=Flow.Interview.createInterview(" + call + ");f.start();System.debug('STARTED');"},
		{name: "NATIVE org.tsv:117 create only", body: "Flow.Interview f=Flow.Interview.createInterview(" + call + ");System.assertNotEquals(null,f);System.debug('STARTED');"},
		{name: "NATIVE org.tsv:133 start in helper", body: "for(Integer i=0;i<2;i++){startFlow(Flow.Interview.createInterview(" + call + "));}System.debug('STARTED');",
			helper: "private static void startFlow(Flow.Interview f) { f.start(); }"},
		{name: "NATIVE org.tsv:149 variable name", args: "flowName,new Map<String,Object>()"},
		{name: "NATIVE org.tsv:149 variable input", args: "'SyntheticOrchestration',inputs"},
		{name: "NATIVE org.tsv:165 input value", args: "'SyntheticOrchestration',new Map<String,Object>{'caption'=>'parent input'}"},
		{name: "NATIVE org.tsv:181 empty namespace overload", args: "'','SyntheticOrchestration',new Map<String,Object>()"},
		{name: "NATIVE org.tsv:197 child wait duration", file: "SyntheticFutureWait", old: "<offset>365", replacement: "<offset>1"},
		{name: "NATIVE org.tsv:197 child wait connector", file: "SyntheticFutureWait",
			old: "<targetReference>Finish</targetReference>", replacement: "<targetReference>Finish</targetReference><isGoTo>true</isGoTo>"},
		// Local contract (platform_passive_members.go Flow.Interview.start and
		// getVariableValue): the started receiver reads variables; an
		// unstarted one keeps the existing error.
		{name: "started receiver", body: "Flow.Interview f=Flow.Interview.createInterview(" + call + ");" +
			"try{f.getVariableValue('absent');System.assert(false);}catch(FlowException e){System.assertEquals('Interview not started',e.getMessage());}" +
			"f.start();System.assertEquals(null,f.getVariableValue('absent'));System.debug('STARTED');"},
		// Boundaries: no native row shows these shapes.
		{name: "namespace", args: "'other','SyntheticOrchestration',new Map<String,Object>()",
			want: vmCoreNativeObservation{Status: testreport.StatusFail, Method: "probe", ExceptionType: "System.TypeException", Message: "Invalid type: other.SyntheticOrchestration"}},
		{name: "start filter", file: "SyntheticOrchestration", old: "<start>", replacement: "<start><filterLogic>and</filterLogic><filters><field>Id</field><operator>IsNull</operator><value><booleanValue>false</booleanValue></value></filters>", want: backgroundOrchestrationUnavailable},
		{name: "start formula", file: "SyntheticOrchestration", old: "<start>", replacement: "<start><filterFormula>false</filterFormula>", want: backgroundOrchestrationUnavailable},
		{name: "interactive step", file: "SyntheticOrchestration", old: ">stepBackground<", replacement: ">stepInteractive<", want: backgroundOrchestrationUnavailable},
		// A class below 50.0 runs at 50.0 (docs/RELEASE_POLICY.md).
		{name: "API 49", api: "49.0"},
		{name: "future method", body: "Test.startTest();startAsync();Test.stopTest();System.debug('STARTED');",
			helper: "@future private static void startAsync() { Flow.Interview f=Flow.Interview.createInterview(" + call + ");f.start(); }",
			want:   backgroundOrchestrationUnavailable},
		{name: "inactive parent", file: "SyntheticOrchestration", old: "<status>Active", replacement: "<status>Draft", want: backgroundOrchestrationUnavailable},
		// Every native row is an isolated test (SeeAllData off).
		{name: "SeeAllData test", seeAllData: true, want: backgroundOrchestrationUnavailable},
		// Every native graph deploys its child at metadata API 62.0 and
		// connects its start straight to the stage (org.tsv:37 adds an
		// unconnected decision).
		{name: "missing child flow", remove: "SyntheticFutureWait", want: backgroundOrchestrationUnavailable},
		{name: "parent metadata API 50", file: "SyntheticOrchestration", old: "<apiVersion>62.0", replacement: "<apiVersion>50.0", want: backgroundOrchestrationUnavailable},
		{name: "child metadata API 50", file: "SyntheticFutureWait", old: "<apiVersion>62.0", replacement: "<apiVersion>50.0", want: backgroundOrchestrationUnavailable},
		{name: "decision bypassing the stage", file: "SyntheticOrchestration",
			old:         "<connector><targetReference>Stage1</targetReference></connector></start>",
			replacement: "<connector><targetReference>Alternate</targetReference></connector></start><decisions><name>Alternate</name><label>Alternate</label><locationX>0</locationX><locationY>0</locationY><defaultConnectorLabel>Default</defaultConnectorLabel></decisions>",
			want:        backgroundOrchestrationUnavailable},
		// NATIVE RepeatStart orchestration_runtime/org.tsv:10 istest 68.0
		// Check the exception before the existing single-write controls.
		{name: "second start on one receiver", body: "Flow.Interview f=Flow.Interview.createInterview(" + call + ");f.start();" +
			"try{f.start();System.assert(false);}catch(FlowException e){System.assertEquals('Interview already started.',e.getMessage());}" +
			"System.assertEquals(1,[SELECT COUNT() FROM FlowOrchestrationInstance]);" +
			"System.assertEquals(1,[SELECT COUNT() FROM FlowOrchestrationStageInstance]);" +
			"System.assertEquals(1,[SELECT COUNT() FROM FlowOrchestrationStepInstance]);System.debug('STARTED');"},
		{name: "second start at unobserved API", api: "66.0", body: "Flow.Interview f=Flow.Interview.createInterview(" + call + ");f.start();f.start();", want: backgroundOrchestrationUnavailable},
		{name: "second start under runAs", body: "Flow.Interview f=Flow.Interview.createInterview(" + call + ");f.start();System.runAs(new User(Id=UserInfo.getUserId())){f.start();}", want: backgroundOrchestrationUnavailable},
		{name: "step identity at unobserved API", api: "66.0", body: backgroundOrchestrationStartBody(t) +
			"List<FlowOrchestrationStepInstance> rows=[SELECT Id FROM FlowOrchestrationStepInstance];",
			want: vmCoreNativeObservation{Status: testreport.StatusFail, Method: "probe", Debug: []string{"STARTED"}, ExceptionType: "System.TypeException", Message: "Invalid type: SyntheticOrchestration"}},
		{name: "step identity with extra field", body: backgroundOrchestrationStartBody(t) +
			"List<FlowOrchestrationStepInstance> rows=[SELECT Id, StageInstanceId FROM FlowOrchestrationStepInstance];",
			want: vmCoreNativeObservation{Status: testreport.StatusFail, Method: "probe", Debug: []string{"STARTED"}, ExceptionType: "System.TypeException", Message: "Invalid type: SyntheticOrchestration"}},
		{name: "start in runAs after creation", body: "Flow.Interview f=Flow.Interview.createInterview(" + call + ");System.runAs(new User(Id=UserInfo.getUserId())){f.start();}", want: backgroundOrchestrationUnavailable},
		{name: "dynamic step projection", body: backgroundOrchestrationStartBody(t) +
			"Database.query('SELECT StageInstanceId FROM FlowOrchestrationStepInstance');",
			want: vmCoreNativeObservation{Status: testreport.StatusFail, Method: "probe", Debug: []string{"STARTED"}, ExceptionType: "System.TypeException", Message: "Invalid type: SyntheticOrchestration"}},
		{name: "child with sharing", file: "SyntheticFutureWait", old: "SystemModeWithoutSharing", replacement: "SystemModeWithSharing", want: backgroundOrchestrationUnavailable},
		{name: "parent with sharing", file: "SyntheticOrchestration", old: "SystemModeWithoutSharing", replacement: "SystemModeWithSharing", want: backgroundOrchestrationUnavailable},
		{name: "unreachable wait", file: "SyntheticFutureWait", old: "<targetReference>WaitFuture", replacement: "<targetReference>Finish", want: backgroundOrchestrationUnavailable},
		{name: "anonymous read floor does not apply in tests", api: "52.0", body: backgroundOrchestrationStartBody(t) +
			"System.assertEquals(0,[SELECT COUNT() FROM FlowOrchestrationInstance]);" +
			"System.assertEquals(0,Database.countQuery('SELECT COUNT() FROM FlowOrchestrationInstance'));"},
		// org.tsv:34 records starts at 50-52 but reads no row; none is written.
		{name: "no rows below API 53", api: "50.0", body: "for(Integer i=0;i<2;i++){Flow.Interview.createInterview(" + call + ").start();}" +
			"System.assertEquals(0,[SELECT COUNT() FROM FlowOrchestrationStepInstance]);System.debug('STARTED');"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := tc.api
			if api == "" {
				api = "68.0"
			}
			body := tc.body
			if body == "" {
				body = backgroundOrchestrationStartBody(t)
			}
			switch tc.args {
			case "":
			case "flowName,new Map<String,Object>()":
				body = "String flowName='SyntheticOrchestration';" + body
			case "'SyntheticOrchestration',inputs":
				body = "Map<String,Object> inputs=new Map<String,Object>();" + body
			}
			if tc.args != "" {
				body = strings.Replace(body, call, tc.args, 1)
			}
			root, class := backgroundOrchestrationTestProject(t, api, body)
			if tc.seeAllData {
				path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
				writeFile(t, path, strings.Replace(readSavedApexFixture(t, path), "@IsTest private class", "@IsTest(SeeAllData=true) private class", 1))
			}
			if tc.remove != "" {
				if err := os.Remove(filepath.Join(root, "force-app/main/default/flows", tc.remove+".flow-meta.xml")); err != nil {
					t.Fatal(err)
				}
			}
			if tc.helper != "" {
				path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
				writeFile(t, path, strings.TrimSuffix(readSavedApexFixture(t, path), "}")+tc.helper+"}")
			}
			if tc.file != "" {
				path := filepath.Join(root, "force-app/main/default/flows", tc.file+".flow-meta.xml")
				source := readSavedApexFixture(t, path)
				if !strings.Contains(source, tc.old) {
					t.Fatalf("fixture %s has no %q", tc.file, tc.old)
				}
				writeFile(t, path, strings.Replace(source, tc.old, tc.replacement, 1))
			}
			want := tc.want
			if want.Status == "" {
				want = backgroundOrchestrationStarted
			}
			assertVMCoreSavedTest(t, root, class, want)
		})
	}
}

func backgroundOrchestrationStartBody(t *testing.T) string {
	t.Helper()
	body := readSavedApexFixture(t, filepath.Join("testdata", "conformance", "nulls_order_orchestration_workitem_parent", "start.apex"))
	if !strings.Contains(body, "'SyntheticOrchestration',new Map<String,Object>()") {
		t.Fatal("start.apex changed")
	}
	return body
}

func backgroundOrchestrationTestProject(t *testing.T, api, body string) (string, string) {
	t.Helper()
	const class = "BackgroundOrchestrationScopeTest"
	root := copyNativeBehaviorProject(t, filepath.Join("testdata", "conformance", "nulls_order_orchestration_workitem_parent", "project"), api)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	writeFile(t, path, "@IsTest private class "+class+" { @IsTest static void probe() { "+body+" } }")
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	// Remove the unrelated work-item companions that Salesforce rejected at
	// older APIs; the orchestration graphs stay.
	companions, err := filepath.Glob(filepath.Join(filepath.Dir(path), "Null*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, companion := range companions {
		if err := os.Remove(companion); err != nil {
			t.Fatal(err)
		}
	}
	return root, class
}

// A start from a record trigger is not shown by any native row (rule O1 limits
// the entry to a saved test or Execute Anonymous outside trigger context), so
// it keeps the merge-base TypeException.
func TestBackgroundOrchestrationStartFromTriggerStaysUnavailable(t *testing.T) {
	const message = "Invalid type: SyntheticOrchestration"
	body := "Test.startTest();insert new Account(Name='Q');Test.stopTest();" +
		"System.assertEquals('" + message + "',OrchestrationTriggerProbe.failure);System.debug('TRIGGER_UNAVAILABLE');"
	root, class := backgroundOrchestrationTestProject(t, "68.0", body)
	classes := filepath.Join(root, "force-app/main/default/classes")
	writeFile(t, filepath.Join(classes, "OrchestrationTriggerProbe.cls"), "public class OrchestrationTriggerProbe { public static String failure; }")
	writeFile(t, filepath.Join(classes, "OrchestrationTriggerProbe.cls-meta.xml"), "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")
	triggers := filepath.Join(root, "force-app/main/default/triggers")
	writeFile(t, filepath.Join(triggers, "OrchestrationStartTrigger.trigger"),
		"trigger OrchestrationStartTrigger on Account (after insert) { try { Flow.Interview.createInterview('SyntheticOrchestration',new Map<String,Object>()).start(); OrchestrationTriggerProbe.failure='started'; } catch (TypeException e) { OrchestrationTriggerProbe.failure=e.getMessage(); } }")
	writeFile(t, filepath.Join(triggers, "OrchestrationStartTrigger.trigger-meta.xml"), "<ApexTrigger><apiVersion>68.0</apiVersion><status>Active</status></ApexTrigger>")
	assertVMCoreSavedTest(t, root, class, vmCoreNativeObservation{Status: testreport.StatusPass, Method: "probe", Debug: []string{"TRIGGER_UNAVAILABLE"}})
}

// A trigger that calls a handler class starts from the handler's frame, where
// currentTrigger is clear. No native row starts under a trigger, so the
// handler keeps the merge-base TypeException too.
func TestBackgroundOrchestrationStartFromTriggerHandlerStaysUnavailable(t *testing.T) {
	const message = "Invalid type: SyntheticOrchestration"
	body := "Test.startTest();insert new Account(Name='Q');Test.stopTest();" +
		"System.assertEquals('" + message + "',OrchestrationTriggerProbe.failure);System.debug('TRIGGER_UNAVAILABLE');"
	root, class := backgroundOrchestrationTestProject(t, "68.0", body)
	classes := filepath.Join(root, "force-app/main/default/classes")
	writeFile(t, filepath.Join(classes, "OrchestrationTriggerProbe.cls"), "public class OrchestrationTriggerProbe { public static String failure; "+
		"public static void start() { try { Flow.Interview.createInterview('SyntheticOrchestration',new Map<String,Object>()).start(); failure='started'; } catch (TypeException e) { failure=e.getMessage(); } } }")
	writeFile(t, filepath.Join(classes, "OrchestrationTriggerProbe.cls-meta.xml"), "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")
	triggers := filepath.Join(root, "force-app/main/default/triggers")
	writeFile(t, filepath.Join(triggers, "OrchestrationStartTrigger.trigger"), "trigger OrchestrationStartTrigger on Account (after insert) { OrchestrationTriggerProbe.start(); }")
	writeFile(t, filepath.Join(triggers, "OrchestrationStartTrigger.trigger-meta.xml"), "<ApexTrigger><apiVersion>68.0</apiVersion><status>Active</status></ApexTrigger>")
	assertVMCoreSavedTest(t, root, class, vmCoreNativeObservation{Status: testreport.StatusPass, Method: "probe", Debug: []string{"TRIGGER_UNAVAILABLE"}})
}

// The saved sources in orchestration_start_observations/org.tsv:5-19 never
// executed. The separate RepeatStart runtime rows now cover receiver reuse.
// The remaining wrapped statements are still merge-base controls.
func TestBackgroundOrchestrationUnobservedOperations(t *testing.T) {
	const dir = "testdata/conformance/orchestration_start_observations"
	for _, tc := range []struct{ name, flow string }{
		{"restart", "ReviewSequence"},
		{"step_links", "ReviewSequence"},
		{"no_wait", "QuickSequence"},
		{"run_as", "ReviewSequence"},
		{"output_value", "LabeledSequence"},
	} {
		for _, api := range []string{"62.0", "67.0", "68.0"} {
			t.Run(tc.name+"/"+api, func(t *testing.T) {
				root := t.TempDir()
				if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(dir+"/force-app")); err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
				const class = "BackgroundInterviewBoundaryTest"
				path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
				body := readSavedApexFixture(t, filepath.Join(dir, tc.name+".apex"))
				writeFile(t, path, "@IsTest private class "+class+" { @IsTest static void probe() { "+body+" } }")
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				want := backgroundOrchestrationUnavailable
				want.Message = "Invalid type: " + tc.flow
				if tc.name == "restart" {
					// NATIVE RepeatStart orchestration_runtime/org.tsv:8 istest 62.0
					// NATIVE RepeatStart orchestration_runtime/org.tsv:9 istest 67.0
					// NATIVE RepeatStart orchestration_runtime/org.tsv:10 istest 68.0
					want.ExceptionType = "System.FlowException"
					want.Message = "Interview already started."
				}
				assertVMCoreSavedTest(t, root, class, want)
			})
		}
	}
}

// NATIVE StepFilter orchestration_runtime/org.tsv:4 istest 68.0
// NATIVE StepRead orchestration_runtime/org.tsv:7 istest 68.0
// Exercise the same stored relationships with a different predicate order,
// flow name and namespace overload. Identity reads use ordinary inline SOQL.
func TestOrchestrationStepIdentityScope(t *testing.T) {
	const body = `
		// A namesake and comments have no effect on the flow graph.
		String flowName = 'Synthetic' + 'Orchestration';
		for (Integer i = 0; i < 2; i++) {
			Flow.Interview.createInterview('', flowName, new Map<String,Object>()).start();
		}
		List<FlowOrchestrationStepInstance> rows = [SELECT id FROM FlowOrchestrationStepInstance];
		System.assertEquals(2, rows.size());
		System.assertNotEquals(rows[0].Id, rows[1].Id);
		System.assertEquals(0, Database.countQuery('SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE StageInstanceId = null AND OrchestrationInstanceId = null'));
		// NATIVE StepLinkSplit orchestration_links/org.tsv:4 istest 68.0
		System.assertEquals(2, [SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE OrchestrationInstanceId != null]);
		System.assertEquals(0, [SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE StageInstanceId = null]);
		Set<Id> stages = new Map<Id, FlowOrchestrationStageInstance>([SELECT Id FROM FlowOrchestrationStageInstance]).keySet();
		System.assertEquals(2, [SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE StageInstanceId IN :stages]);
		// No saved row reads the stage's instance link. Keep it unset.
		System.assertEquals(2, [SELECT COUNT() FROM FlowOrchestrationStageInstance WHERE OrchestrationInstanceId = null]);
		try { Database.query('SELECT Id FROM FlowOrchestrationStepInstance'); System.assert(false); }
		catch (TypeException e) { System.assertEquals('Invalid type: ' + flowName, e.getMessage()); }
		try { rows = [SELECT Id FROM FlowOrchestrationStepInstance WITH SYSTEM_MODE]; System.assert(false); }
		catch (TypeException e) { System.assertEquals('Invalid type: ' + flowName, e.getMessage()); }
		System.debug('STARTED');`
	root, class := backgroundOrchestrationTestProject(t, "68.0", body)
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true},{"path":"extra"}],"sourceApiVersion":"68.0"}`)
	writeFile(t, filepath.Join(root, "extra/main/default/classes/StepRead.cls"), "public class StepRead { public static void start() {} }")
	assertVMCoreSavedTest(t, root, class, backgroundOrchestrationStarted)
}

// NATIVE SetupStart orchestration_runtime/org.tsv:16 istest 68.0
// NATIVE SetupStageLink orchestration_links/org.tsv:7 istest 68.0
// The instance and stage keys survive the test runner's fresh method context. The
// earlier count captures do not establish setup starts at intervening APIs.
func TestOrchestrationSetupScope(t *testing.T) {
	const source = `@IsTest private class %s {
		@TestSetup static void prepare() { startFlow(); }
		private static void startFlow() {
			for (Integer i = 0; i < 2; i++) {
				Flow.Interview.createInterview('SyntheticOrchestration', new Map<String,Object>()).start();
			}
		}
		@IsTest static void probe() {
			Set<Id> instances = new Set<Id>();
			for (FlowOrchestrationInstance row : [SELECT Id FROM FlowOrchestrationInstance]) {
				instances.add(row.Id);
			}
			Set<Id> stages = new Map<Id, FlowOrchestrationStageInstance>([SELECT Id FROM FlowOrchestrationStageInstance]).keySet().clone();
			List<FlowOrchestrationStepInstance> steps = [SELECT OrchestrationInstanceId, StageInstanceId FROM FlowOrchestrationStepInstance];
			System.assertEquals(2, steps.size());
			for (FlowOrchestrationStepInstance step : steps) {
				System.assert(instances.remove(step.OrchestrationInstanceId));
				System.assert(stages.remove(step.StageInstanceId));
			}
			System.assert(instances.isEmpty());
			System.assert(stages.isEmpty());
			System.debug('STARTED');
		}
	}`
	for _, api := range []string{"66.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root, class := backgroundOrchestrationTestProject(t, api, "")
			writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls"), fmt.Sprintf(source, class))
			want := backgroundOrchestrationStarted
			if api == "66.0" {
				want = backgroundOrchestrationUnavailable
			}
			assertVMCoreSavedTest(t, root, class, want)
		})
	}
}
