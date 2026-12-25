package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

// tryFlowCase is one try statement. Its body runs as a method of a class that a
// test calls and, unless named says otherwise, as anonymous Apex. want is what
// the body left in TryFlow.trail, with the exception that came out of it.
// {fail} is the line of the throw statement in TryFlow.fail and {here} the line
// marked in the body.
type tryFlowCase struct {
	name  string
	body  string
	want  string
	named bool // a method only: the body returns or reads frames of the class
}

// The captured rows are in TestFinallyAfterFailedCatchNativeConformance. These
// run the same rule on more routes, with lines, frames and records.
var failingCatchCases = []tryFlowCase{
	{name: "calledMethod", want: "catch;finally;TryFlow.FlowException/second/{fail}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			TryFlow.fail('second');
		} finally {
			TryFlow.trail += 'finally;';
		}`},
	{name: "systemException", want: "catch;finally;System.MathException/Divide by 0/{here}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			Integer zero = 0;
			Integer one = 1 / zero; /*here*/
		} finally {
			TryFlow.trail += 'finally;';
		}`},
	{name: "constructorFails", want: "catch;finally;TryFlow.FlowException/constructor/{fail}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			Object made = new TryFlow.Refusing();
		} finally {
			TryFlow.trail += 'finally;';
		}`},
	{name: "getterFails", want: "catch;finally;TryFlow.FlowException/getter/{fail}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			String text = new TryFlow.Holder().refused;
		} finally {
			TryFlow.trail += 'finally;';
		}`},
	{name: "staticInitializerFails", want: "catch;finally;TryFlow.FlowException/static/{fail}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			String text = TryFlowStatic.text;
		} finally {
			TryFlow.trail += 'finally;';
		}`},
	{name: "queryFails", want: "catch;finally;System.QueryException/List has no rows for assignment to SObject/{here}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			Account none = [SELECT Id FROM Account WHERE Name = 'nobody']; /*here*/
		} finally {
			TryFlow.trail += 'finally;';
		}`},
	{name: "triggerFails", want: "catch;finally;System.DmlException/Insert failed. First exception on row 0; first error: CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY, TryFlowContact: execution of BeforeInsert/{here}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			insert new Contact(LastName = 'refused'); /*here*/
		} finally {
			TryFlow.trail += 'finally;';
		}`},
	{name: "severalClauses", want: "second clause;finally;TryFlow.FlowException/second/{fail}", body: `
		try {
			TryFlow.fail('first');
		} catch (QueryException e) {
			TryFlow.trail += 'first clause;';
		} catch (TryFlow.FlowException e) {
			TryFlow.trail += 'second clause;';
			TryFlow.fail('second');
		} catch (Exception e) {
			TryFlow.trail += 'third clause;';
		} finally {
			TryFlow.trail += 'finally;';
		}`},
	{name: "nestedInTryBody", want: "inner finally;outer catch second;outer finally;", body: `
		try {
			try {
				TryFlow.fail('first');
			} catch (Exception e) {
				TryFlow.fail('second');
			} finally {
				TryFlow.trail += 'inner finally;';
			}
		} catch (Exception e) {
			TryFlow.trail += 'outer catch ' + e.getMessage() + ';';
		} finally {
			TryFlow.trail += 'outer finally;';
		}`},
	{name: "nestedInCatchBody", want: "inner finally;outer finally;TryFlow.FlowException/third/{fail}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			try {
				TryFlow.fail('second');
			} catch (Exception nested) {
				TryFlow.fail('third');
			} finally {
				TryFlow.trail += 'inner finally;';
			}
		} finally {
			TryFlow.trail += 'outer finally;';
		}`},
	{name: "sameExceptionThrownAgain", want: "finally;first true", body: `
		try {
			try {
				TryFlow.fail('first');
			} catch (Exception e) {
				TryFlow.kept = e;
				TryFlow.again(e);
			} finally {
				TryFlow.trail += 'finally;';
			}
		} catch (Exception e) {
			TryFlow.trail += e.getMessage() + ' ' + (e === TryFlow.kept);
		}`},
	{name: "returnInFinally", named: true, want: "catch;finally;", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			TryFlow.fail('second');
		} finally {
			TryFlow.trail += 'finally;';
			return;
		}`},
	{name: "breakInFinally", want: "catch;finally;after;", body: `
		for (Integer i = 0; i < 2; i++) {
			try {
				TryFlow.fail('first');
			} catch (Exception e) {
				TryFlow.trail += 'catch;';
				TryFlow.fail('second');
			} finally {
				TryFlow.trail += 'finally;';
				break;
			}
		}
		TryFlow.trail += 'after;';`},
	{name: "continueInFinally", want: "catch;finally;catch;finally;after;", body: `
		for (Integer i = 0; i < 2; i++) {
			try {
				TryFlow.fail('first');
			} catch (Exception e) {
				TryFlow.trail += 'catch;';
				TryFlow.fail('second');
			} finally {
				TryFlow.trail += 'finally;';
				continue;
			}
		}
		TryFlow.trail += 'after;';`},
	{name: "continueInCatchThenFailure", want: "0;1;outer;after;", body: `
		for (Integer i = 0; i < 3; i++) {
			try {
				try {
					TryFlow.fail('first');
				} catch (Exception e) {
					if (i == 0) {
						continue;
					}
					TryFlow.fail('second');
				} finally {
					TryFlow.trail += i + ';';
				}
			} catch (Exception e) {
				TryFlow.trail += 'outer;';
				break;
			}
		}
		TryFlow.trail += 'after;';`},
	{name: "throwInFinally", want: "catch;finally;TryFlow.FlowException/third/{here}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			TryFlow.fail('second');
		} finally {
			TryFlow.trail += 'finally;';
			throw new TryFlow.FlowException('third'); /*here*/
		}`},
	{name: "calledMethodFailsInFinally", want: "catch;finally;TryFlow.FlowException/third/{fail}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			TryFlow.fail('second');
		} finally {
			TryFlow.trail += 'finally;';
			TryFlow.fail('third');
		}`},
	{name: "staticAndRecordOfFinallyStay", want: "counter 1, accounts 1, contacts 0", body: `
		try {
			try {
				TryFlow.fail('first');
			} catch (Exception e) {
				insert new Contact(LastName = 'refused');
			} finally {
				TryFlow.counter++;
				insert new Account(Name = 'kept');
			}
		} catch (DmlException e) {
			TryFlow.trail += 'counter ' + TryFlow.counter;
		}
		TryFlow.trail += ', accounts ' + [SELECT COUNT() FROM Account WHERE Name = 'kept'];
		TryFlow.trail += ', contacts ' + [SELECT COUNT() FROM Contact WHERE LastName = 'refused'];`},
	{name: "inTriggerUncaught", want: "catch;finally;System.DmlException/Insert failed. First exception on row 0; first error: CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY, TryFlowContact: execution of BeforeInsert/{here}", body: `
		insert new Contact(LastName = 'uncaught'); /*here*/`},
	{name: "inTriggerCaught", want: "written in finally", body: `
		insert new Contact(LastName = 'caught');
		TryFlow.trail += [SELECT Description FROM Contact WHERE LastName = 'caught'].Description;`},
	{name: "stackTraceOfCall", named: true, want: "finally;Class.TryFlow.fail: line {fail}, column 1|Class.TryFlow.stackTraceOfCall: line {here}, column 1", body: `
		try {
			try {
				TryFlow.fail('first');
			} catch (Exception e) {
				TryFlow.fail('second'); /*here*/
			} finally {
				TryFlow.trail += 'finally;';
			}
		} catch (Exception e) {
			List<String> frames = e.getStackTraceString().split('\n');
			TryFlow.trail += frames[0] + '|' + frames[1];
		}`},
	{name: "stackTraceOfSystemException", named: true, want: "finally;Class.TryFlow.stackTraceOfSystemException: line {here}, column 1", body: `
		try {
			try {
				TryFlow.fail('first');
			} catch (Exception e) {
				Integer zero = 0;
				Integer one = 1 / zero; /*here*/
			} finally {
				TryFlow.trail += 'finally;';
			}
		} catch (Exception e) {
			TryFlow.trail += e.getStackTraceString().split('\n')[0];
		}`},
}

// Ways to leave a try statement whose answers were right before and stay.
var otherTryCases = []tryFlowCase{
	{name: "returnInCatch", named: true, want: "catch;finally;", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			return;
		} finally {
			TryFlow.trail += 'finally;';
		}`},
	{name: "breakInCatch", want: "catch;finally;after;", body: `
		for (Integer i = 0; i < 2; i++) {
			try {
				TryFlow.fail('first');
			} catch (Exception e) {
				TryFlow.trail += 'catch;';
				break;
			} finally {
				TryFlow.trail += 'finally;';
			}
		}
		TryFlow.trail += 'after;';`},
	{name: "continueInCatch", want: "catch;finally;catch;finally;after;", body: `
		for (Integer i = 0; i < 2; i++) {
			try {
				TryFlow.fail('first');
			} catch (Exception e) {
				TryFlow.trail += 'catch;';
				continue;
			} finally {
				TryFlow.trail += 'finally;';
			}
		}
		TryFlow.trail += 'after;';`},
	{name: "throwInCatch", want: "catch;finally;TryFlow.FlowException/second/{here}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			throw new TryFlow.FlowException('second'); /*here*/
		} finally {
			TryFlow.trail += 'finally;';
		}`},
	{name: "throwInCatchReturnInFinally", named: true, want: "finally;", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			throw new TryFlow.FlowException('second');
		} finally {
			TryFlow.trail += 'finally;';
			return;
		}`},
	{name: "throwInCatchBreakInFinally", want: "finally;after;", body: `
		for (Integer i = 0; i < 2; i++) {
			try {
				TryFlow.fail('first');
			} catch (Exception e) {
				throw new TryFlow.FlowException('second');
			} finally {
				TryFlow.trail += 'finally;';
				break;
			}
		}
		TryFlow.trail += 'after;';`},
	{name: "throwInCatchContinueInFinally", want: "finally;finally;after;", body: `
		for (Integer i = 0; i < 2; i++) {
			try {
				TryFlow.fail('first');
			} catch (Exception e) {
				throw new TryFlow.FlowException('second');
			} finally {
				TryFlow.trail += 'finally;';
				continue;
			}
		}
		TryFlow.trail += 'after;';`},
	{name: "throwInCatchAndInFinally", want: "TryFlow.FlowException/third/{here}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			throw new TryFlow.FlowException('second');
		} finally {
			throw new TryFlow.FlowException('third'); /*here*/
		}`},
	{name: "breakInFinallyAfterCatch", want: "catch;finally;after;", body: `
		for (Integer i = 0; i < 2; i++) {
			try {
				TryFlow.fail('first');
			} catch (Exception e) {
				TryFlow.trail += 'catch;';
			} finally {
				TryFlow.trail += 'finally;';
				break;
			}
		}
		TryFlow.trail += 'after;';`},
	{name: "tryWithoutCatch", want: "finally;TryFlow.FlowException/first/{fail}", body: `
		try {
			TryFlow.fail('first');
		} finally {
			TryFlow.trail += 'finally;';
		}`},
	{name: "clauseOfAnotherType", want: "finally;TryFlow.FlowException/first/{fail}", body: `
		try {
			TryFlow.fail('first');
		} catch (QueryException e) {
			TryFlow.trail += 'catch;';
		} finally {
			TryFlow.trail += 'finally;';
		}`},
	{name: "catchWithoutFinally", want: "catch;TryFlow.FlowException/second/{fail}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			TryFlow.fail('second');
		}`},
	{name: "catchWithoutFinallySystemException", want: "catch;System.MathException/Divide by 0/{here}", body: `
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			Integer zero = 0;
			Integer one = 1 / zero; /*here*/
		}`},
}

