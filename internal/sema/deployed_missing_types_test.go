package sema

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// A body the VM compiler cannot lower keeps the missing types the ordinary
// analysis finds in it.
func TestDeployedMissingTypeInUnloweredSource(t *testing.T) {
	const nested = "List<List<Decimal>> l = new List<List<Decimal>>{new List<Decimal>{2}};\n    ++l[0][0];\n"
	for name, tc := range map[string]struct {
		file, source string
		lines        []int
	}{
		"declaration": {"A.cls", "public class A {\n  static void go() {\n    " + nested + "    Zork z;\n  }\n}\n", []int{5}},
		"constructor": {"A.cls", "public class A {\n  static void go() {\n    " + nested + "    Object z = new Zork();\n  }\n}\n", []int{5}},
		"next method": {"A.cls", "public class A {\n  static void go() {\n    " + nested + "    Zork z;\n  }\n  static void ok() { Zork y; }\n}\n", []int{5, 7}},
		"trigger":     {"T.trigger", "trigger T on Account (before insert) {\n    " + nested + "    Zork z;\n}\n", []int{4}},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, tc.file)
			writeSemaFile(t, path, tc.source)
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{path}}, schema.Schema{})
			if index.HasErrors() || len(index.Types)+len(index.Triggers) != 1 {
				t.Fatalf("could not index the source: %+v", index.Diagnostics)
			}
			var lines []int
			deployed, _ := AnalyzeDeployment(index, AnalyzeOptions{Diagnostics: true})
			for _, d := range deployed.Diagnostics {
				if d.Severity != diagnostic.Error {
					continue
				}
				if missingTypeNamed(d) != "Zork" || d.Range == nil {
					t.Errorf("unexpected problem: %#v", d)
					continue
				}
				lines = append(lines, d.Range.Start.Line)
			}
			slices.Sort(lines)
			if !slices.Equal(lines, tc.lines) {
				t.Fatalf("missing type reported on lines %v, want %v", lines, tc.lines)
			}
		})
	}
}

// A body the statement check cannot read still reports a wrong runAs argument.
func TestRunAsArgumentInUnloweredSource(t *testing.T) {
	for name, body := range map[string]string{
		"after":   "System.runAs(a) { } ++l[0][0];",
		"inside":  "System.runAs(a) { ++l[0][0]; }",
		"comment": "System.runAs(a) /* ( */ { ++l[0][0]; }",
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "A.cls")
			writeSemaFile(t, path, "public class A {\n  static void go() {\n    Account a; List<List<Decimal>> l;\n    "+body+"\n  }\n}\n")
			result := Analyze(typesys.Build(project.Project{Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{path}}, schema.Schema{}))
			var errors []diagnostic.Diagnostic
			for _, d := range result.Diagnostics {
				if d.Severity == diagnostic.Error {
					errors = append(errors, d)
				}
			}
			if len(errors) != 1 || errors[0].Message != semaRunAsArgumentMessage || errors[0].Range.Start.Line != 4 || errors[0].Range.Start.Column != 5 {
				t.Fatalf("got %+v, want one runAs problem at 4:5", errors)
			}
		})
	}
}

