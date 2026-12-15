package gladecli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// writeMalformedProject lays out a project whose files are hostile.
func writeMalformedProject(t *testing.T, dir string, sfdx, cfg, cls, meta, obj string) {
	t.Helper()
	files := map[string]string{
		"sfdx-project.json":                                                  sfdx,
		"glade.yml":                                                          cfg,
		"force-app/main/default/classes/A.cls":                               cls,
		"force-app/main/default/classes/A.cls-meta.xml":                      meta,
		"force-app/main/default/classes/ATest.cls":                           "@isTest private class ATest { @isTest static void t() { System.assert(true); } }",
		"force-app/main/default/classes/ATest.cls-meta.xml":                  "<ApexClass/>",
		"force-app/main/default/triggers/T.trigger":                          cls,
		"force-app/main/default/triggers/T.trigger-meta.xml":                 meta,
		"force-app/main/default/objects/Foo__c/Foo__c.object-meta.xml":       obj,
		"force-app/main/default/objects/Foo__c/fields/Bar__c.field-meta.xml": obj,
		"force-app/main/default/permissionsets/P.permissionset-meta.xml":     obj,
		"force-app/main/default/flows/F.flow-meta.xml":                       obj,
		"force-app/main/default/lwc/c/c.js":                                  cls,
		"force-app/main/default/lwc/c/c.js-meta.xml":                         meta,
		".forceignore": "[\n!\n**/[\n\\\n",
	}
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

var malformedPathManifests = []string{
	``, `null`, `[]`, `{`, `{"packageDirectories":null}`, `{"packageDirectories":[]}`, `{"packageDirectories":[null]}`, `{"packageDirectories":[{}]}`,
	`{"packageDirectories":[{"path":""}]}`, `{"packageDirectories":[{"path":"../.."}]}`, `{"packageDirectories":[{"path":"/"}]}`, `{"packageDirectories":[{"path":"force-app","default":"x"}]}`,
}

var malformedMetadataManifests = []string{
	`{"packageDirectories":[{"path":"force-app"}],"sourceApiVersion":"x"}`, `{"packageDirectories":[{"path":"force-app"}],"sourceApiVersion":"9999.0"}`, `{"packageDirectories":[{"path":"force-app"}],"sourceApiVersion":null}`,
	`{"packageDirectories":[{"path":"force-app"}],"namespace":1}`, `{"packageDirectories":[{"path":"force-app","dependencies":null}]}`, `{"packageDirectories":[{"path":"force-app","dependencies":[null]}]}`,
	`{"packageDirectories":[{"path":"force-app","dependencies":[{"package":""}]}]}`, `{"packageDirectories":[{"path":"force-app","dependencies":[{"package":"x","versionNumber":"1.x"}]}]}`,
	`{"packageDirectories":[{"path":"force-app"}],"packageAliases":null}`, `{"packageDirectories":[{"path":"force-app"}],"packageAliases":{"a":1}}`, `{"packageDirectories":[{"path":"force-app"}],"plugins":1}`,
	`{"packageDirectories":[{"path":"force-app","default":true},{"path":"force-app","default":true}]}`, "{\"packageDirectories\":[{\"path\":\"force-app\"}]}\x00",
}

var malformedProjectConfigs = []string{
	``, `null`, `[]`, `:`, `project: 1`, `project: [`, `project:\n  root: []`, `project:\n  packageDirs: x`, `project:\n  packageDirs: [null]`, `project:\n  packageDirs: [../../..]`,
	`project:\n  defaultNamespace: []`, `org:\n  features: x`, `org:\n  features: [null, 1, {}]`, `org:\n  features: [Nope]`, `test:\n  timeout: -1`, `test:\n  timeout: x`, `test:\n  parallel: -5`,
	"&a [*a]", "a: &a\n  b: *a", "<<: *x", "!!binary x", "\t", "\x00", "project: !!str\n", "limits:\n  queries: -1\n  dmlRows: 99999999999999999999", "limits: x", "users: [null]", "users:\n  - {}", "permissions: 1",
	"namespaces: x", "dependencies: [{}]", "externalNamespaces: [null]", "inputs: x", "env: {a: [}",
}

var malformedProjectCommands = [][]string{
	{"parse"}, {"parse", "--json"}, {"inspect"}, {"inspect", "--json"}, {"check"}, {"check", "--json"}, {"schema"}, {"schema", "--json"}, {"config"}, {"config", "show"},
	{"test", "--dry-run"}, {"test", "--json"}, {"report"}, {"exec", "System.debug(1);"},
}

// The path variants include a manifest that walks up from the project. Keep
// these first projects in their original order and retain them until it finishes.
func TestRunMalformedProjectsAndFlagsNeverPanics(t *testing.T) {
	runMalformedProjects(t, malformedPathManifests, 0)
}

func TestRunMalformedProjectMetadataNeverPanics(t *testing.T) {
	runMalformedProjects(t, malformedMetadataManifests, len(malformedPathManifests))
}

// Preserve the case numbers across the independently schedulable groups.
func malformedCLIRunner(t *testing.T, caseNumber int) func([]string) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	return func(args []string) {
		caseNumber++
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("panic %v: glade %v (case %d)", r, args, caseNumber)
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		var out, errOut bytes.Buffer
		Run(ctx, args, &out, &errOut)
	}
}