const tryFlowHead = `public with sharing class TryFlow {
	public class FlowException extends Exception {}
	public class Refusing {
		public Refusing() {
			TryFlow.fail('constructor');
		}
	}
	public class Holder {
		public String refused {
			get {
				TryFlow.fail('getter');
				return '';
			}
		}
	}
	public static String trail = '';
	public static Integer counter = 0;
	public static Exception kept;
	public static void fail(String text) {
		throw new FlowException(text); /*fail*/
	}
	public static void again(Exception e) {
		throw e;
	}
	public static String refuse(String text) {
		fail(text);
		return text;
	}
	public static String told(Exception e) {
		return e.getTypeName() + '/' + e.getMessage().split('\n')[0] + '/' + e.getLineNumber();
	}
	public static void job(String name) {
		try {
			try {
				fail('first');
			} catch (Exception e) {
				fail('second');
			} finally {
				insert new Account(Name = name + ' finally');
			}
		} catch (Exception e) {
			insert new Account(Name = name + ' ' + e.getMessage());
		}
	}
`

const tryFlowTrigger = `trigger TryFlowContact on Contact (before insert) {
	Contact added = Trigger.new[0];
	if (added.LastName == 'refused') {
		TryFlow.fail('trigger');
	}
	if (added.LastName == 'uncaught') {
		try {
			TryFlow.fail('first');
		} catch (Exception e) {
			TryFlow.trail += 'catch;';
			TryFlow.fail('second');
		} finally {
			TryFlow.trail += 'finally;';
		}
	}
	if (added.LastName == 'caught') {
		try {
			try {
				TryFlow.fail('first');
			} catch (Exception e) {
				TryFlow.fail('second');
			} finally {
				added.Description = 'written in finally';
			}
		} catch (Exception e) {
			added.Title = e.getMessage();
		}
	}
}`