// The problems of a missing type get the severity the ordinary analysis gives
// a file that names a loaded source dependency.
func TestDeployedMissingTypeWithSourceDependency(t *testing.T) {
	root, dependencyRoot := t.TempDir(), t.TempDir()
	provider := project.Project{Root: dependencyRoot, Namespace: "aaapkg", SourceAPIVersion: "68.0", ApexFiles: []string{filepath.Join(dependencyRoot, "Provider.cls")}}
	writeSemaFile(t, provider.ApexFiles[0], "global class Provider { global static void go() {} }")
	local, mixed := filepath.Join(root, "Local.cls"), filepath.Join(root, "Mixed.cls")
	writeSemaFile(t, local, "public class Local {\n  static void go() {\n    Zork z;\n  }\n}\n")
	writeSemaFile(t, mixed, "public class Mixed {\n  static void go() {\n    aaapkg.Provider.go();\n    Zork z;\n    z.run();\n  }\n}\n")
	index := typesys.Build(project.Project{
		Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{local, mixed},
		ManagedPackageDependencies: []project.ManagedPackageDependency{{Namespace: provider.Namespace, SourceRoot: provider.Root, Project: &provider, Status: "loaded"}},
	}, schema.Schema{})
	if index.HasErrors() || len(index.Dependencies) != 1 || index.Dependencies[0].Status != "loaded" {
		t.Fatalf("could not index the package: %+v", index.Diagnostics)
	}
	severities := map[string]diagnostic.Severity{}
	deployed, _ := AnalyzeDeployment(index, AnalyzeOptions{Diagnostics: true})
	for _, d := range deployed.Diagnostics {
		if missingTypeNamed(d) != "Zork" {
			continue
		}
		name := filepath.Base(d.File)
		if seen, ok := severities[name]; ok && seen != d.Severity {
			t.Errorf("%s reports the missing type with two severities", name)
		}
		severities[name] = d.Severity
	}
	if severities["Local.cls"] != diagnostic.Error || severities["Mixed.cls"] != diagnostic.Warning {
		t.Fatalf("severities %v, want an error in Local.cls and a warning in Mixed.cls", severities)
	}
}

// A comparison of a missing value with null has the known type Boolean. The
// statement around it has the problems that a declared Boolean gives it.
func TestDeployedMissingTypeKeepsOrdinaryProblems(t *testing.T) {
	const comparison, declared = "(z == null)", "known_value"
	statements := strings.Split(`take(1, (z == null));
s.noSuch((z == null));
MissingOperand.take(1, (z == null));
give((z == null));
s = give((z == null));
Object f = new Foo(1, (z == null));
l.add((z == null));
System.debug((z == null), 1, 2);
n = s.indexOf((z == null));
String.valueOf((z == null)).nope();
take(nope, (z == null));
m.put((z == null), 1);
a.Name = (z == null);
s = (z == null);
n = (z == null) + 1;
Integer k = (z == null) + 1;
l[0] = (z == null);
n = l[(z == null)].length();
s = l[(z == null)];
n += (z == null);
b = (z == null);
new Foo(1, s).v = (z == null);
s += (z == null);
Id i = (z == null);
b = !(z == null);
n = -(z == null);
b = (z == null) && s;
b = (z == null) > 1;
b = (z == null) == s;
b = s instanceof String && (z == null);
s = (z == null) ? 1 : 2;
n = (z == null) ? 1 : s;
s = (String) (z == null);
n = (Integer) (z == null);
b = (z == null) instanceof String;
b = ((z == null) + 1) == 2;
b = n || (z == null);
List<String> x1 = new List<String>{ (z == null) };
Set<Integer> x2 = new Set<Integer>{ 1, (z == null) };
Map<String, Integer> x3 = new Map<String, Integer>{ (z == null) => 1 };
Map<String, Integer> x4 = new Map<String, Integer>{ 'a' => (z == null) };
Integer[] x5 = new Integer[(z == null)];
Account x6 = new Account(Name = (z == null));
Object x8 = new Foo((z == null), 1);
List<Boolean> x9 = new List<Boolean>{ (z == null) };
throw (z == null);
if ((z == null) + 1) { }
while ((z == null) ? 1 : 2) { }
for (String t : (z == null)) { }
switch on (z == null) { when 1 { n = 1; } }
System.runAs((z == null)) { n = 2; }
insert (z == null);
for (Integer j = 0; j + (z == null); j++) { }
s = (z == null) ?? 'a';
a.Name = String.valueOf((z == null)) + 1;
n = String.valueOf((z == null));
s = a?.Name.nope((z == null));
(z == null).foo();
n = (z == null).foo;
System.debug(give(n) + (z == null) + s.noSuch());`, "\n")
	problems := func(statement, parameter string) []string {
		source := "public class MissingOperand {\n" +
			"  public class Foo { public Integer v; public Foo(Integer i, String s) { } }\n" +
			"  static void take(Integer i, String s) { }\n" +
			"  static String give(Integer i) { return null; }\n" +
			"  static void go(String s, Account a, List<String> l, Integer n, Boolean b, Map<String, Integer> m,\n" +
			"    " + parameter + ") {\n" +
			"    " + statement + "\n  }\n}\n"
		root := t.TempDir()
		path := filepath.Join(root, "MissingOperand.cls")
		writeSemaFile(t, path, source)
		index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{path}}, schema.Schema{})
		if index.HasErrors() {
			t.Fatalf("%s: %+v", statement, index.Diagnostics)
		}
		deployed, _ := AnalyzeDeployment(index, AnalyzeOptions{Diagnostics: true})
		var out []string
		for _, d := range deployed.Diagnostics {
			if d.Severity == diagnostic.Error && d.Range != nil && d.Range.Start.Line != 6 {
				out = append(out, fmt.Sprintf("%d:%d %s", d.Range.Start.Line, d.Range.Start.Column, cmp.Or(d.NativeMessage, d.Message)))
			}
		}
		slices.Sort(out)
		return out
	}
	for _, statement := range statements {
		want := problems(strings.ReplaceAll(statement, comparison, declared), "Boolean "+declared)
		got := problems(statement, "Zork z")
		// The pass may keep only the first problem of a statement, and may
		// place it at its token.
		message := func(problem string) string { _, text, _ := strings.Cut(problem, " "); return text }
		unknown := slices.ContainsFunc(got, func(problem string) bool {
			return !slices.ContainsFunc(want, func(other string) bool { return message(problem) == message(other) })
		})
		if unknown || (len(got) == 0) != (len(want) == 0) {
			t.Errorf("%s\n got %q\nwant %q", statement, got, want)
		}
	}
}

