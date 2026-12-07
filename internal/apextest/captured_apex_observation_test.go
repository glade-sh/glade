package apextest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// The native harness reports a terminal assertion or an uncatchable platform
// diagnostic. Reproduce that route at the API recorded in each row.
func checkCapturedApexObservations(t *testing.T, dir string) {
	t.Helper()
	checkCapturedApexObservationsWithDiagnostic(t, dir, matchesCapturedCompileDiagnostic)
}

func checkCapturedApexObservationsWithDiagnostic(t *testing.T, dir string, matchesDiagnostic func(diagnostic.Diagnostic, string) bool) {
	t.Helper()
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	rows := strings.Split(strings.TrimSpace(read("org.tsv")), "\n")
	if len(rows) < 2 || rows[0] != "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue" {
		t.Fatal("missing native observations")
	}
	for index, line := range rows[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 9 {
			t.Fatalf("invalid native row: %s", line)
		}
		id, api, route, compiled, want := row[0], row[1], row[2], row[3], row[5]
		t.Run(id, func(t *testing.T) {
			t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", want, filepath.ToSlash(dir), index+2, route, api)
			shape := strings.Split(id, "_")[1]
			body := read(shape + ".apex")
			root := t.TempDir()
			projectFiles := filepath.Join(dir, "project")
			if _, err := os.Stat(projectFiles); err == nil {
				if err := os.CopyFS(root, os.DirFS(projectFiles)); err != nil {
					t.Fatal(err)
				}
			} else if !os.IsNotExist(err) {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			classes := filepath.Join(root, "force-app/main/default/classes")
			if err := os.MkdirAll(classes, 0755); err != nil {
				t.Fatal(err)
			}
			writeClass := func(name, source string) {
				path := filepath.Join(classes, name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}

			members, err := os.ReadFile(filepath.Join(dir, shape+".members.apex"))
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			var call string
			switch route {
			case "anonymous":
				call = string(members) + "\n" + body
			case "transient":
				call = "public class CapturedObservation { public void observe() { " + body + " } } new CapturedObservation().observe();"
			case "named":
				writeClass("CapturedObservation", "public class CapturedObservation { "+string(members)+"\npublic static void observe() { "+body+" } }")
				call = "CapturedObservation.observe();"
			case "nested":
				writeClass("CapturedObservation", "public class CapturedObservation { public class Nested { public void observe() { "+body+" } } }")
				call = "new CapturedObservation.Nested().observe();"
			case "istest":
				writeClass("CapturedObservation", "@IsTest private class CapturedObservation { "+string(members)+"\n @IsTest static void observe() { "+body+" } }")
			case "trigger":
				path := filepath.Join(classes, "../triggers/CapturedObservation.trigger")
				triggerBody := body
				if compiled == "true" {
					// The native trigger publishes the assertion payload on the incoming record.
					before, expression, ok := strings.Cut(strings.TrimSpace(body), "System.assert(false, 'R3G1=' + ")
					expression, hasTerminator := strings.CutSuffix(expression, ");")
					if !ok || !hasTerminator {
						t.Fatal("trigger source has no terminal reporting assertion")
					}
					triggerBody = "for (Account item : Trigger.new) { if (item.Name == 'CobaltObservation') { " + before + "item.Description = 'R3G1=' + " + expression + "; } }"
					call = "Account sample = new Account(Name='CobaltObservation'); insert sample; System.assert(false, [SELECT Description FROM Account WHERE Id=:sample.Id].Description);"
				}
				writeFile(t, path, "trigger CapturedObservation on Account (before insert) { "+triggerBody+" }")
				writeFile(t, path+"-meta.xml", "<ApexTrigger><apiVersion>"+api+"</apiVersion></ApexTrigger>")
			default:
				t.Fatalf("unsupported route %q", route)
			}
			if strings.Contains(body, "CobaltToken__c") {
				path := filepath.Join(classes, "../objects/CobaltToken__c/CobaltToken__c.object-meta.xml")
				writeFile(t, path, "<CustomObject><deploymentStatus>Deployed</deploymentStatus><label>Cobalt Token</label><nameField><label>Token Name</label><type>Text</type></nameField><pluralLabel>Cobalt Tokens</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>")
			}
			index := loadTestIndex(t, root)
			analysisIndex := index
			var registerAnonymous func(*vm.VM) error
			analysis := sema.Analyze(index)
			if route == "anonymous" || route == "transient" {
				prepared, err := PrepareAnonymousSource(call, index, api)
				if err != nil {
					if compiled == "false" && strings.Contains(err.Error(), want) {
						return
					}
					t.Fatalf("native %q; Glade prepare: %v", want, err)
				}
				t.Cleanup(prepared.Close)
				call = prepared.Body
				analysis = sema.AnalyzeAnonymous(prepared.Index, call, api)
				registerAnonymous = prepared.RegisterRuntime
				analysisIndex = prepared.Index
			}
			if compiled == "false" {
				want = capturedObservationClassName.ReplaceAllString(want, "CapturedObservation.")
				for _, d := range analysis.Diagnostics {
					if matchesDiagnostic(d, want) {
						return
					}
				}
				t.Fatalf("native compile diagnostic %q; Glade %v", want, analysis.Diagnostics)
			}
			if analysis.HasErrors() {
				t.Fatalf("native %q; Glade compile diagnostics %v", want, analysis.Diagnostics)
			}
			var assertionType, assertion string
			if route == "istest" {
				report := Run(index, Options{SelectedClasses: []string{"CapturedObservation"}, NoDiskCache: true, Parallelism: 1})
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 || report.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("missing test observation: %+v", report)
				}
				problem := report.Suites[0].Cases[0].Problem
				assertionType, assertion = problem.Type, problem.ResultMessage()
			} else {
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				machine := runner.newMachine()
				if route == "trigger" {
					triggers, failures := compileProjectTriggers(index)
					if len(failures) != 0 || len(triggers) != 1 {
						t.Fatalf("expected one compiled trigger: count=%d failures=%v", len(triggers), failures)
					}
					if err := machine.RegisterTrigger(triggers[0]); err != nil {
						t.Fatal(err)
					}
				}
				if registerAnonymous != nil {
					if err := registerAnonymous(machine); err != nil {
						t.Fatal(err)
					}
				}
				approved := sema.ApprovedAnonymousPrefixStatements(analysisIndex, call, api)
				program, err := vm.CompileAnonymousWithOptions(call, vm.CompileOptions{APIVersion: api, ApprovedPrefixStatements: approved})
				if err != nil {
					t.Fatalf("native %q; Glade compile: %v", want, err)
				}
				_, err = machine.Execute(program)
				var runtimeErr *vm.RuntimeError
				if !errors.As(err, &runtimeErr) {
					t.Fatalf("missing anonymous runtime error: %v", err)
				}
				if fault, ok := strings.CutPrefix(want, "platform fault: "); ok {
					if !runtimeErr.PlatformFault || runtimeErr.ExceptionMessage() != fault {
						t.Fatalf("native platform fault %q; Glade %v", fault, runtimeErr)
					}
					return
				}
				assertionType, assertion = runtimeErr.Type, runtimeErr.ExceptionMessage()
			}
			if err := checkCapturedAssertion(assertionType, assertion, want); err != nil {
				t.Fatal(err)
			}
		})
	}
}

var capturedObservationClassName = regexp.MustCompile(`G11V[0-9]+C[0-9]+\.`)

func matchesCapturedCompileDiagnostic(d diagnostic.Diagnostic, want string) bool {
	return d.Severity == diagnostic.Error && (d.Message == want || d.NativeMessage == want)
}

func checkCapturedAssertion(exceptionType, assertion, want string) error {
	_, got, found := strings.Cut(assertion, "R3G1=")
	if exceptionType != "System.AssertException" || !found || got != want {
		return fmt.Errorf("native assertion %q; Glade %s: %q", want, exceptionType, assertion)
	}
	return nil
}

func TestCapturedApexObservationRejectsWrongOutcome(t *testing.T) {
	const message = "Cannot use the requested access level"
	t.Run("compile warning", func(t *testing.T) {
		for _, d := range []diagnostic.Diagnostic{
			{Severity: diagnostic.Warning, Message: message},
			{Severity: diagnostic.Warning, NativeMessage: message},
		} {
			if matchesCapturedCompileDiagnostic(d, message) {
				t.Fatalf("accepted warning as compile rejection: %+v", d)
			}
			d.Severity = diagnostic.Error
			if !matchesCapturedCompileDiagnostic(d, message) {
				t.Fatalf("rejected matching compile error: %+v", d)
			}
		}
	})
	t.Run("uncaught exception", func(t *testing.T) {
		const exceptionType = "System.SecurityException"
		const want = exceptionType + ": " + message
		if err := checkCapturedAssertion(exceptionType, message, want); err == nil {
			t.Fatal("accepted uncaught exception as terminal assertion")
		}
		if err := checkCapturedAssertion("System.AssertException", "Assertion Failed: R3G1="+want, want); err != nil {
			t.Fatal(err)
		}
	})
}
