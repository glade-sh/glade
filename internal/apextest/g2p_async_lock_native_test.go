package apextest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestApprovalLockAndAsyncInsertNeighbors(t *testing.T) {
	const path = "testdata/conformance/g2p_async_lock/org.tsv"
	raw, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	reader := csv.NewReader(raw)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 || strings.Join(rows[0], ",") != "org_shape,api,route,case,kind,observation" {
		t.Fatal("missing native observation table")
	}
	featured, err := os.ReadFile("testdata/conformance/g2p_commerce_objects/shape.json")
	if err != nil {
		t.Fatal(err)
	}
	shapes := map[string]string{
		"default":  `{"edition":"Developer","features":[]}`,
		"featured": string(featured),
	}
	shapes["default-standard-user"] = shapes["default"]
	var lastProject string
	var index typesys.Index
	// The cached index can read its source files in subsequent sibling cases.
	projectOwner := t
	seen := map[string]bool{}
	for i, row := range rows[1:] {
		shape, api, route, name := row[0], row[1], row[2], row[3]
		key := strings.Join(row[:4], "/")
		if seen[key] {
			t.Fatalf("duplicate native row %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			t.Logf("NATIVE %s %s:%d %s %s", name, path, i+2, route, api)
			definition, ok := shapes[shape]
			if !ok {
				t.Fatal("unknown org shape", shape)
			}
			// A separate index for saved tests keeps anonymous requests independent of test compilation.
			cacheKey := strings.Join(row[:3], "/")
			if lastProject != cacheKey {
				classes := map[string]string{"GateCallback": gateAsyncFixture(t, "GateCallback.cls")}
				if route == "istest" {
					var methods []string
					for _, method := range []string{"generic_user", "generic_system", "insert_accept"} {
						source := gateAsyncSource(t, method)
						marker := "System.assert(false, 'G244|'"
						boundary := "Test.startTest();\nTest.stopTest();\n"
						if strings.Contains(source, marker) {
							source = strings.Replace(source, marker, boundary+marker, 1)
						} else {
							source += boundary
						}
						methods = append(methods, fmt.Sprintf("@IsTest static void %s() {\n%s\n}", method, source))
					}
					classes["GateBeforeStart"] = "@IsTest private class GateBeforeStart {\n" + strings.Join(methods, "\n") + "\n}"
				}
				index = nativeBoundaryIndexWithClassAPIs(projectOwner, api, classes, nil, map[string]string{"GateCallback": "50.0"}, nativeBoundaryMetadata{scratchDefinition: definition})
				lastProject = cacheKey
			}
			var kind, got string
			switch route {
			case "anonymous":
				kind, got = gateAsyncAnonymous(t, index, api, gateAsyncSource(t, name), shape == "default-standard-user")
			case "istest":
				analysis := sema.Analyze(index)
				if ds := gateAsyncErrors(analysis.Diagnostics); len(ds) > 0 {
					kind, got = "compile", strings.Join(ds, " / ")
				} else {
					report := Run(index, Options{SelectedClasses: []string{"GateBeforeStart"}, SelectedMethod: name, NoDiskCache: true, Parallelism: 1})
					if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
						t.Fatalf("missing test result: %+v", report.Summary())
					}
					result := report.Suites[0].Cases[0]
					if result.Problem == nil {
						if result.Status != testreport.StatusPass {
							t.Fatalf("unexpected outcome: %v", result.Status)
						}
						kind, got = "success", "success"
					} else {
						kind, got = gateAsyncFault(result.Problem.Type, result.Problem.Message)
					}
				}
			default:
				t.Fatal("unknown route", route)
			}
			if kind != row[4] || got != row[5] {
				t.Fatalf("native %s %q, Glade %s %q", row[4], row[5], kind, got)
			}
		})
	}
	if len(seen) != 156 {
		t.Fatalf("native rows = %d, want 156", len(seen))
	}
}

func gateAsyncFixture(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata/conformance/g2p_async_lock/sources", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func gateAsyncSource(t *testing.T, name string) string {
	t.Helper()
	switch name {
	case "generic_user", "runtime":
		return gateAsyncFixture(t, "runtime.apex")
	case "generic_system":
		return strings.ReplaceAll(gateAsyncFixture(t, "runtime.apex"), "USER_MODE", "SYSTEM_MODE")
	case "direct_user":
		return gateAsyncFixture(t, "direct.apex")
	case "direct_system":
		return strings.ReplaceAll(gateAsyncFixture(t, "direct.apex"), "USER_MODE", "SYSTEM_MODE")
	case "lock_missing_Account", "lock_missing_Contact", "lock_missing_Lead":
		object := strings.TrimPrefix(name, "lock_missing_")
		prefix := map[string]string{"Account": "001", "Contact": "003", "Lead": "00Q"}[object]
		argument := ", false"
		if object == "Account" {
			argument = ""
		}
		return strings.NewReplacer("OBJECT", object, "PREFIX", prefix, "ARGUMENT", argument).Replace(gateAsyncFixture(t, "lock_missing.apex"))
	default:
		return gateAsyncFixture(t, name+".apex")
	}
}

func gateAsyncErrors(ds []diagnostic.Diagnostic) []string {
	var messages []string
	for _, d := range ds {
		if d.Severity == diagnostic.Error {
			text := d.NativeMessage
			if text == "" {
				text = d.Message
			}
			messages = append(messages, text)
		}
	}
	return messages
}

func gateAsyncAnonymous(t *testing.T, index typesys.Index, api, source string, standardUser bool) (string, string) {
	t.Helper()
	analysis := sema.AnalyzeAnonymous(index, source, api)
	if ds := gateAsyncErrors(analysis.Diagnostics); len(ds) > 0 {
		return "compile", strings.Join(ds, " / ")
	}
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api, ApprovedPrefixStatements: sema.ApprovedAnonymousPrefixStatements(index, source, api)})
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
	if err != nil {
		t.Fatal(err)
	}
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
	machine := runner.newMachine()
	if standardUser {
		machine.SetCurrentUser(approvalGrantStandardUser(t, machine.Org))
	}
	_, err = machine.Execute(program)
	if err == nil {
		return "success", "success"
	}
	var fault *vm.RuntimeError
	if !errors.As(err, &fault) {
		t.Fatal(err)
	}
	return gateAsyncFault(fault.Type, fault.ExceptionMessage())
}

func gateAsyncFault(fault, message string) (string, string) {
	if fault == "System.AssertException" {
		if payload, ok := strings.CutPrefix(message, "Assertion Failed: G244|"); ok {
			return "observation", payload
		}
	}
	return "exception", fault + ": " + message
}