// A query keeps its own rules when a bind uses a missing type: the statement
// has the problems it has when the type is declared.
func TestDeployedMissingTypeInQueryBindKeepsQueryRules(t *testing.T) {
	const query = "[SELECT Id FROM Account WHERE Name = :str(z)]"
	statements := strings.Split(`Database.getQueryLocator(Q);
Database.getQueryLocator(Q, AccessLevel.USER_MODE);
return Database.getQueryLocator(Q);
new Bar(Q1);
new Bar(Q);
Bar x = new Bar(Q1);
c = new Contact(Account = Q1);
c = new Contact(Account = Q);
c = new Contact(LastName = Q1);
r[0] = Q1;
r[0] = Q;
a = b ? Q1 : a;
a = b ? a : Q1;
a = b ? Q1 : Q1;
take(b ? Q1 : a);
r = b ? Q : r;
a = Q1;
a = Q;
r = Q;
a = Q1 ?? a;
a = a ?? Q1;
r.add(Q1);
r.addAll(Q);
r = new List<Account>{ Q1 };
r = new List<Account>(Q);
r = new Account[]{ Q1, a };
m = new Map<Id, Account>(Q);
m = new Map<Id, Account>{ a.Id => Q1 };
m.put(a.Id, Q1);
take(Q1);
take(Q);
takeAll(Q);
n = Q.size();
n = Q1.Name.length();
s = Q1.Name;
s = Q[0].Name;
s = Q;
n = Q1.Id;
n = Q1 + 1;
b = Q == r;
b = Q1 == a;
b = Q.isEmpty() && s;
s = 'x' + Q;
Object o = Q;
SObject p = Q1;
List<SObject> l = Q;
for (Account x : Q) { }
for (List<Account> x : Q) { }
for (String x : Q) { }
if (Q.isEmpty()) { }
if (Q) { }
insert Q;
delete Q1;
update Q.size();
Q1.Name = 'x';
a = (Account) Q1;
r = (List<Account>) Q;
s = (String) Q;
System.debug(Q);
System.debug(LoggingLevel.INFO, Q1.Name);
switch on Q.size() { when 1 { } }
switch on Q1.Name { when 'a' { } }
switch on Q1 { when Account x { } }
System.runAs(Q1) { }
throw Q1;`, "\n")
	problems := func(statement, extra string) []string {
		statement = strings.ReplaceAll(statement, "Q1", strings.TrimSuffix(query, "]")+" LIMIT 1]")
		statement = regexp.MustCompile(`\bQ\b`).ReplaceAllLiteralString(statement, query)
		result := "void"
		if strings.HasPrefix(statement, "return ") {
			result = "Database.QueryLocator"
		}
		source := "public class QueryBind {\n" +
			"  public class Bar { public Bar(Account x) { } }\n" +
			"  static void take(Account x) { }\n  static void takeAll(List<Account> x) { }\n" +
			"  static String str(Zork z) { return null; }\n" +
			"  static " + result + " go(Zork z, Account a, Contact c, Account[] r, Integer n, String s, Boolean b, Map<Id, Account> m) {\n" +
			"    " + statement + "\n  }\n" + extra + "}\n"
		root := t.TempDir()
		path := filepath.Join(root, "QueryBind.cls")
		writeSemaFile(t, path, source)
		index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{path}}, schema.Schema{})
		if index.HasErrors() {
			t.Fatalf("%s: %+v", statement, index.Diagnostics)
		}
		deployed, _ := AnalyzeDeployment(index, AnalyzeOptions{Diagnostics: true})
		var out []string
		for _, d := range deployed.Diagnostics {
			if d.Severity == diagnostic.Error && d.Range != nil && d.Range.Start.Line == 7 {
				out = append(out, cmp.Or(d.NativeMessage, d.Message))
			}
		}
		slices.Sort(out)
		return slices.Compact(out)
	}
	for _, statement := range statements {
		want := problems(statement, "  public class Zork { }\n")
		got := problems(statement, "")
		// The pass may keep only the first problem of a statement.
		unknown := slices.ContainsFunc(got, func(problem string) bool { return !slices.Contains(want, problem) })
		if unknown || (len(got) == 0) != (len(want) == 0) {
			t.Errorf("%s\n got %q\nwant %q", statement, got, want)
		}
	}
}

