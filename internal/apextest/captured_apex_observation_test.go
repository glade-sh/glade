package apextest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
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
	replayCapturedApexObservations(t, dir, apexversion.Range{}, matchesDiagnostic)
}

func replayCapturedApexObservations(t *testing.T, dir string, versions apexversion.Range, matchesDiagnostic func(diagnostic.Diagnostic, string) bool) {
	t.Helper()
	replayCapturedApexObservationRows(t, dir, versions, matchesDiagnostic, false)
}

// checkCapturedApexObservationsEscaped also accepts rows whose outcome keeps
// tab, CR and LF as the capture's \t, \r and \n escapes.
func checkCapturedApexObservationsEscaped(t *testing.T, dir string, matchesDiagnostic func(diagnostic.Diagnostic, string) bool, unescape bool) {
	t.Helper()
	replayCapturedApexObservationRows(t, dir, apexversion.Range{}, matchesDiagnostic, unescape)
}

func replayCapturedApexObservationRows(t *testing.T, dir string, versions apexversion.Range, matchesDiagnostic func(diagnostic.Diagnostic, string) bool, unescape bool) {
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
	family := filepath.Base(dir)
	var getterOutcomes map[capturedGetterInput][]string
	if family == "g2p_email_json_results" {
		getterOutcomes = capturedSendEmailGetterOutcomes(rows[1:])
	}
	for index, line := range rows[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 9 {
			t.Fatalf("invalid native row: %s", line)
		}
		id, api, route, compiled, want := row[0], row[1], row[2], row[3], row[5]
		if versions != (apexversion.Range{}) {
			if _, ok := apexversion.Major(api); !ok {
				t.Fatalf("invalid API %q in native row %s", api, id)
			}
			if !versions.Allows(api) {
				continue
			}
		}
		if unescape {
			want = strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\r`, "\r", `\t`, "\t").Replace(want)
		}
		t.Run(id, func(t *testing.T) {
			t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", row[5], filepath.ToSlash(dir), index+2, route, api)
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
			case "triggerdml":
				// The trigger is deployed at its captured API version. The
				// insert runs as a request and reports the trigger assertion
				// as the cause of a DmlException.
				path := filepath.Join(classes, "../triggers/CapturedObservation.trigger")
				writeFile(t, path, "trigger CapturedObservation on Account (before insert) {\n    if (Trigger.new[0].Name == '"+shape+"') {\n"+body+"\n    }\n}\n")
				writeFile(t, path+"-meta.xml", "<ApexTrigger><apiVersion>"+row[7]+"</apiVersion></ApexTrigger>")
				call = "insert new Account(Name='" + shape + "');"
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
					if (family == "file-event-lists" || family == "g2p_eventbus_filetype") && d.Severity == diagnostic.Error {
						break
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
				// The VM installs catalog objects on demand, as the product runner does.
				org := orgFromIndexLazy(index)
				org.APIVersion = api
				options := conformanceRunnerOptions{LinkProject: true, Org: &org}
				if route == "triggerdml" {
					runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
					if err != nil {
						t.Fatal(err)
					}
					options.LinkProject = false
					options.RequestRuntime = &runtime
				}
				machine := newConformanceRunner(t, index, options).newMachine()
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
				if exception, ok := strings.CutPrefix(want, "uncaught: "); ok {
					actual := runtimeErr.Type + ": " + runtimeErr.ExceptionMessage()
					if runtimeErr.PlatformFault || actual != exception {
						t.Fatalf("native uncaught %q; Glade %q", exception, actual)
					}
					return
				}
				assertionType, assertion = runtimeErr.Type, runtimeErr.ExceptionMessage()
				// Some captures record an uncaught exception as "Type: message".
				if !runtimeErr.PlatformFault && assertionType != "System.AssertException" && assertionType+": "+assertion == want {
					return
				}
				if route == "triggerdml" {
					wantCause := "caused by: System.AssertException: Assertion Failed: R3G1=" + want + "\n\nTrigger."
					if assertionType != "System.DmlException" || !strings.Contains(assertion, "first error: CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY") || !strings.Contains(assertion, wantCause) {
						t.Fatalf("native trigger cause %q; Glade %s: %q", want, assertionType, assertion)
					}
					return
				}
			}
			outcomes := []string{want}
			if isSendEmailGetterConflict(want) {
				if observed := getterOutcomes[capturedGetterInput{shape, api, route}]; len(observed) > 0 {
					outcomes = observed
				}
			}
			if err := checkCapturedAssertion(assertionType, assertion, outcomes...); err != nil {
				t.Fatal(err)
			}
		})
	}
}

var capturedObservationClassName = regexp.MustCompile(`G11V[0-9]+C[0-9]+\.`)

func matchesCapturedCompileDiagnostic(d diagnostic.Diagnostic, want string) bool {
	return d.Severity == diagnostic.Error && (d.Message == want || d.NativeMessage == want)
}

type capturedGetterInput struct{ shape, api, route string }

// Identical SendEmailResult inputs can report either discovery order for the
// SOAP getters. Preserve the exact text and scope each order to its input.
func capturedSendEmailGetterOutcomes(rows []string) map[capturedGetterInput][]string {
	outcomes := make(map[capturedGetterInput][]string)
	for _, line := range rows {
		row := strings.Split(line, "\t")
		if len(row) != 9 || row[3] != "true" || row[4] != "false" || !isSendEmailGetterConflict(row[5]) {
			continue
		}
		key := capturedGetterInput{strings.Split(row[0], "_")[1], row[1], row[2]}
		if !slices.Contains(outcomes[key], row[5]) {
			outcomes[key] = append(outcomes[key], row[5])
		}
	}
	return outcomes
}

func isSendEmailGetterConflict(message string) bool {
	const prefix = `System.JSONException: Conflicting getter definitions for property "success": `
	const getter = "common.api.soap.wsdl.SendEmailResult#getSuccess(0 params)"
	const predicate = "common.api.soap.wsdl.SendEmailResult#isSuccess(0 params)"
	return message == prefix+getter+" vs "+predicate || message == prefix+predicate+" vs "+getter
}

func checkCapturedAssertion(exceptionType, assertion string, want ...string) error {
	_, got, found := strings.Cut(assertion, "R3G1=")
	if exceptionType != "System.AssertException" || !found || !slices.Contains(want, got) {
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
	t.Run("reversed getter diagnostic", func(t *testing.T) {
		const getter = "common.api.soap.wsdl.SendEmailResult#getSuccess(0 params)"
		const predicate = "common.api.soap.wsdl.SendEmailResult#isSuccess(0 params)"
		const prefix = `System.JSONException: Conflicting getter definitions for property "success": `
		want := prefix + predicate + " vs " + getter
		got := prefix + getter + " vs " + predicate
		row := func(shape, api, route, outcome string) string {
			return strings.Join([]string{"G2P011_" + shape, api, route, "true", "false", outcome, api, "n/a", "0"}, "\t")
		}
		outcomes := capturedSendEmailGetterOutcomes([]string{
			row("both", "62.0", "named", want),
			row("both", "62.0", "named", got),
			row("different", "62.0", "named", want),
			row("different", "63.0", "named", got),
			row("different", "62.0", "anonymous", got),
		})
		for _, order := range []string{want, got} {
			if err := checkCapturedAssertion("System.AssertException", "Assertion Failed: R3G1="+order, outcomes[capturedGetterInput{"both", "62.0", "named"}]...); err != nil {
				t.Fatal(err)
			}
		}
		if err := checkCapturedAssertion("System.AssertException", "Assertion Failed: R3G1="+got, outcomes[capturedGetterInput{"different", "62.0", "named"}]...); err == nil {
			t.Fatal("accepted getter order captured for a different input")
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
