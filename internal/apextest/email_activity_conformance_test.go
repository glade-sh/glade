package apextest

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

// The same owned source runs anonymously, through the project runner, and as a
// named method on a direct VM. Native named assertion failures carry JSON.
func TestEmailActivityNativeConformance(t *testing.T) {
	runEmailActivityNativeConformance(t, "email_activity", "EmailActivityProbe", "EmailActivityTest", 15, "50.0 51.0 52.0 53.0 54.0 55.0 56.0 57.0 58.0 59.0 60.0 61.0 62.0 63.0 64.0 65.0 66.0 67.0 68.0")
}

// Custom WhatId overloads and Flow direct/trigger-subflow twins share the native
// anonymous and named matrix in email_activity_routes/org.tsv.
func TestEmailActivityCustomWhatAndFlowRouteNativeConformance(t *testing.T) {
	runEmailActivityNativeConformance(t, "email_activity_routes", "EmailActivityRoutesProbe", "EmailActivityRoutesTest", 18, "50.0 51.0 52.0 53.0 54.0 55.0 56.0 57.0 58.0 59.0 60.0 61.0 62.0 63.0 64.0 65.0 66.0 67.0 68.0")
}

func runEmailActivityNativeConformance(t *testing.T, fixture, probeClass, testClass string, wantMethods int, captureAPIs string) {
	dir := filepath.Join("testdata/conformance", fixture)
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	apis := strings.Fields(captureAPIs)
	if len(rows) != len(apis)*wantMethods*2+1 || strings.Join(rows[0], ",") != "source_api,route,method,observation" {
		t.Fatal("incomplete native email activity matrix")
	}
	capture, err := os.ReadFile(filepath.Join(dir, "RUN-FACTS.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(capture), "native_complete=true\n") {
		t.Fatal("incomplete native capture")
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			project := filepath.Join(dir, "project")
			err := filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				body = []byte(strings.ReplaceAll(string(body), "62.0", api))
				rel, err := filepath.Rel(project, path)
				if err != nil {
					return err
				}
				if !strings.Contains(string(capture), fmt.Sprintf("source_sha256:%s=%x\n", filepath.ToSlash(rel), sha256.Sum256(body))) {
					t.Fatalf("native source changed: %s", rel)
				}
				writeFile(t, filepath.Join(root, rel), string(body))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native deployed; local diagnostics=%v %v", index.Diagnostics, analysis.Diagnostics)
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
			if err != nil {
				t.Fatal(err)
			}
			request := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			named := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			parallel := Run(index, Options{SelectedClasses: []string{testClass}, NoDiskCache: true, Parallelism: 2})
			parallelCases := map[string]testreport.Case{}
			for _, suite := range parallel.Suites {
				for _, test := range suite.Cases {
					parallelCases[test.MethodName] = test
				}
			}
			if len(parallelCases) != wantMethods {
				t.Fatalf("parallel route count=%d", len(parallelCases))
			}
			seen := map[string]bool{}
			for _, row := range rows[1:] {
				if len(row) != 4 {
					t.Fatal("invalid native row")
				}
				if row[0] != api {
					continue
				}
				route, method := row[1], row[2]
				key := route + "/" + method
				if seen[key] || (route != "anonymous" && route != "isTest") {
					t.Fatal("invalid native route")
				}
				seen[key] = true
				executions := []string{route}
				if route == "isTest" {
					executions = []string{"projectRunner", "cachedRunner", "parallelRunner", "namedVM"}
				}
				for _, execution := range executions {
					t.Run(execution+"/"+method, func(t *testing.T) {
						marker := "OBSERVED|" + method + "|"
						message := ""
						switch execution {
						case "anonymous":
							source := "Savepoint point=Database.setSavepoint();System.debug('" + marker + "'+JSON.serialize(" + probeClass + ".observe('" + method + "')));Database.rollback(point);"
							if analysis := sema.AnalyzeAnonymous(index, source, api); analysis.HasErrors() {
								t.Fatal(analysis.Diagnostics)
							}
							program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
							if err != nil {
								t.Fatal(err)
							}
							result, err := request.execute(program)
							if err != nil {
								t.Fatal(err)
							}
							for _, line := range result.Debug {
								if strings.HasPrefix(line, marker) {
									if message != "" {
										t.Fatal("duplicate observation")
									}
									message = line
								}
							}
						case "projectRunner", "cachedRunner", "parallelRunner":
							options := Options{SelectedClasses: []string{testClass}, SelectedMethod: method, NoDiskCache: execution != "cachedRunner", Parallelism: 1}

							if execution == "cachedRunner" {
								Run(index, options)
							}
							run := testreport.Run{}
							if execution == "parallelRunner" {
								run.Suites = []testreport.Suite{{Cases: []testreport.Case{parallelCases[method]}}}
							} else {
								run = Run(index, options)
							}
							if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
								t.Fatalf("observation discovery: %+v", run.Summary())
							}
							result := run.Suites[0].Cases[0]
							if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
								t.Fatalf("missing native observation transport: %+v", result.Problem)
							}
							message = result.Problem.Message
						case "namedVM":
							cases := Discover(index, Options{SelectedClasses: []string{testClass}, SelectedMethod: method})
							if len(cases) != 1 {
								t.Fatal("missing direct observer")
							}
							methods, methodErrors := compileTestMethods(cases)
							programs, programErrors := compileTestInvokePrograms(cases)
							key := testCaseKey(cases[0])
							if methodErrors[key] != nil || programErrors[key] != nil {
								t.Fatalf("compile: %v %v", methodErrors[key], programErrors[key])
							}
							machine := named.newMachine()
							machine.EnableTestContext()
							if err := machine.RegisterMethod(methods[key]); err != nil {
								t.Fatal(err)
							}
							_, err := machine.ExecuteInClass(programs[key], cases[0].ClassName)
							var issue *vm.RuntimeError
							if !errors.As(err, &issue) || issue.Type != "System.AssertException" {
								t.Fatalf("missing direct observation: %v", err)
							}
							message = issue.ExceptionMessage()
						}
						_, payload, found := strings.Cut(message, marker)
						var got, want map[string]any
						if !found || json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal([]byte(row[3]), &want) != nil {
							t.Fatalf("invalid observation: %s", message)
						}
						if !reflect.DeepEqual(got, want) {
							t.Fatalf("native=%s; Glade=%s", row[3], payload)
						}
					})
				}
			}
			if len(seen) != wantMethods*2 {
				t.Fatalf("native route count=%d", len(seen))
			}
		})
	}
}

