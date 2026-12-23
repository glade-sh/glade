package sema

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func analyzeLocalWithOptionalDependency(t *testing.T, withDependency bool, consumer string) Result {
	t.Helper()
	root := t.TempDir()
	depRoot := filepath.Join(root, "dep")
	consumerRoot := filepath.Join(root, "consumer")
	for _, dir := range []string{depRoot, consumerRoot} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeSemaFile(t, filepath.Join(depRoot, "Dependency.cls"), `
global class Dependency {
  global static String hello() { return 'x'; }
}
`)
	writeSemaFile(t, filepath.Join(consumerRoot, "Helper.cls"), `
public class Helper {
  public static Integer count() { return 1; }
}
`)
	writeSemaFile(t, filepath.Join(consumerRoot, "Consumer.cls"), consumer)
	p := project.Project{
		Root:      consumerRoot,
		ApexFiles: []string{filepath.Join(consumerRoot, "Consumer.cls"), filepath.Join(consumerRoot, "Helper.cls")},
	}
	if withDependency {
		depProject := project.Project{
			Root:      depRoot,
			Namespace: "pkgx",
			ApexFiles: []string{filepath.Join(depRoot, "Dependency.cls")},
		}
		p.ManagedPackageDependencies = []project.ManagedPackageDependency{{
			Namespace: "pkgx", SourceRoot: depRoot, Project: &depProject, Status: "loaded",
		}}
	}
	return Analyze(typesys.Build(p, schema.Schema{}))
}

// A project's own broken class fails the same way with or without an
// unrelated source-backed dependency: the dependency's source says nothing
// about a local type or a local method.
func TestSourceDependencyKeepsUnrelatedLocalSemanticErrors(t *testing.T) {
	t.Parallel()
	const consumer = `
public class Consumer {
  public void run() {
    MissingLocal localRecord;
    Integer n = Helper.nonexistent();
    Integer m = Helper.count(1, 2);
  }
}
`
	without := analyzeLocalWithOptionalDependency(t, false, consumer)
	with := analyzeLocalWithOptionalDependency(t, true, consumer)
	count := func(r Result) (errs, warns int) {
		for _, d := range r.Diagnostics {
			switch d.Severity {
			case diagnostic.Error:
				errs++
			case diagnostic.Warning:
				warns++
			}
		}
		return
	}
	e0, w0 := count(without)
	e1, w1 := count(with)
	t.Logf("without dep: %d errors %d warnings; with dep: %d errors %d warnings", e0, w0, e1, w1)
	for _, d := range with.Diagnostics {
		t.Logf("with: %s %s %s", d.Severity, d.Code, d.Message)
	}
	if e0 == 0 {
		t.Fatalf("baseline should report local errors: %#v", without.Diagnostics)
	}
	if e1 != e0 {
		t.Fatalf("an unrelated dependency changed local error count %d -> %d", e0, e1)
	}
}

// A missing type of a declaration is uncertain beside a loaded source
// dependency, so it stays a warning and its uses report nothing.
func TestSourceDependencyKeepsDeclaredTypesUncertain(t *testing.T) {
	t.Parallel()
	const consumer = `
public class Consumer {
  public Ghost field;
  public System.NewThing thing;
  public Ghost echo(Ghost value) { return value; }
  public void run() { Object o = this.field; Object p = echo(null); }
}
`
	if !analyzeLocalWithOptionalDependency(t, false, consumer).HasErrors() {
		t.Fatal("the missing type is accepted without the dependency")
	}
	if result := analyzeLocalWithOptionalDependency(t, true, consumer); result.HasErrors() {
		t.Fatalf("%+v", result.Diagnostics)
	}
}

// An error that a loaded source dependency makes uncertain does not hide a
// certain error of the same class.
func TestSourceDependencyDowngradedDeclarationErrorHidesNothing(t *testing.T) {
	t.Parallel()
	for name, consumer := range map[string]string{
		"declaration": `
public class Consumer {
  public String toString() { return 'x'; }
  public void run() { Integer n = Helper.nonexistent(); }
}
`,
		"constructor argument": `
public class Consumer {
  public void run() { Integer n = Helper.nonexistent(new Helper(5)); }
}
`,
		"constructor receiver": `
public class Consumer {
  public void run() { new Helper(5).nonexistent(); }
}
`,
		"constructor receiver with a name of its own": `
public class Consumer {
  public class Zqx { }
  public void run() { new Zqx(5).nonexistent(); }
}
`,
		"record argument": `
public class Consumer {
  public void run() { Integer n = Helper.nonexistent(new Account(Name = missing)); }
}
`,
	} {
		for _, withDependency := range []bool{false, true} {
			result := analyzeLocalWithOptionalDependency(t, withDependency, consumer)
			if !result.HasErrors() {
				t.Errorf("%s, with dependency %t: the class is accepted: %+v", name, withDependency, result.Diagnostics)
			}
		}
	}
}

// The compiler's first trigger error may be a warning here; the next one stays.
func TestSourceDependencyDowngradedTriggerErrorHidesNothing(t *testing.T) {
	t.Parallel()
	at := func(line, offset int) *diagnostic.Range {
		return &diagnostic.Range{Start: diagnostic.Position{Line: line, Column: 1, Offset: offset}, End: diagnostic.Position{Line: line, Column: 2, Offset: offset + 1}}
	}
	index := typesys.Index{Triggers: []typesys.TriggerSymbol{{Name: "T", File: "T.trigger"}}}
	got := savedTriggerDiagnostics(index, []diagnostic.Diagnostic{
		{Severity: diagnostic.Warning, Code: "GLADESEMA014", File: "T.trigger", Range: at(2, 10)},
		{Severity: diagnostic.Error, Code: "GLADESEMA013", File: "T.trigger", Range: at(3, 30)},
		{Severity: diagnostic.Error, Code: "GLADESEMA013", File: "T.trigger", Range: at(4, 50)},
	})
	if len(got) != 2 || got[0].Severity != diagnostic.Warning || got[1].Range.Start.Line != 3 {
		t.Fatalf("%+v", got)
	}
}

func TestSavedReturnTypeNamespaceSpellings(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		left, right string
		same        bool
	}{
		{"ns__Foo__c", "Foo__c", true},
		{"List<Foo__c>", "List<ns__Foo__c>", true},
		{"ns.Foo", "Foo", true},
		{"Bar__c", "Foo__c", false},
		{"BigFoo__c", "Foo__c", false},
		{"Object", "SObject", false},
	} {
		if got := savedSameReturnType(tc.left, tc.right); got != tc.same {
			t.Errorf("%s, %s: same = %t", tc.left, tc.right, got)
		}
	}
}