// tryFlowProject writes a project with one method per case in TryFlow, one test
// per method in TryFlowTest, and the given classes. It returns the source of
// TryFlow.
func tryFlowProject(t *testing.T, api string, cases []tryFlowCase, classes map[string]string) (root, source string) {
	t.Helper()
	root = t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	var flow, tests strings.Builder
	flow.WriteString(tryFlowHead)
	tests.WriteString("@IsTest private class TryFlowTest {\n")
	for _, c := range cases {
		fmt.Fprintf(&flow, "\tpublic static void %s() {%s\n\t}\n", c.name, c.body)
		fmt.Fprintf(&tests, "\t@IsTest static void %s() { try { TryFlow.%s(); } catch (Exception e) { TryFlow.trail += TryFlow.told(e); } System.debug(TryFlow.trail); }\n", c.name, c.name)
	}
	flow.WriteString("}\n")
	tests.WriteString("}\n")
	files := map[string]string{
		"TryFlow":       flow.String(),
		"TryFlowStatic": "public class TryFlowStatic { public static String text = TryFlow.refuse('static'); }",
	}
	if len(cases) != 0 {
		files["TryFlowTest"] = tests.String()
	}
	for name, class := range classes {
		files[name] = class
	}
	base := filepath.Join(root, "force-app/main/default")
	for name, class := range files {
		writeFile(t, filepath.Join(base, "classes", name+".cls"), class)
		writeFile(t, filepath.Join(base, "classes", name+".cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	}
	writeFile(t, filepath.Join(base, "triggers/TryFlowContact.trigger"), tryFlowTrigger)
	writeFile(t, filepath.Join(base, "triggers/TryFlowContact.trigger-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexTrigger>`)
	return root, files["TryFlow"]
}

// lineAfter returns the line of the first mark behind start in source.
func lineAfter(t *testing.T, source, start, mark string) string {
	t.Helper()
	from := strings.Index(source, start)
	if from < 0 {
		t.Fatalf("no %q in the source", start)
	}
	at := strings.Index(source[from:], mark)
	if at < 0 {
		t.Fatalf("no %q behind %q", mark, start)
	}
	return strconv.Itoa(1 + strings.Count(source[:from+at], "\n"))
}

func (c tryFlowCase) wantIn(t *testing.T, flow, container, start string) string {
	t.Helper()
	want := strings.ReplaceAll(c.want, "{fail}", lineAfter(t, flow, "void fail(", "/*fail*/"))
	if strings.Contains(want, "{here}") {
		want = strings.ReplaceAll(want, "{here}", lineAfter(t, container, start, "/*here*/"))
	}
	return want
}

var tryFlowAPIs = []string{"50.0", "62.0", "67.0", "68.0"}

func runTryFlowCases(t *testing.T, cases []tryFlowCase) {
	for _, api := range tryFlowAPIs {
		root, flow := tryFlowProject(t, api, cases, nil)
		index := loadTestIndex(t, root)
		for _, coverage := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/istest/coverage=%t", api, coverage), func(t *testing.T) {
				said := map[string]string{}
				run := Run(index, Options{NoDiskCache: true, Parallelism: 1, CodeCoverage: coverage, debugSink: func(_, method string, lines []string) {
					said[method] = strings.Join(lines, "\n")
				}})
				if got := run.Summary(); got.Passed != len(cases) {
					t.Errorf("summary %+v, first problem %q", got, firstRunProblem(run))
				}
				for _, c := range cases {
					if want := c.wantIn(t, flow, flow, "void "+c.name+"("); said[c.name] != want {
						t.Errorf("%s:\n got %s\nwant %s", c.name, said[c.name], want)
					}
				}
			})
		}
		t.Run(api+"/anonymous", func(t *testing.T) {
			runner := requestRunner(t, index, api)
			for _, c := range cases {
				inline := "TryFlow." + c.name + "();"
				if !c.named {
					inline = c.body
				}
				source := "try {\n" + inline + "\n} catch (Exception e) { TryFlow.trail += TryFlow.told(e); }\nSystem.debug(TryFlow.trail);"
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatalf("%s: %v", c.name, err)
				}
				result, err := runner.execute(program)
				if err != nil {
					t.Errorf("%s: %v", c.name, err)
				}
				container, start := source, "try {"
				if c.named {
					container, start = flow, "void "+c.name+"("
				}
				want := c.wantIn(t, flow, container, start)
				if got := strings.Join(result.Debug, "\n"); got != want {
					t.Errorf("%s:\n got %s\nwant %s", c.name, got, want)
				}
			}
		})
	}
}

func TestFinallyRunsAfterFailingCatch(t *testing.T) {
	runTryFlowCases(t, failingCatchCases)
}

func TestTryStatementEndsThatWereRight(t *testing.T) {
	runTryFlowCases(t, otherTryCases)
}

func TestFinallyRunsAfterFailingCatchInJobs(t *testing.T) {
	jobs := map[string]string{
		"TryFlowQueueable": `public class TryFlowQueueable implements Queueable {
	public void execute(QueueableContext context) { TryFlow.job('queueable'); }
}`,
		"TryFlowBatch": `public class TryFlowBatch implements Database.Batchable<String> {
	public Iterable<String> start(Database.BatchableContext context) { return new List<String>{ 'one' }; }
	public void execute(Database.BatchableContext context, List<String> scope) { TryFlow.job('batch'); }
	public void finish(Database.BatchableContext context) { TryFlow.job('finish'); }
}`,
		"TryFlowFuture": `public class TryFlowFuture {
	@future public static void run() { TryFlow.job('future'); }
}`,
		"TryFlowSchedulable": `public class TryFlowSchedulable implements Schedulable {
	public void execute(SchedulableContext context) { TryFlow.job('schedulable'); }
}`,
		"TryFlowJobsTest": `@IsTest private class TryFlowJobsTest {
	static void say() {
		List<String> names = new List<String>();
		for (Account a : [SELECT Name FROM Account ORDER BY Name]) { names.add(a.Name); }
		System.debug(String.join(names, ','));
	}
	@IsTest static void queueable() { Test.startTest(); System.enqueueJob(new TryFlowQueueable()); Test.stopTest(); say(); }
	@IsTest static void batch() { Test.startTest(); Database.executeBatch(new TryFlowBatch()); Test.stopTest(); say(); }
	@IsTest static void future() { Test.startTest(); TryFlowFuture.run(); Test.stopTest(); say(); }
	@IsTest static void schedulable() { Test.startTest(); System.schedule('flow', '0 0 0 1 1 ? 2099', new TryFlowSchedulable()); Test.stopTest(); say(); }
	@IsTest static void runAs() { System.runAs(new User(Id = UserInfo.getUserId())) { TryFlow.job('runAs'); } say(); }
}`,
	}
	want := map[string]string{
		"queueable":   "queueable finally,queueable second",
		"batch":       "batch finally,batch second,finish finally,finish second",
		"future":      "future finally,future second",
		"schedulable": "schedulable finally,schedulable second",
		"runAs":       "runAs finally,runAs second",
	}
	for _, api := range tryFlowAPIs {
		t.Run(api, func(t *testing.T) {
			root, _ := tryFlowProject(t, api, nil, jobs)
			said := map[string]string{}
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) {
				said[method] = strings.Join(lines, "\n")
			}})
			if got := run.Summary(); got.Passed != len(want) {
				t.Errorf("summary %+v, first problem %q", got, firstRunProblem(run))
			}
			for name, names := range want {
				if said[name] != names {
					t.Errorf("%s:\n got %s\nwant %s", name, said[name], names)
				}
			}
		})
	}
}