// The statement around a missing type may stand in a field, an accessor or
// another body. It keeps the problems it has when the type is declared.
func TestDeployedMissingTypeKeepsOrdinaryProblemsInEveryBody(t *testing.T) {
	declarations := strings.Split(`String s = (z == null);
String s = 'a';
Integer n = str(null);
Integer n = (z == null) ? 'a' : 'b';
Integer n = str(z);
String s = str(z).length();
Id i = (z == null);
Boolean b = (z == null);
Boolean b = (z == null) && nope;
Boolean b = (z == null) + 1;
Object o = str(z).nope();
Object o = noSuch(z == null);
Object o = new Account(Nope__c = str(z));
Object o = new Account(Name = (z == null));
List<String> l = new List<String>{ (z == null) };
List<List<SObject>> x = [FIND :str(z) IN ALL FIELDS RETURNING Contact(Nope__c)];
Object o = [FIND :str(z) IN ALL FIELDS RETURNING Contact(Nope__c)];
Object o = [FIND 'ab' IN ALL FIELDS RETURNING Contact(Nope__c)].size() + str(z);
Object o = [FIND 'ab' IN ALL FIELDS RETURNING Nope__c(Id)].size() + str(z);
List<Account> x = [FIND :str(z) IN ALL FIELDS RETURNING Account(Id)];
Account a = [SELECT Id FROM Contact WHERE Name = :str(z)];
Object o = [SELECT Nope__c FROM Contact WHERE Name = :str(z)];
Object o = [SELECT Id FROM Contact WHERE Nope__c = :str(z)];
Object o = [SELECT Id FROM Contact WHERE Name = :str(z) AND Name = :nope];
Object o = [SELECT Id FROM Contact].size() + str(z).nope();`, "\n")
	places := map[string]string{
		"static field":   "  static Zork z;\n  static %s\n",
		"instance field": "  static Zork z;\n  %s\n",
		"method":         "  static Zork z;\n  static void go() { %s }\n",
		"parameter":      "  static void go(Zork z) { %s }\n",
		"constructor":    "  Zork z;\n  Host() { %s }\n",
		"getter":         "  static Zork z;\n  Integer p { get { %s return 1; } }\n",
		"static block":   "  static Zork z;\n  static { %s }\n",
		"nested class":   "  static Zork z;\n  class Nest { void go() { if (true) { %s } } }\n",
		"loop":           "  static Zork z;\n  void go() { for (Integer j = 0; j < 2; j++) { try { %s } catch (Exception e) { } } }\n",
	}
	owner := regexp.MustCompile(`^(field|method) "\w+" `)
	// A call beside a missing type gets the words of the org, HxCall.cls 15:5.
	unknown := regexp.MustCompile(`^(?:.*calls unknown method "(\w+)"|Method does not exist or incorrect signature: void (\w+)\(.*)$`)
	problems := func(place, declaration, extra string) []string {
		source := "public class Host {\n  static String str(Zork z) { return null; }\n" + fmt.Sprintf(place, declaration) + extra + "}\n"
		root := t.TempDir()
		path := filepath.Join(root, "Host.cls")
		writeSemaFile(t, path, source)
		index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{path}}, schema.Schema{})
		if index.HasErrors() {
			t.Fatalf("%s: %+v", source, index.Diagnostics)
		}
		deployed, _ := AnalyzeDeployment(index, AnalyzeOptions{Diagnostics: true})
		var out []string
		for _, d := range deployed.Diagnostics {
			if d.Severity == diagnostic.Error && missingTypeNamed(d) != "Zork" {
				out = append(out, cmp.Or(d.NativeMessage, d.Message))
			}
		}
		for i := range out {
			out[i] = owner.ReplaceAllString(out[i], "")
			out[i] = unknown.ReplaceAllString(out[i], "unknown method $1$2")
		}
		slices.Sort(out)
		return slices.Compact(out)
	}
	for name, place := range places {
		for _, declaration := range declarations {
			want := problems(place, declaration, "  public class Zork { }\n")
			if strings.HasSuffix(name, "field") {
				// The ordinary analysis reads less of a field.
				want = append(want, problems(places["method"], declaration, "  public class Zork { }\n")...)
			}
			got := problems(place, declaration, "")
			// The pass may keep only the first problem of a statement.
			extra := slices.ContainsFunc(got, func(problem string) bool { return !slices.Contains(want, problem) })
			if extra || (len(got) == 0) != (len(want) == 0) {
				t.Errorf("%s: %s\n got %q\nwant %q", name, declaration, got, want)
			}
		}
	}
}