func TestLoggedFlowEmailAtSavedAPIVersions(t *testing.T) {
	replaySavedObservationMessages(t, "email_activity_routes", "logged-task.tsv", "EmailActivityRoutesTest", 38)
}

// An undeleted message gets back the Task its delete recycled.
func TestUndeleteLoggedEmailRestoresOnlyItsCascade(t *testing.T) {
	index := loadTestIndex(t, "testdata/conformance/flow_email_log_activity/project")
	org := orgFromIndex(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	_, err := runAnonymousObservation(t, runner, index, `FlowEmailLogProbe.observe();
        List<EmailMessage> messages = [SELECT Id, ActivityId FROM EmailMessage ORDER BY Id];
        System.assertEquals(2, messages.size());
        Id linked = messages[0].ActivityId;
        Id independent = messages[1].ActivityId;
        delete [SELECT Id FROM Task WHERE Id = :independent];
        delete messages;
        undelete messages;
        System.assertEquals(1, [SELECT COUNT() FROM EmailMessage WHERE ActivityId = :linked]);
        System.assertEquals(1, [SELECT COUNT() FROM Task WHERE Id = :linked]);
        System.assertEquals(1, [SELECT COUNT() FROM Task WHERE Id = :independent AND IsDeleted = true ALL ROWS]);`, "67.0")
	if err != nil {
		t.Fatal(err)
	}
}

func TestLoggedFlowEmailTriggerNativeConformance(t *testing.T) {
	inBothTiers(t, checkLoggedFlowEmailTriggerNativeConformance)
}

func checkLoggedFlowEmailTriggerNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/email_activity_routes/rejection"
	rows := readReleaseGateTSV(t, dir+"/org.tsv", "api,method,observation_json")
	if len(rows) != 19*8 {
		t.Fatalf("expected 152 versioned native observations, got %d", len(rows))
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			want := make(map[string]int)
			for i, row := range rows {
				if row[0] == api {
					if _, ok := want[row[1]]; ok {
						t.Fatalf("duplicate native method %s at %s", row[1], api)
					}
					want[row[1]] = i
				}
			}
			if len(want) != 8 {
				t.Fatalf("expected eight native methods at %s, got %d", api, len(want))
			}
			root := loggedFlowEmailTriggerProject(t, dir, api)
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"U0083RejectionTest"}, ToolingAPIVersion: api, Parallelism: 1, NoDiskCache: true})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != len(want) {
				t.Fatalf("expected eight saved methods: %+v", run.Summary())
			}
			for _, result := range run.Suites[0].Cases {
				i, ok := want[result.MethodName]
				if !ok {
					t.Fatalf("unexpected saved method %s", result.MethodName)
				}
				delete(want, result.MethodName)
				t.Run(result.MethodName, func(t *testing.T) {
					t.Logf("NATIVE %s %s/org.tsv:%d isTest %s", result.MethodName, dir, i+2, api)
					if result.Status != testreport.StatusFail || result.Problem == nil || result.Problem.Type != "System.AssertException" {
						t.Fatalf("expected the native assertion transport: %s %+v", result.Status, result.Problem)
					}
					payload, found := strings.CutPrefix(result.Problem.ResultMessage(), "Assertion Failed: U0083|")
					var observed, native map[string]any
					if !found || json.Unmarshal([]byte(payload), &observed) != nil || json.Unmarshal([]byte(rows[i][2]), &native) != nil {
						t.Fatalf("invalid observation: native=%s Glade=%q", rows[i][2], result.Problem.ResultMessage())
					}
					if !reflect.DeepEqual(observed, native) {
						t.Errorf("native=%s\nGlade=%s", rows[i][2], payload)
					}
				})
			}
		})
	}
}

