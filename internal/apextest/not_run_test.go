package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/packageartifact"
	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestNotRunSourcesNameEveryFileOnce(t *testing.T) {
	at := func(line int) *diagnostic.Range { return &diagnostic.Range{Start: diagnostic.Position{Line: line}} }
	got := notRunSources([]diagnostic.Diagnostic{
		{Code: "GLADEAUTO002", File: "/p/flows/Other.flow-meta.xml", Message: `Other: screen node "S" is not supported`},
		{Code: "GLADEAUTO002", File: "/p/flows/Other.flow-meta.xml", Message: `Other: wait node "W" is not supported`},
		{Code: "GLADEAUTO003", File: "/p/flows/Broken.flow-meta.xml", Message: "Broken: flow file could not be loaded and will not run: XML syntax error"},
		{Code: "GLADEAUTO001", File: "/p/workflows/Account.workflow-meta.xml", Message: "Rule: not supported"},
		{Code: sema.RuntimeLoweringCode, File: "/p/classes/A.cls", Range: at(4), Message: "local VM cannot lower this Apex body: x"},
		{Code: sema.RuntimeLoweringCode, File: "/p/triggers/T.trigger", Range: at(1), Message: "local VM cannot lower this Apex body: x"},
	}, []testreport.CompileExclusion{{ClassName: "T", File: "/p/triggers/T.trigger"}})
	var names []string
	for _, source := range got {
		names = append(names, source.Kind+" "+source.Name)
	}
	if want := "class A,flow Broken,flow Other,workflow Account"; strings.Join(names, ",") != want {
		t.Fatalf("sources = %v, want %s", names, want)
	}
	if got[0].Problems[0].Line != 4 || got[0].Problems[0].Code != sema.RuntimeLoweringCode {
		t.Fatalf("class problem = %+v", got[0].Problems)
	}
	if len(got[2].Problems) != 2 || got[2].Problems[0].Message != `screen node "S" is not supported` {
		t.Fatalf("flow problems = %+v", got[2].Problems)
	}
}

// A flow that Glade cannot run leaves the results alone, but the report names
// it on a cold run, on a warm run and when only one class is selected.
func TestRunNamesFlowsItCannotRun(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	flow := filepath.Join(root, "force-app/main/default/flows/Waits.flow-meta.xml")
	writeFile(t, flow, `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><processType>AutoLaunchedFlow</processType><status>Active</status>
<start><object>Account</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordAfterSave</triggerType><connector><targetReference>Hold</targetReference></connector></start>
<waits><name>Hold</name><label>Hold</label></waits></Flow>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/PlainTest.cls"), `@IsTest private class PlainTest { @IsTest static void one() { insert new Account(Name = 'x'); } }`)
	for _, opts := range []Options{{NoDiskCache: true}, {}, {}, {SelectedClasses: []string{"PlainTest"}}} {
		run := Run(loadTestIndex(t, root), opts)
		if summary := run.Summary(); !summary.OK() || summary.Passed != 1 || summary.NotRun != 1 {
			t.Fatalf("summary = %+v", summary)
		}
		if source := run.NotRun[0]; source.Kind != "flow" || source.Name != "Waits" || filepath.Base(source.File) != "Waits.flow-meta.xml" || !strings.Contains(source.Problems[0].Message, "Hold") {
			t.Fatalf("not run = %+v", run.NotRun)
		}
	}
}

// A type belongs in the trigger body. A type in an if block still fails.
// NATIVE trigger-methods/compile.tsv TmcInnerClass, TmcClassInBlock
func TestRunNamesTriggersItCannotRun(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Runs.trigger"), "trigger Runs on Account (before insert) {\n  String mark(Account row, String s) { row.Description = s; return s; }\n  for (Account a : Trigger.new) { mark(a, 'x'); }\n}")
	writeFile(t, filepath.Join(root, "PlainTest.cls"), `@IsTest private class PlainTest { @IsTest static void one() { insert new Account(Name = 'x'); } }`)
	if run := Run(loadTestIndex(t, root), Options{NoDiskCache: true}); len(run.NotRun) != 0 || !run.Summary().OK() {
		t.Fatalf("not run = %+v, summary = %+v, problem %s", run.NotRun, run.Summary(), firstRunProblem(run))
	}
	writeFile(t, filepath.Join(root, "WithType.trigger"), "trigger WithType on Contact (before insert) {\n  class Box { }\n}")
	if run := Run(loadTestIndex(t, root), Options{NoDiskCache: true}); len(run.NotRun) != 0 || !run.Summary().OK() || run.Summary().Passed != 1 {
		t.Fatalf("not run = %+v, summary = %+v, problem %s", run.NotRun, run.Summary(), firstRunProblem(run))
	}
	writeFile(t, filepath.Join(root, "Refused.trigger"), "trigger Refused on Contact (before insert) {\n  if (true) { class Box { } }\n}")
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
	if len(run.NotRun) != 1 || run.NotRun[0].Kind != "trigger" || run.NotRun[0].Name != "Refused" {
		t.Fatalf("not run = %+v", run.NotRun)
	}
	if problem := firstRunProblem(run); run.Summary().OK() || !strings.Contains(problem, "Glade cannot run trigger Refused (Refused.trigger)") {
		t.Fatalf("summary = %+v, problem %s", run.Summary(), problem)
	}
}

// A package artifact has no bodies. Its triggers and record-triggered flows
// are named, so nobody takes their silence for a result.
func TestRunNamesTriggersAndFlowsOfPackageArtifacts(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	writeFile(t, filepath.Join(source, "sfdx-project.json"), `{"namespace":"pkg","packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	writeFile(t, filepath.Join(source, "force-app/main/default/triggers/Stamp.trigger"), `trigger Stamp on Account (before insert) { Integer one() { return 1; } Trigger.new[0].Description = 'x' + one(); }`)
	for name, trigger := range map[string]string{"Saves": "<triggerType>RecordAfterSave</triggerType>", "Called": ""} {
		writeFile(t, filepath.Join(source, "force-app/main/default/flows", name+".flow-meta.xml"), `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><processType>AutoLaunchedFlow</processType><status>Active</status><start>`+trigger+`</start></Flow>`)
	}
	p, err := project.Load(source)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := packageartifact.Build("pkg", "1.0", p, gladeschema.Schema{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	host := filepath.Join(root, "host")
	path := filepath.Join(host, "packages/pkg.glade-package.json")
	writeFile(t, path, "")
	if err := packageartifact.WriteJSON(path, artifact); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(host, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	writeFile(t, filepath.Join(host, "glade.yml"), "project:\n  managedPackageDependencies: [\"pkg:artifact:packages/pkg.glade-package.json:1.0\"]\n")
	writeFile(t, filepath.Join(host, "force-app/main/default/classes/PlainTest.cls"), `@IsTest private class PlainTest { @IsTest static void one() { insert new Account(Name = 'x'); } }`)
	run := Run(loadTestIndex(t, host), Options{NoDiskCache: true})
	var names []string
	for _, source := range run.NotRun {
		names = append(names, source.Kind+" "+source.Name)
	}
	if got := strings.Join(names, ","); got != "trigger pkg.Stamp,flow pkg.Saves" || !run.Summary().OK() {
		t.Fatalf("not run = %s, summary = %+v, problem %s", got, run.Summary(), firstRunProblem(run))
	}
}