// tryFlowProblem is how a test method ended that nothing caught.
type tryFlowProblem struct {
	said, kind, message, stack string
}

func runTryFlowProblems(t *testing.T, api, source string) map[string]tryFlowProblem {
	t.Helper()
	root, _ := tryFlowProject(t, api, nil, map[string]string{"TryFlowEndsTest": source})
	said := map[string]string{}
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict, debugSink: func(_, method string, lines []string) {
		said[method] = strings.Join(lines, "\n")
	}})
	out := map[string]tryFlowProblem{}
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			if c.Status != testreport.StatusFail || c.Problem == nil {
				t.Errorf("%s: status %s, want a failure", c.MethodName, c.Status)
				continue
			}
			out[c.MethodName] = tryFlowProblem{said: said[c.MethodName], kind: c.Problem.Type, message: c.Problem.Message, stack: c.Problem.ApexStackTrace}
		}
	}
	return out
}

// An exception that nothing catches fails the test as it does without a finally
// block: with its own type, message, line and frames.
func TestUncaughtExceptionOfFailingCatchKeepsItsPlace(t *testing.T) {
	bodies := map[string][2]string{
		"call":   {"TryFlow.fail('second');", "Class.TryFlow.fail: line {fail}, column 1\nClass.TryFlowEndsTest.%s: line {here}, column 1"},
		"system": {"Integer one = 1 / zero;", "Class.TryFlowEndsTest.%s: line {here}, column 1"},
	}
	source := "@IsTest private class TryFlowEndsTest {\n\tstatic Integer zero = 0;\n"
	for name, body := range bodies {
		source += "\t@IsTest static void " + name + "() {\n\t\ttry {\n\t\t\tTryFlow.fail('first');\n\t\t} catch (Exception e) {\n\t\t\t" + body[0] + " /*here*/\n\t\t} finally {\n\t\t\tSystem.debug('finally');\n\t\t}\n\t}\n"
		source += "\t@IsTest static void " + name + "Plain() {\n\t\ttry {\n\t\t\tTryFlow.fail('first');\n\t\t} catch (Exception e) {\n\t\t\t" + body[0] + " /*here*/\n\t\t}\n\t}\n"
	}
	source += "}\n"
	for _, api := range tryFlowAPIs {
		t.Run(api, func(t *testing.T) {
			got := runTryFlowProblems(t, api, source)
			for name, body := range bodies {
				with, plain := got[name], got[name+"Plain"]
				if with.said != "finally" || plain.said != "" {
					t.Errorf("%s: said %q, without finally %q", name, with.said, plain.said)
				}
				if with.kind != plain.kind || with.message != plain.message {
					t.Errorf("%s: %s: %s, without finally %s: %s", name, with.kind, with.message, plain.kind, plain.message)
				}
				for method, stack := range map[string]string{name: with.stack, name + "Plain": plain.stack} {
					want := strings.ReplaceAll(fmt.Sprintf(body[1], method), "{fail}", lineAfter(t, tryFlowHead, "void fail(", "/*fail*/"))
					want = strings.ReplaceAll(want, "{here}", lineAfter(t, source, "void "+method+"(", "/*here*/"))
					if stack != want {
						t.Errorf("%s: stack\n%s\nwant\n%s", method, stack, want)
					}
				}
			}
		})
	}
}

