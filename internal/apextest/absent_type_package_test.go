package apextest

import (
	"cmp"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func absentPackageProject(t *testing.T, dependencies string, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true`+dependencies+`}]}`)
	for name, source := range files {
		path := filepath.Join(root, "force-app/main/default", name)
		kind, field := "ApexClass", "<status>Active</status>"
		switch filepath.Ext(name) {
		case ".trigger":
			kind = "ApexTrigger"
		case ".page":
			kind, field = "ApexPage", "<label>x</label>"
		}
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", "<"+kind+"><apiVersion>68.0</apiVersion>"+field+"</"+kind+">")
	}
	return root
}

// A declared dependency that is not loaded may supply any missing name, so one
// rejected use of a name does not reject the other files that use it.
func TestAbsentTypeUnloadedDependencyKeepsOtherFiles(t *testing.T) {
	files := map[string]string{
		"classes/Broken.cls":  "public class Broken { public static void m() { Nope__c a; Missing b; } }",
		"classes/Uses.cls":    "public class Uses { public static Object m(List<Object> rows) { return Missing.first(rows).domain; } }",
		"classes/Handles.cls": "public class Handles { public static void m(List<SObject> rows) { for (SObject row : rows) { n((Nope__c) row); } } static void n(Nope__c row) { row.Code__c = 'x'; } }",
	}
	failing := func(dependencies string) map[string]bool {
		out := make(map[string]bool)
		for _, d := range sema.Analyze(loadTestIndex(t, absentPackageProject(t, dependencies, files))).Diagnostics {
			if d.Severity == diagnostic.Error {
				out[strings.TrimSuffix(filepath.Base(d.File), ".cls")] = true
			}
		}
		return out
	}
	if got := failing(""); !got["Uses"] || !got["Handles"] {
		t.Errorf("without a dependency the absent names must fail every use: %v", got)
	}
	unloaded := `,"dependencies":[{"package":"cedar-library"}]`
	got := failing(unloaded)
	if !got["Broken"] {
		t.Errorf("Broken must still fail beside an unloaded dependency: %v", got)
	}
	delete(got, "Broken")
	alone := maps.Clone(files)
	delete(alone, "classes/Broken.cls")
	files = alone
	if want := failing(unloaded); !maps.Equal(got, want) {
		t.Errorf("failing classes beside Broken = %v, without it %v", got, want)
	}
}

// Broken proves that no package acme is installed, so a deployment rejects
// acme__Item__c too. The org that runs the tests has the package, so the
// handler and its trigger still run.
func TestAbsentTypeUndeclaredPackageStillRunsTests(t *testing.T) {
	index := loadTestIndex(t, absentPackageProject(t, "", map[string]string{
		"classes/Broken.cls":         "public class Broken { public acme.Thing f; }",
		"classes/Handler.cls":        "public class Handler { public String x { get; set; } public static void run(List<Account> rows) { for (Account row : rows) { row.Description = 'ran'; } } public static void other(acme__Item__c item) { item.acme__Code__c = 'x'; } }",
		"classes/Middle.cls":         "public class Middle { public static void go() { Handler.run(new List<Account>()); } }",
		"classes/PageTest.cls":       "@IsTest private class PageTest { @IsTest static void runs() { PageReference mine = Page.Mine; Test.setCurrentPage(mine); System.assertNotEquals(null, ApexPages.currentPage()); } }",
		"pages/Mine.page":            `<apex:page controller="Handler">{!x}</apex:page>`,
		"triggers/OnAccount.trigger": "trigger OnAccount on Account (before insert) { Handler.run(Trigger.new); }",
		"classes/HandlerTest.cls":    "@IsTest private class HandlerTest { @IsTest static void runs() { Account row = new Account(Name = 'a'); insert row; System.assertEquals('ran', [SELECT Description FROM Account WHERE Id = :row.Id].Description); } }",
	}))
	rejected := false
	for row := range deployRows(t, index) {
		rejected = rejected || row.Class == "Handler" && row.Problem == "Invalid type: acme__Item__c"
	}
	if !rejected {
		t.Error("a deployment must reject acme__Item__c in Handler")
	}
	run := Run(index, Options{Parallelism: 1})
	if summary := run.Summary(); summary.Total != 2 || summary.Passed != 2 {
		for _, suite := range run.Suites {
			for _, result := range suite.Cases {
				t.Errorf("%s.%s: %s %+v", result.ClassName, result.MethodName, result.Status, result.Problem)
			}
		}
		t.Errorf("handler and page tests: %+v", summary)
	}
	for _, body := range []string{"Middle.go();", "Handler.run(new List<Account>());"} {
		if err := CheckAnonymousProjectCompilation(vm.New(nil), index, nil, body, nil); err != nil {
			t.Errorf("anonymous %s: %v", body, err)
		}
	}
}

// Approval is also a platform namespace. A class that
// names the absent object as a type does not change their static calls, in the
// same class or in another one.
//
// NATIVE deployed_components internal/apextest/testdata/conformance/deployed_components/deploy.tsv (absent-standard-apex) deploy 50.0, 62.0, 68.0
func TestAbsentTypeKeepsPlatformClassOfSameName(t *testing.T) {
	root := absentPackageProject(t, "", map[string]string{
		"classes/Names.cls": "public class Names {\n  Approval x;\n  static void m(Id i) { Approval.lock(i); }\n}",
		"classes/Uses.cls":  "public class Uses {\n  static void m(Id i) {\n    Approval.process(new Approval.ProcessSubmitRequest());\n    Approval.LockResult r = Approval.lock(i);\n  }\n}",
	})
	writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"orgName":"default shape","edition":"Developer"}`)
	index := loadTestIndex(t, root)
	deployed, _ := sema.AnalyzeDeployment(index, sema.AnalyzeOptions{Diagnostics: true})
	for name, result := range map[string]sema.Result{"analysis": sema.Analyze(index), "deployment": deployed} {
		rejected := false
		for _, d := range result.Diagnostics {
			if d.Severity != diagnostic.Error {
				continue
			}
			if cmp.Or(d.NativeMessage, d.Message) == "Invalid type: Approval" {
				rejected = true
				continue
			}
			t.Errorf("%s: %s %+v %s", name, filepath.Base(d.File), d.Range, d.Message)
		}
		if !rejected {
			t.Errorf("%s: Approval is no type", name)
		}
	}
}
