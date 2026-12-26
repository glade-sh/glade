package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

const triggerMethodsRouteSource = `trigger Stamp on Account (before insert, after insert, before update) {
  Integer calls = 0;
  String mark(String text) { calls++; return text + calls; }
  String mark(Account row, String text) { return mark(text) + row.Name; }
  if (Trigger.isBefore) {
    for (Account a : Trigger.new) { a.Description = mark(a, 'm') + mark('n') + (Trigger.isUpdate ? 'u' : 'i'); }
  } else {
    StampLog.text = mark('after');
  }
}`

const triggerMethodsRouteTest = `@IsTest private class StampTest {
  @IsTest static void one() {
    Account a = new Account(Name = 'x'); insert a;
    System.assertEquals('m1xn2i', [SELECT Description FROM Account WHERE Id = :a.Id].Description);
    a.Name = 'y'; update a;
    System.assertEquals('m1yn2u', [SELECT Description FROM Account WHERE Id = :a.Id].Description);
  }
  @IsTest static void two() { insert new Account(Name = 'z'); }
}`

// The methods of a trigger survive the caches of a warm and of a second cold run.
func TestTriggerMethodsFromCaches(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(EnableDiskCacheForTesting())
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	classes := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(classes, "triggers/Stamp.trigger"), triggerMethodsRouteSource)
	writeFile(t, filepath.Join(classes, "classes/StampLog.cls"), `public class StampLog { public static String text; }`)
	writeFile(t, filepath.Join(classes, "classes/StampTest.cls"), triggerMethodsRouteTest)
	for _, route := range []string{"cold", "memory", "disk"} {
		if route == "disk" {
			InvalidateRuntimeCaches()
		}
		run := Run(loadTestIndex(t, root), Options{})
		if summary := run.Summary(); summary.Passed != 2 || !summary.OK() || summary.NotRun != 0 {
			t.Fatalf("%s: summary = %+v, problem %s", route, summary, firstRunProblem(run))
		}
	}
}

// A trigger of a package that is loaded from its source behaves the same.
func TestTriggerMethodsOfSourceDependency(t *testing.T) {
	root := t.TempDir()
	base, host := filepath.Join(root, "base"), filepath.Join(root, "host")
	writeFile(t, filepath.Join(base, "sfdx-project.json"), `{"namespace":"pkg","packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	writeFile(t, filepath.Join(base, "force-app/main/default/triggers/Stamp.trigger"), triggerMethodsRouteSource)
	writeFile(t, filepath.Join(base, "force-app/main/default/classes/StampLog.cls"), `public class StampLog { public static String text; }`)
	writeFile(t, filepath.Join(host, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	writeFile(t, filepath.Join(host, "glade.yml"), "project:\n  managedPackageDependencies: [\"pkg:../base\"]\n")
	writeFile(t, filepath.Join(host, "force-app/main/default/classes/StampTest.cls"), triggerMethodsRouteTest)
	run := Run(loadTestIndex(t, host), Options{NoDiskCache: true})
	if summary := run.Summary(); summary.Passed != 2 || !summary.OK() || summary.NotRun != 0 {
		t.Fatalf("summary = %+v, problem %s, not run %+v", summary, firstRunProblem(run), run.NotRun)
	}
}

// A trigger that uses an invalid class only in the signature or in the body of
// a method is excluded with it.
func TestTriggerMethodsDependOnClasses(t *testing.T) {
	for name, method := range map[string]string{
		"body":      "void f() { Broken.go(); } f();",
		"return":    "Broken f() { return null; }",
		"parameter": "void f(Broken b) { }",
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "Broken.cls"), `public class Broken { public static void go() { Integer i = 'x'; } }`)
			writeFile(t, filepath.Join(root, "Uses.trigger"), "trigger Uses on Account (before insert) { "+method+" }")
			writeFile(t, filepath.Join(root, "PlainTest.cls"), `@IsTest private class PlainTest { @IsTest static void one() { } }`)
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
			var names []string
			for _, excluded := range run.ExcludedClasses {
				names = append(names, excluded.ClassName+">"+excluded.DependsOn)
			}
			if got := strings.Join(names, ","); got != "Broken>,Uses>Broken" {
				t.Fatalf("excluded = %s, problem %s", got, firstRunProblem(run))
			}
		})
	}
}