func runMalformedProjects(t *testing.T, manifests []string, firstManifest int) {
	t.Helper()
	// Keep upward walks from the malformed manifests and configs inside
	// this test's tree, where they can find earlier malformed projects.
	casesDir := filepath.Join(t.TempDir(), "inputs", "projects")
	run := malformedCLIRunner(t, firstManifest*len(malformedProjectConfigs)*len(malformedProjectCommands))
	apex := []string{
		``, `{`, `}`, `public class A {`, `public class A { void m() { Account a = [SELECT`, `public class A extends A {}`, `public class A implements A {}`, `interface A extends A {}`, `class B extends C {} class C extends B {}`,
		`public class A { public A() { this(); } }`, `public class A { static Integer x = A.x; }`, `public class A { Integer m() { return m(); } }`, "\x00\x01\xff", `/* unterminated`, `'unterminated`,
		`public class A { void m() { Integer i = ; } }`, `public class A { void m() { for (;;) } }`, `public class A { void m() { switch on x { when } } }`, `public class A { @isTest static void t() { Integer i = 1/0; } }`,
		`trigger T on Account (before insert) {`, `trigger T on (before insert) {}`, `trigger T on Account () {}`, `trigger T on Account (before nope) {}`, `trigger T on Nope__c (before insert) { Trigger.new[0].x = 1; }`,
		`public class A { void m() { List<Integer> l = new List<Integer>(); l[5] = 1; } }`, `public class A<T> {}`, `public enum A {}`, `public enum A { X, X }`, `public class A { class B extends A {} }`, `@AuraEnabled public class A {}`,
		`public class A { global Integer x { get; set; set; } }`, `public class A { void m() { Object o; o.x.y.z(); } }`, `public class A { void m() { String s = 'a' + ; } }`, `global class A { webservice static void m() {} }`,
	}
	metas := []string{``, `<`, `<ApexClass>`, `<ApexClass><apiVersion>x</apiVersion></ApexClass>`, `<ApexClass><apiVersion>-5</apiVersion><status>Nope</status></ApexClass>`, "\x00", `<?xml version="1.0"?>`, `<a><a><a>`, `<!DOCTYPE x [<!ENTITY y "z">]><x>&y;</x>`, `<ApexClass><packageVersions><majorNumber>x</majorNumber></packageVersions></ApexClass>`}
	objs := []string{``, `<`, `<CustomObject><fields></fields></CustomObject>`, `<CustomObject><fields><fullName/></fields></CustomObject>`, `<CustomObject><fields><fullName>Bar__c</fullName><type>Lookup</type></fields></CustomObject>`,
		`<CustomObject><fields><fullName>Bar__c</fullName><type>Lookup</type><referenceTo>Nope</referenceTo></fields></CustomObject>`, `<CustomField><type>Formula</type><formula>(((</formula></CustomField>`, `<CustomField><type>Summary</type><summaryOperation>x</summaryOperation></CustomField>`,
		`<CustomField><fullName>Bar__c</fullName><type>Picklist</type><valueSet><valueSetDefinition><value/></valueSetDefinition></valueSet></CustomField>`, `<CustomField><type>Number</type><precision>-1</precision><scale>99999</scale></CustomField>`,
		`<PermissionSet><objectPermissions><object/></objectPermissions></PermissionSet>`, `<Flow><start><connector><targetReference>Nope</targetReference></connector></start></Flow>`, "\x00"}
	for j, s := range manifests {
		si := firstManifest + j
		for ci, c := range malformedProjectConfigs {
			// Pair inputs diagonally so each hostile value is seen without a full cross product.
			a, m, o := apex[(si+ci)%len(apex)], metas[(si*3+ci)%len(metas)], objs[(si+ci*2)%len(objs)]
			caseNumber := si*len(malformedProjectConfigs) + ci + 1
			dir := filepath.Join(casesDir, fmt.Sprintf("%03d", caseNumber))
			writeMalformedProject(t, dir, s, c, a, m, o)
			if err := os.Chdir(dir); err != nil {
				t.Fatal(err)
			}
			for _, cmd := range malformedProjectCommands {
				run(cmd)
			}
		}
	}
}