// A query that a subquery makes invalid ends its expression: the deploy does
// not also report the member read from its result.
//
// NATIVE org-shape PublicSectorAccess, deploy 50.0: IndustriesProbe 19:24 Invalid type: RegulatoryTrxnFee; 20:39 Didn't understand relationship 'RegulatoryTrxnFees'; nothing else in the statement
func TestDeployedMissingTypeAfterInvalidSubquery(t *testing.T) {
	root := t.TempDir()
	class := filepath.Join(root, "Probe.cls")
	const source = `public class Probe {
    static String run(Id accountId) {
        insert new RegulatoryTrxnFee(AccountId = accountId, Status = 'DRAFT');
        return String.valueOf([SELECT Id, (SELECT Id FROM RegulatoryTrxnFees) FROM Account WHERE Id = :accountId][0].RegulatoryTrxnFees.size());
    }
}
`
	writeSemaFile(t, class, source)
	config := filepath.Join(root, "config")
	if err := os.Mkdir(config, 0o755); err != nil {
		t.Fatal(err)
	}
	writeSemaFile(t, filepath.Join(config, "project-scratch-def.json"), gridPublicSectorDefinition)
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "50.0", ApexFiles: []string{class}}, schema.Schema{})
	deployed, _ := AnalyzeDeployment(index, AnalyzeOptions{Diagnostics: true})
	var got []string
	for _, d := range deployed.Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		text := nativeText(d)
		if at := strings.Index(text, "Didn't understand relationship"); at >= 0 {
			text = text[at:strings.Index(text, " in FROM")]
		}
		line := 0
		if d.Range != nil {
			line = d.Range.Start.Line
		}
		got = append(got, fmt.Sprintf("%d %s", line, text))
	}
	slices.Sort(got)
	want := []string{"3 Invalid type: RegulatoryTrxnFee", "4 Didn't understand relationship 'RegulatoryTrxnFees'"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