// The two Flows keep their captured API 62.0. All saved Apex, including the
// subscriber triggers, uses the source version of the native row.
func loggedFlowEmailTriggerProject(t *testing.T, dir, api string) string {
	t.Helper()
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	if err := os.CopyFS(base, os.DirFS(filepath.Join(dir, "metadata"))); err != nil {
		t.Fatal(err)
	}
	const child = "ActivityEmailTrue.flow-meta.xml"
	writeFile(t, filepath.Join(base, "flows", child), readTestFile(t, filepath.Join(dir, "../project/force-app/main/default/flows", child)))
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		var folder, kind string
		switch filepath.Ext(entry.Name()) {
		case ".cls":
			folder, kind = "classes", "ApexClass"
		case ".trigger":
			folder, kind = "triggers", "ApexTrigger"
		default:
			continue
		}
		path := filepath.Join(base, folder, entry.Name())
		writeFile(t, path, readTestFile(t, filepath.Join(dir, entry.Name())))
		writeFile(t, path+"-meta.xml", fmt.Sprintf("<%s><apiVersion>%s</apiVersion><status>Active</status></%s>", kind, api, kind))
	}
	return root
}

// NATIVE email_activity_routes/rejection/org.tsv:2-153 covers addError.
// Exercise the same operations with an unhandled throw as a local control.
// Its original error must escape the send instead of becoming a row result.
func TestLoggedFlowEmailTriggerFailureBoundary(t *testing.T) {
	const dir = "testdata/conformance/email_activity_routes/rejection"
	const trigger = `trigger U0083EmailMarker on EmailMessage (after insert) {
    for (EmailMessage message : Trigger.new) {
        if (message.Subject != null && message.Subject.startsWith('U0083 send Throw ')) {
            throw new IllegalArgumentException('U0083 thrown EmailMessage');
        }
        if (message.Subject != null && message.Subject.startsWith('U0083 send Reject ')) {
            message.addError('U0083 rejected EmailMessage');
        }
    }
}
`
	const class = `@IsTest
private class U0083ThrowTest {
    @IsTest static void partialSave() {
        Account parent = new Account(Name = 'U0083 send Throw partial', Description = UserInfo.getUserEmail());
        Database.SaveResult saved = Database.insert(parent, false);
        System.assertEquals(false, saved.isSuccess());
        System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, saved.getErrors()[0].getStatusCode());
        System.assert(saved.getErrors()[0].getMessage().contains('U0083 thrown EmailMessage'), saved.getErrors()[0].getMessage());
        assertRolledBack('U0083 send Throw partial');
    }
    @IsTest static void allOrNone() {
        Account parent = new Account(Name = 'U0083 send Throw all', Description = UserInfo.getUserEmail());
        try {
            insert parent;
            System.assert(false, 'expected DmlException');
        } catch (DmlException err) {
            System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, err.getDmlType(0));
            System.assert(err.getMessage().contains('U0083 thrown EmailMessage'), err.getMessage());
        }
        assertRolledBack('U0083 send Throw all');
    }
    @IsTest static void partialUpsertNew() {
        Account parent = new Account(Name = 'U0083 send Throw upsert new', Description = UserInfo.getUserEmail());
        Database.UpsertResult saved = Database.upsert(parent, false);
        System.assertEquals(false, saved.isSuccess());
        System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, saved.getErrors()[0].getStatusCode());
        System.assert(saved.getErrors()[0].getMessage().contains('U0083 thrown EmailMessage'), saved.getErrors()[0].getMessage());
        assertRolledBack('U0083 send Throw upsert new');
    }
    @IsTest static void partialUpsertExisting() {
        Account parent = new Account(Name = 'U0083 seed upsert existing', Description = UserInfo.getUserEmail());
        insert parent;
        parent.Name = 'U0083 send Throw upsert existing';
        Database.UpsertResult saved = Database.upsert(parent, false);
        System.assertEquals(false, saved.isSuccess());
        System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, saved.getErrors()[0].getStatusCode());
        assertRolledBack('U0083 send Throw upsert existing');
        System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'U0083 seed upsert existing']);
    }
    @IsTest static void allOrNoneUpsert() {
        Account parent = new Account(Name = 'U0083 send Throw upsert all', Description = UserInfo.getUserEmail());
        try {
            upsert parent;
            System.assert(false, 'expected DmlException');
        } catch (DmlException err) {
            System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, err.getDmlType(0));
            System.assert(err.getMessage().contains('U0083 thrown EmailMessage'), err.getMessage());
        }
        assertRolledBack('U0083 send Throw upsert all');
    }
    @IsTest static void partialBulkInsert() {
        List<Account> parents = new List<Account>{
            new Account(Name = 'U0083 send Throw bulk', Description = UserInfo.getUserEmail()),
            new Account(Name = 'U0083 send Keep bulk', Description = UserInfo.getUserEmail())
        };
        List<Database.SaveResult> saved = Database.insert(parents, false);
        System.assertEquals(false, saved[0].isSuccess());
        System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, saved[0].getErrors()[0].getStatusCode());
        System.assert(saved[0].getErrors()[0].getMessage().contains('U0083 thrown EmailMessage'), saved[0].getErrors()[0].getMessage());
        assertRolledBack('U0083 send Throw bulk');
        assertSibling(saved[1].isSuccess(), saved[1].getErrors(), 'U0083 send Keep bulk');
    }
    @IsTest static void partialBulkReject() {
        List<Account> parents = new List<Account>{
            new Account(Name = 'U0083 send Keep reject', Description = UserInfo.getUserEmail()),
            new Account(Name = 'U0083 send Reject bulk', Description = UserInfo.getUserEmail())
        };
        List<Database.SaveResult> saved = Database.insert(parents, false);
        System.assertEquals(false, saved[1].isSuccess());
        System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, saved[1].getErrors()[0].getStatusCode());
        assertRolledBack('U0083 send Reject bulk');
        assertSibling(saved[0].isSuccess(), saved[0].getErrors(), 'U0083 send Keep reject');
    }
    @IsTest static void partialBulkUpdate() {
        List<Account> parents = new List<Account>{
            new Account(Name = 'U0083 seed bulk update throw', Description = UserInfo.getUserEmail()),
            new Account(Name = 'U0083 seed bulk update keep', Description = UserInfo.getUserEmail())
        };
        insert parents;
        parents[0].Name = 'U0083 send Throw bulk update';
        parents[1].Name = 'U0083 send Keep bulk update';
        List<Database.SaveResult> saved = Database.update(parents, false);
        System.assertEquals(false, saved[0].isSuccess());
        System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, saved[0].getErrors()[0].getStatusCode());
        assertRolledBack('U0083 send Throw bulk update');
        System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'U0083 seed bulk update throw']);
        assertSibling(saved[1].isSuccess(), saved[1].getErrors(), 'U0083 send Keep bulk update');
    }
    // A sibling of a failed row is retried and saved with its logged email.
    private static void assertSibling(Boolean success, List<Database.Error> errors, String name) {
        System.assertEquals(true, success, errors);
        String taskSubject = 'Email: ' + name;
        System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = :name]);
        System.assertEquals(1, [SELECT COUNT() FROM EmailMessage WHERE Subject = :name]);
        System.assertEquals(1, [SELECT COUNT() FROM Task WHERE Subject = :taskSubject]);
    }
    private static void assertRolledBack(String name) {
        String taskSubject = 'Email: ' + name;
        System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = :name]);
        System.assertEquals(0, [SELECT COUNT() FROM EmailMessage WHERE Subject = :name]);
        System.assertEquals(0, [SELECT COUNT() FROM Task WHERE Subject = :taskSubject]);
    }
}
`
	for _, api := range []string{"62.0", "67.0"} {
		for _, throwing := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/throw=%t", api, throwing), func(t *testing.T) {
				root := loggedFlowEmailTriggerProject(t, dir, api)
				base := filepath.Join(root, "force-app/main/default")
				source := trigger
				if !throwing {
					source = strings.Replace(source, "throw new IllegalArgumentException(", "message.addError(", 1)
				}
				writeFile(t, filepath.Join(base, "triggers", "U0083EmailMarker.trigger"), source)
				writeFile(t, filepath.Join(base, "classes", "U0083ThrowTest.cls"), class)
				writeFile(t, filepath.Join(base, "classes", "U0083ThrowTest.cls-meta.xml"), fmt.Sprintf("<ApexClass><apiVersion>%s</apiVersion><status>Active</status></ApexClass>", api))
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"U0083ThrowTest"}, ToolingAPIVersion: api, Parallelism: 1, NoDiskCache: true})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 8 {
					t.Fatalf("expected eight saved methods: %+v", run.Summary())
				}
				for _, result := range run.Suites[0].Cases {
					if throwing && result.MethodName != "partialBulkReject" {
						if result.Status != testreport.StatusFail || result.Problem == nil || !strings.Contains(result.Problem.Message, "U0083 thrown EmailMessage") || strings.Contains(result.Problem.Message, "CANNOT_EXECUTE_FLOW_TRIGGER") || result.Problem.Type == "System.AssertException" {
							t.Errorf("%s: expected unhandled trigger exception, got %s %+v", result.MethodName, result.Status, result.Problem)
						}
					} else if result.Status != testreport.StatusPass {
						t.Errorf("%s: %s %+v", result.MethodName, result.Status, result.Problem)
					}
				}
			})
		}
	}
}