func TestRunMalformedFlagValuesNeverPanic(t *testing.T) {
	// Keep --project ../../.. and the absolute project path in the fixture.
	dir := filepath.Join(t.TempDir(), "inputs", "projects", "flags")
	projectCount := (len(malformedPathManifests) + len(malformedMetadataManifests)) * len(malformedProjectConfigs)
	run := malformedCLIRunner(t, projectCount*len(malformedProjectCommands))
	flagValues := []string{"", "-1", "0", "99999999999999999999", "NaN", "x", "../../..", "/", "\x00", "-", "--", "=", "a=b", "1e999"}
	writeMalformedProject(t, dir, `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`, ``, `public class A { public static Integer f() { return 1; } }`, `<ApexClass><apiVersion>67.0</apiVersion></ApexClass>`, `<CustomObject/>`)
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	flags := []string{"--project", "--db", "--trace", "--debug-log", "--log-out", "--limit-mode", "--limit-profile", "--limit-queries", "--limit-query-rows", "--limit-dml-statements", "--limit-dml-rows", "--limit-heap-size", "--limit-cpu-ms",
		"--limit-callouts", "--limit-email-invocations", "--limit-async-jobs", "--limit-future-calls", "--limit-queueable-jobs", "--limit-savepoints", "--limit-run-as", "--namespace", "--format", "--output", "--file", "--line", "--column", "--symbol", "--kind", "--input", "--project-cache", "--version"}
	for _, cmd := range []string{"exec", "test", "check", "parse", "inspect", "schema", "report", "refactor", "config", "explain", "examples", "completion", "profile", "editor"} {
		for _, f := range flags {
			for _, v := range flagValues {
				if f == "--project" && v == "/" {
					v = dir
				}
				run([]string{cmd, f, v, "System.debug(1);"})
			}
		}
		for _, extra := range [][]string{{}, {"--"}, {"-"}, {"-x"}, {"--x"}, {"--json=1"}, {"--json", "--json"}, {"-j=x"}, {"\x00"}, {""}, {"--project="}, {"-p"}, {"--help"}, {"-h"}, {"help", cmd}, {"nope"}, {"--", "--json"}} {
			run(append([]string{cmd}, extra...))
		}
	}
	for _, args := range [][]string{{""}, {"\x00"}, {"-"}, {"--"}, {"help", "\x00"}, {"explain"}, {"explain", ""}, {"explain", "\x00"}, {"explain", "NOPE999"}, {"completion", "nope"}, {"completion", ""}, {"version", "--nope"}, {"examples", "nope"}, {"help", "nope", "nope"}} {
		run(args)
	}
}
