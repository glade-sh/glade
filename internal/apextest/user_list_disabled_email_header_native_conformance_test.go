package apextest

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestUserListDisabledEmailHeaderNativeConformance(t *testing.T) {
	runReviewDMLNativeRows(t, "user_list_disabled_email_header", 12)
}

func replayRejectedUserInsertAlias(t *testing.T, api, route, expected, anonymous, saved string) {
	t.Helper()
	route, method, _ := strings.Cut(route, "/")
	source := anonymous
	if route == "istest" {
		source = saved
	}
	const signature = "Method does not exist or incorrect signature: void "
	if expected != signature+method+"(List<User>, Database.DMLOptions) from the type Database" {
		t.Fatalf("unexpected native rejection %q", expected)
	}
	setup, _, ok := strings.Cut(source, "List<Database.SaveResult> rows =")
	if !ok {
		t.Fatal("missing captured Database.insert setup")
	}
	body := setup + "Database." + method + "(people, options);"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)

	if route == "istest" {
		path := filepath.Join(root, "force-app/main/default/classes/UserInsertAliasProbe.cls")
		writeFile(t, path, "@IsTest private class UserInsertAliasProbe { @IsTest static void probe() {\n"+body+"\n} }")
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
			t.Fatalf("expected a saved replay: %+v", run.Summary())
		}
		problem := run.Suites[0].Cases[0].Problem
		if problem == nil || problem.Type != "CompileError" || !strings.HasSuffix(problem.Message, ": "+expected) {
			t.Fatalf("expected compile error %q, got %+v", expected, problem)
		}
		return
	}
	writeFile(t, filepath.Join(root, "force-app/.keep"), "")
	index := loadTestIndex(t, root)
	analysis := sema.AnalyzeAnonymous(index, body, api)
	if !analysis.HasErrors() || analysis.Diagnostics[0].Message != expected || analysis.Diagnostics[0].NativeMessage != expected {
		t.Fatalf("expected anonymous compile error %q, got %+v", expected, analysis.Diagnostics)
	}

	// Glade also rejects calls that reach the VM, before applying any DML.
	const errorText = "Database.DMLOptions.EmailHeader"
	org := orgFromIndex(index)
	org.APIVersion = api
	machine := vm.New(nil)
	machine.SetOrg(&org)
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	before := len(org.Objects["User"].Records)
	_, err = machine.Execute(program)
	var runtimeErr *vm.RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type != "UnsupportedFeature" || !strings.Contains(runtimeErr.Message, errorText) {
		t.Errorf("expected a pre-DML rejection, got %v", err)
	}
	if after := len(org.Objects["User"].Records); before != after {
		t.Errorf("User rows changed from %d to %d", before, after)
	}
}
