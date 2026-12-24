package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// The access rules tell a finalizer from its queueable, whatever the limits: an
// explicit profile must not change what a finalizer may write.
func TestFinalizerAccessIgnoresLimitProfile(t *testing.T) {
	dir := t.TempDir()
	meta := func(kind, body string) string {
		return `<?xml version="1.0" encoding="UTF-8"?><` + kind + ` xmlns="http://soap.sforce.com/2006/04/metadata">` + body + `</` + kind + `>`
	}
	classMeta := meta("ApexClass", `<apiVersion>52.0</apiVersion><status>Active</status>`)
	for name, body := range map[string]string{
		"sfdx-project.json": `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`,
		"force-app/main/default/classes/FlWrite.cls": `public class FlWrite {
 public static void go(String who) {
  String o = who + ' '; try { Database.insert(new FlPlain__c(Name = 'x', Open__c = 'y'), AccessLevel.USER_MODE); o += 'ok'; } catch (Exception e) { o += 'refused'; }
  insert new FlPlain__c(Name = o);
 }
}`,
		"force-app/main/default/classes/FlLink.cls": `public class FlLink implements Queueable { public void execute(QueueableContext c) { System.attachFinalizer(new FlLast()); FlWrite.go('job'); } }`,
		"force-app/main/default/classes/FlLast.cls": `public class FlLast implements Finalizer { public void execute(FinalizerContext c) { FlWrite.go('finalizer'); } }`,
		"force-app/main/default/classes/FlTest.cls": `@IsTest private class FlTest { @IsTest static void go() {
 Test.startTest(); System.enqueueJob(new FlLink()); Test.stopTest();
 String o = ''; for (FlPlain__c r : [SELECT Name FROM FlPlain__c WHERE Name != 'x' ORDER BY Name]) o += r.Name + ' '; System.assert(false, 'ANSWER ' + o);
} }`,
		"force-app/main/default/classes/FlWrite.cls-meta.xml": classMeta, "force-app/main/default/classes/FlLink.cls-meta.xml": classMeta,
		"force-app/main/default/classes/FlLast.cls-meta.xml": classMeta, "force-app/main/default/classes/FlTest.cls-meta.xml": classMeta,
		"force-app/main/default/objects/FlPlain__c/FlPlain__c.object-meta.xml":    meta("CustomObject", `<deploymentStatus>Deployed</deploymentStatus><label>P</label><nameField><label>N</label><type>Text</type></nameField><pluralLabel>P</pluralLabel><sharingModel>ReadWrite</sharingModel>`),
		"force-app/main/default/objects/FlPlain__c/fields/Open__c.field-meta.xml": meta("CustomField", `<fullName>Open__c</fullName><label>O</label><length>20</length><type>Text</type>`),
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, sch)
	run := func(opts Options) string {
		opts.SelectedClasses, opts.NoDiskCache, opts.Parallelism = []string{"FlTest"}, true, 1
		report := Run(index, opts)
		if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 || report.Suites[0].Cases[0].Problem == nil {
			t.Fatalf("unexpected run: %+v", report.Suites)
		}
		return report.Suites[0].Cases[0].Problem.Message
	}
	native := run(Options{})
	if !strings.Contains(native, "finalizer ok") || !strings.Contains(native, "job refused") {
		t.Fatalf("the native limits answer %s", native)
	}
	caps, ok := vm.LimitCapsForProfile("default")
	if !ok {
		t.Fatal("no default profile")
	}
	if got := run(Options{LimitCaps: caps, LimitCapsSet: true}); got != native {
		t.Errorf("with the default profile %s, want %s", got, native)
	}
}
