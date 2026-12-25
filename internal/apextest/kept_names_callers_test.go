package apextest

import (
	"fmt"
	"maps"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// keptNamesProject writes a project and, if packaged holds files, a package
// with the namespace pkg that it uses.
func keptNamesProject(t *testing.T, namespace string, packaged, own map[string]string) string {
	t.Helper()
	root := t.TempDir()
	write := func(base, namespace string, files map[string]string) {
		if namespace != "" {
			namespace = `"namespace":"` + namespace + `",`
		}
		writeFile(t, filepath.Join(base, "sfdx-project.json"), `{`+namespace+`"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
		for name, source := range files {
			path, kind := filepath.Join(base, "force-app/main/default", name), "ApexClass"
			if filepath.Ext(name) == ".trigger" {
				kind = "ApexTrigger"
			}
			writeFile(t, path, source)
			writeFile(t, path+"-meta.xml", "<"+kind+"><apiVersion>67.0</apiVersion><status>Active</status></"+kind+">")
		}
	}
	project := filepath.Join(root, "project")
	write(project, namespace, own)
	if packaged != nil {
		write(filepath.Join(root, "package"), "pkg", packaged)
		writeFile(t, filepath.Join(project, "glade.yml"), "project:\n  managedPackageDependencies: [\"pkg:../package:1.0\"]\n")
	}
	return project
}

func runKeptNamesProject(t *testing.T, root string, tests int) {
	t.Helper()
	// The verify mode answers afresh. A release gives what it kept.
	defer vm.SetTypeContextVerification(false)()
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	if got := run.Summary(); got.Total != tests || got.Passed != tests {
		t.Fatalf("summary=%#v problem=%q", got, firstRunProblem(run))
	}
}

// A package and its user each have a Leafy that extends their own Module. The
// superclass of one must not stand for the other, whoever is asked about first.
func TestClassesOfOneNameKeepTheirOwnSuperclass(t *testing.T) {
	packaged := map[string]string{
		"classes/Module.cls":  `global virtual class Module {}`,
		"classes/Leafy.cls":   `global class Leafy extends Module {}`,
		"classes/Checker.cls": `global class Checker { global static Boolean isModule(Object o) { return o instanceof Module; } }`,
	}
	own := map[string]string{
		"classes/Module.cls": `public virtual class Module {}`,
		"classes/Leafy.cls":  `public class Leafy extends Module {}`,
		"classes/SuperclassTest.cls": `@IsTest private class SuperclassTest {
 static void theirs() {
  Object leafy = new pkg.Leafy();
  System.assertEquals(true, leafy instanceof pkg.Module);
  System.assertEquals(false, leafy instanceof Module);
  System.assertEquals(true, pkg.Checker.isModule(leafy));
 }
 static void ours() {
  Object leafy = new Leafy();
  System.assertEquals(true, leafy instanceof Module);
  System.assertEquals(false, leafy instanceof pkg.Module);
  System.assertEquals(false, pkg.Checker.isModule(leafy));
 }
 @IsTest static void theirsFirst() { theirs(); ours(); theirs(); }
 @IsTest static void oursFirst() { ours(); theirs(); ours(); }
}`,
	}
	runKeptNamesProject(t, keptNamesProject(t, "other", packaged, own), 2)
}

// A test calls a class, and so does a trigger of the package. What a name in
// the class means must not depend on who asked first. In an org without a
// namespace, names in a class that the package's trigger calls find the
// package's classes. Only what the test itself is told is checked there.
func TestNamesOfACalledBackClassDoNotDependOnTheCaller(t *testing.T) {
	packaged := map[string]string{
		"classes/Module.cls": `global virtual class Module { global static String tag = 'pkg tag'; global virtual String who() { return 'pkg'; } }`,
		"classes/Hook.cls":   `global interface Hook { String call(); }`,
		"classes/Registry.cls": `global class Registry {
 global static Hook hook;
 global static List<String> answers = new List<String>();
 global static void run() { if (hook != null) { answers.add(hook.call()); } }
}`,
		"triggers/HookTrigger.trigger": `trigger HookTrigger on Account (before insert) { Registry.run(); }`,
	}
	own := map[string]string{
		"classes/Module.cls": `public virtual class Module { public static String tag = 'own tag'; public virtual String who() { return 'own'; } }`,
		"classes/Kid.cls":    `public class Kid extends Module {}`,
		"classes/MyHook.cls": `global class MyHook implements pkg.Hook {
 global String call() {
  Object kid = new Kid(), far = new pkg.Module();
  return new Module().who() + ', ' + Module.tag + ', ' + (kid instanceof Module) + (far instanceof Module) + (kid instanceof pkg.Module) + (far instanceof pkg.Module) + ', ' + (Type.forName('Module') == Module.class);
 }
}`,
		"classes/CallerTest.cls": `@IsTest private class CallerTest {
 static final String EXPECTED = 'own, own tag, truefalsefalsetrue, true';
 static final Boolean NAMESPACED = %s;
 static void check() {
  System.assertEquals(false, pkg.Registry.answers.isEmpty());
  if (NAMESPACED) { for (String answer : pkg.Registry.answers) { System.assertEquals(EXPECTED, answer); } }
  pkg.Registry.answers.clear();
 }
 @IsTest static void testFirst() {
  pkg.Registry.hook = new MyHook();
  System.assertEquals(EXPECTED, new MyHook().call());
  insert new Account(Name = 'a'); check();
  System.assertEquals(EXPECTED, new MyHook().call());
  pkg.Registry.run(); check();
 }
 @IsTest static void triggerFirst() {
  pkg.Registry.hook = new MyHook();
  insert new Account(Name = 'a'); check();
  System.assertEquals(EXPECTED, new MyHook().call());
  insert new Account(Name = 'b'); check();
 }
}`,
	}
	for _, namespace := range []string{"", "other"} {
		t.Run("namespace "+namespace, func(t *testing.T) {
			files := maps.Clone(own)
			files["classes/CallerTest.cls"] = fmt.Sprintf(own["classes/CallerTest.cls"], strconv.FormatBool(namespace != ""))
			runKeptNamesProject(t, keptNamesProject(t, namespace, packaged, files), 2)
		})
	}
}

// Outside a test every job is a transaction of its own. Static code runs anew
// in each, though the class was ready in the one before.
func TestEveryJobInitializesStaticFieldsAnew(t *testing.T) {
	defer vm.SetTypeContextVerification(false)()
	index := loadTestIndex(t, keptNamesProject(t, "", nil, map[string]string{
		"classes/Shared.cls": `public class Shared {
 public static String mark;
 static { mark = 'fresh'; }
 public static String take() { String was = mark; mark = 'used'; return was + ', then ' + mark; }
}`,
		"classes/Work.cls": `public class Work implements Queueable {
 private String name;
 public Work(String name) { this.name = name; }
 public void execute(QueueableContext context) { insert new Account(Name = name, Description = Shared.take()); }
}`,
	}))
	org := orgFromIndex(index)
	machine := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org}).newMachine()
	for _, source := range []string{
		`System.assertEquals('fresh, then used', Shared.take()); System.assertEquals('used, then used', Shared.take());
System.enqueueJob(new Work('first')); System.enqueueJob(new Work('second'));`,
		`List<Account> rows = [SELECT Name, Description FROM Account WHERE Name IN ('first', 'second')];
System.assertEquals(2, rows.size());
for (Account row : rows) { System.assertEquals('fresh, then used', row.Description, row.Name); }`,
	} {
		program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: "67.0"})
		if err != nil {
			t.Fatal(err)
		}
		result, err := machine.Execute(program)
		if err == nil {
			err = machine.DrainAsync(&result)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}