// What Apex can not catch ends the test in the catch body, and finally does not
// run. The first two are captured. The Apex Developer Guide (Exception
// Statements, Exceptions that Can't be Caught) says it of all of them.
//
// NATIVE FinLimitT testdata/conformance/finally_after_failed_catch/org.tsv istest 50.0, 62.0, 67.0, 68.0
func TestFinallyAfterUncatchableFailureInCatchStays(t *testing.T) {
	bodies := map[string]string{
		"limit":              "for (Integer i = 0; i < 101; i++) { Integer n = [SELECT COUNT() FROM Account]; }",
		"assertion":          "System.assert(false, 'stop');",
		"malformedEscape":    "String.fromCharArray(new List<Integer>{92,117,48,48,90,90}).getChars();",
		"assertionException": "TryFlow.again(new AssertException());",
	}
	want := map[string]string{
		"limit":              "System.LimitException: Too many SOQL queries: 101",
		"assertion":          "Assertion Failed: stop",
		"malformedEscape":    "Salesforce System Error",
		"assertionException": "AssertException",
	}
	names := make([]string, 0, len(bodies))
	for name := range bodies {
		names = append(names, name)
	}
	sort.Strings(names)
	source := "@IsTest private class TryFlowEndsTest {\n"
	for _, name := range names {
		source += "\t@IsTest static void " + name + "() {\n\t\ttry {\n\t\t\tTryFlow.fail('first');\n\t\t} catch (Exception e) {\n\t\t\tSystem.debug('catch');\n\t\t\t" + bodies[name] + "\n\t\t} finally {\n\t\t\tSystem.debug('finally');\n\t\t}\n\t}\n"
	}
	source += "}\n"
	for _, api := range tryFlowAPIs {
		t.Run(api, func(t *testing.T) {
			got := runTryFlowProblems(t, api, source)
			for _, name := range names {
				problem := got[name]
				if problem.said != "catch" {
					t.Errorf("%s: said %q, want the catch body only", name, problem.said)
				}
				if text := problem.kind + ": " + problem.message; !strings.Contains(text, want[name]) {
					t.Errorf("%s: %s, want %s", name, text, want[name])
				}
			}
		})
	}
}