// A governor limit hit inside the EmailMessage after-insert trigger of a logged
// Flow send is not a row failure. Salesforce documents LimitException as
// uncatchable, so the test fails with System.LimitException and its own text,
// as the same limit in a direct after-insert trigger does.
func TestLoggedFlowEmailTriggerLimitExceptionIsUncatchable(t *testing.T) {
	const dir = "testdata/conformance/email_activity_routes/rejection"
	const trigger = `trigger U0083EmailLimit on EmailMessage (after insert) {
    for (EmailMessage message : Trigger.new) {
        if (message.Subject != null && message.Subject.startsWith('U0083 send Limit ')) {
            for (Integer i = 0; i < 201; i++) {
                Integer seen = [SELECT COUNT() FROM Account];
            }
        }
    }
}
`
	const class = `@IsTest
private class U0083LimitTest {
    @IsTest static void partialSave() {
        try {
            Database.insert(new Account(Name = 'U0083 send Limit partial', Description = UserInfo.getUserEmail()), false);
        } catch (Exception err) {
            System.assert(false, 'caught ' + err.getTypeName());
        }
    }
    @IsTest static void allOrNone() {
        try {
            insert new Account(Name = 'U0083 send Limit all', Description = UserInfo.getUserEmail());
        } catch (Exception err) {
            System.assert(false, 'caught ' + err.getTypeName());
        }
    }
}
`
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := loggedFlowEmailTriggerProject(t, dir, api)
			base := filepath.Join(root, "force-app/main/default")
			writeFile(t, filepath.Join(base, "triggers", "U0083EmailLimit.trigger"), trigger)
			writeFile(t, filepath.Join(base, "triggers", "U0083EmailLimit.trigger-meta.xml"), fmt.Sprintf("<ApexTrigger><apiVersion>%s</apiVersion><status>Active</status></ApexTrigger>", api))
			writeFile(t, filepath.Join(base, "classes", "U0083LimitTest.cls"), class)
			writeFile(t, filepath.Join(base, "classes", "U0083LimitTest.cls-meta.xml"), fmt.Sprintf("<ApexClass><apiVersion>%s</apiVersion><status>Active</status></ApexClass>", api))
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"U0083LimitTest"}, ToolingAPIVersion: api, Parallelism: 1, NoDiskCache: true})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 2 {
				t.Fatalf("expected two methods: %+v", run.Summary())
			}
			for _, result := range run.Suites[0].Cases {
				if result.Status != testreport.StatusFail || result.Problem == nil {
					t.Errorf("%s: want a failed test, got %s %+v", result.MethodName, result.Status, result.Problem)
					continue
				}
				if result.Problem.Type != "System.LimitException" || result.Problem.Message != "Too many SOQL queries: 101" {
					t.Errorf("%s: got %q %q, want System.LimitException %q", result.MethodName, result.Problem.Type, result.Problem.Message, "Too many SOQL queries: 101")
				}
			}
		})
	}
}