// The lines of a finally block that ran after a failing catch body are covered.
func TestCoverageOfFinallyAfterFailingCatch(t *testing.T) {
	cases := failingCatchCases[:1]
	root, flow := tryFlowProject(t, "67.0", cases, nil)
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, CodeCoverage: true})
	line, err := strconv.Atoi(lineAfter(t, flow, "void "+cases[0].name+"(", "TryFlow.trail += 'finally;'"))
	if err != nil {
		t.Fatal(err)
	}
	for _, component := range run.Coverage.Components {
		if component.Name == "TryFlow" {
			if !slices.Contains(component.CoveredLines, line) {
				t.Errorf("line %d is not covered: %v", line, component.CoveredLines)
			}
			return
		}
	}
	t.Fatal("no coverage of TryFlow")
}

// A return value is fixed before the finally block runs, but a collection is a
// reference: what the block does to it is in the returned one too. A new value
// for the variable is not.
//
// NATIVE FinT.returns testdata/conformance/finally_after_failed_catch/org.tsv istest 50.0, 62.0, 67.0, 68.0
func TestReturnedCollectionChangedInFinally(t *testing.T) {
	forms := []struct{ name, returns, body, want string }{
		{"listOfTry", "List<String>", "List<String> all = new List<String>{ 'a' }; try { return all; } finally { all.add('b'); }", "(a, b)"},
		{"listOfCatch", "List<String>", "List<String> all = new List<String>{ 'a' }; try { fail(); } catch (Exception e) { return all; } finally { all.add('b'); } return null;", "(a, b)"},
		{"listChangedByMethod", "List<String>", "List<String> all = new List<String>{ 'a' }; try { return all; } finally { grow(all); }", "(a, b)"},
		{"staticList", "List<String>", "kept = new List<String>{ 'a' }; try { return kept; } finally { kept.add('b'); }", "(a, b)"},
		{"listOfList", "List<List<String>>", "List<List<String>> all = new List<List<String>>{ new List<String>{ 'a' } }; try { return all; } finally { all[0].add('b'); }", "((a, b))"},
		{"listCleared", "List<String>", "List<String> all = new List<String>{ 'a' }; try { return all; } finally { all.clear(); }", "()"},
		{"set", "Set<String>", "Set<String> all = new Set<String>{ 'a' }; try { return all; } finally { all.add('b'); }", "{a, b}"},
		{"map", "Map<String, String>", "Map<String, String> all = new Map<String, String>{ 'a' => 'b' }; try { return all; } finally { all.put('c', 'd'); }", "{a=b, c=d}"},
		{"variable", "List<String>", "List<String> all = new List<String>{ 'a' }; try { return all; } finally { all = new List<String>{ 'b' }; }", "(a)"},
		{"text", "String", "String all = 'a'; try { return all; } finally { all = 'b'; }", "a"},
		{"element", "String", "List<String> all = new List<String>{ 'a' }; try { return all[0]; } finally { all[0] = 'b'; }", "a"},
	}
	class := "public class Returned {\n\tstatic List<String> kept;\n\tstatic void fail() { throw new IllegalArgumentException('first'); }\n\tstatic void grow(List<String> all) { all.add('b'); }\n"
	test := "@IsTest private class ReturnedTest {\n"
	for _, form := range forms {
		class += "\tpublic static " + form.returns + " " + form.name + "() { " + form.body + " }\n"
		test += "\t@IsTest static void " + form.name + "() { System.debug(String.valueOf(Returned." + form.name + "())); }\n"
	}
	for _, api := range tryFlowAPIs {
		t.Run(api, func(t *testing.T) {
			root, _ := tryFlowProject(t, api, nil, map[string]string{"Returned": class + "}\n", "ReturnedTest": test + "}\n"})
			said := map[string]string{}
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) {
				said[method] = strings.Join(lines, "\n")
			}})
			if got := run.Summary(); got.Passed != len(forms) {
				t.Errorf("summary %+v, first problem %q", got, firstRunProblem(run))
			}
			for _, form := range forms {
				if said[form.name] != form.want {
					t.Errorf("%s: got %s, want %s", form.name, said[form.name], form.want)
				}
			}
		})
	}
}
