package apextest

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestMissingDescribeWithUnrelatedSourceDependency(t *testing.T) {
	root := t.TempDir()
	depRoot := filepath.Join(root, "pkg")
	depFile := filepath.Join(depRoot, "Schema.cls")
	writeFile(t, depFile, "global class Schema { global static Account SObjectType = new Account(); }")
	dep := project.Project{Root: depRoot, Namespace: "pkg", ApexFiles: []string{depFile}}
	testFile := filepath.Join(root, "DescribeTest.cls")
	writeFile(t, testFile, `@IsTest private class DescribeTest {
		@IsTest static void check() { Object value = Schema.SObjectType.UnknownGate__c; }
	}`)
	proj := project.Project{
		Root: root, SourceAPIVersion: "67.0", ApexFiles: []string{testFile},
		ManagedPackageDependencies: []project.ManagedPackageDependency{{
			Namespace: "pkg", SourceRoot: depRoot, Project: &dep, Status: "loaded",
		}},
	}
	declared := schema.Schema{Objects: []schema.Object{{Name: "Account", Fields: []schema.Field{{Name: "UnknownGate__c", Type: "Text"}}}}}
	run := Run(typesys.Build(proj, declared), Options{NoDiskCache: true, Parallelism: 1})
	if run.Summary().CompileErrors != 1 || !strings.Contains(firstRunProblem(run), "Variable does not exist: UnknownGate__c") {
		t.Errorf("summary = %+v, problem = %s", run.Summary(), firstRunProblem(run))
	}

	// In the dependency's namespace, Schema.SObjectType is its Account field.
	proj.Namespace = dep.Namespace
	run = Run(typesys.Build(proj, declared), Options{NoDiskCache: true, Parallelism: 1})
	if len(run.ExcludedClasses) != 0 || run.Summary().Passed != 1 {
		t.Fatalf("expected same-namespace field read to pass, got %+v: %s", run.Summary(), firstRunProblem(run))
	}
}

func TestMissingDescribeWithUnrelatedHelperDependency(t *testing.T) {
	root := t.TempDir()
	depRoot := filepath.Join(root, "pkg")
	depFile := filepath.Join(depRoot, "Helper.cls")
	writeFile(t, depFile, "global class Helper {}")
	dep := project.Project{Root: depRoot, Namespace: "pkg", ApexFiles: []string{depFile}}
	testFile := filepath.Join(root, "DescribeTest.cls")
	writeFile(t, testFile, `@IsTest private class DescribeTest {
		@IsTest static void check() { Object value = Schema.SObjectType.UnknownGate__c; }
	}`)
	proj := project.Project{
		Root: root, SourceAPIVersion: "67.0", ApexFiles: []string{testFile},
		ManagedPackageDependencies: []project.ManagedPackageDependency{{
			Namespace: "pkg", SourceRoot: depRoot, Project: &dep, Status: "loaded",
		}},
	}
	run := Run(typesys.Build(proj, schema.Schema{}), Options{NoDiskCache: true, Parallelism: 1})
	if run.Summary().CompileErrors != 1 || !strings.Contains(firstRunProblem(run), "Variable does not exist: UnknownGate__c") {
		t.Fatalf("summary = %+v, problem = %s", run.Summary(), firstRunProblem(run))
	}
}

func TestMissingDescribeInCastCallReceiver(t *testing.T) {
	root := t.TempDir()
	testFile := filepath.Join(root, "DescribeTest.cls")
	writeFile(t, testFile, `@IsTest private class DescribeTest {
    @IsTest static void check() { String n = ((Schema.DescribeSObjectResult) Schema.SObjectType.UnknownGate__c).getName(); }
}`)
	proj := project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: []string{testFile}}
	run := Run(typesys.Build(proj, schema.Schema{}), Options{NoDiskCache: true, Parallelism: 1})
	if run.Summary().CompileErrors != 1 || len(run.ExcludedClasses) != 1 {
		t.Fatalf("summary = %+v, exclusions = %+v", run.Summary(), run.ExcludedClasses)
	}
	entry := run.ExcludedClasses[0]
	if entry.Line != 2 || entry.Column != 97 || entry.Message != "Variable does not exist: UnknownGate__c" || len(entry.Problems) != 0 {
		t.Fatalf("want one compile problem at 2:97, got %+v", entry)
	}
}

func TestSavedDescribeResolvesDeclaredNamespaceAliases(t *testing.T) {
	for _, tt := range []struct {
		name          string
		namespace     string
		reference     string
		declared      string
		childSource   bool
		conflictClass bool
		missing       bool
		installed     bool // pkg is a declared package without the object
	}{
		{name: "qualified snapshot alias", namespace: "pkg", reference: "pkg__Thing__c", declared: "Thing__c"},
		{name: "sole namespaced object from unnamespaced source", reference: "Thing__c", declared: "pkg__Thing__c"},
		{name: "sole namespaced object from another namespace", namespace: "other", reference: "Thing__c", declared: "pkg__Thing__c"},
		{name: "qualified reference to unnamespaced snapshot", reference: "pkg__Thing__c", declared: "Thing__c", installed: true, missing: true},
		{name: "prefix declared nowhere", reference: "pkg__Thing__c", declared: "Thing__c"},
		{name: "child source namespace", namespace: "pkg", reference: "Thing__c", declared: "child__Thing__c", childSource: true},
		{name: "Apex name collision", namespace: "pkg", reference: "Thing__c", declared: "pkg__Thing__c", conflictClass: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			proj := project.Project{Root: root, Namespace: tt.namespace, SourceAPIVersion: "67.0"}
			sourceRoot := root
			if tt.childSource {
				sourceRoot = filepath.Join(root, "child")
				proj.SourceNamespaces = []string{"child"}
				proj.SourceNamespaceRoots = map[string]string{sourceRoot: "child"}
			}
			if tt.installed {
				proj.ManagedPackageDependencies = []project.ManagedPackageDependency{{Namespace: "pkg", Status: "loaded", Project: &project.Project{Root: t.TempDir(), Namespace: "pkg", SourceAPIVersion: "67.0"}}}
			}
			testFile := filepath.Join(sourceRoot, "DescribeTest.cls")
			writeFile(t, testFile, `@IsTest private class DescribeTest {
    @IsTest static void check() {
        Schema.SObjectType token = Schema.SObjectType.`+tt.reference+`;
        System.assertEquals('Declared Thing', token.getDescribe().getLabel());
    }
}`)
			proj.ApexFiles = []string{testFile}
			if tt.conflictClass {
				conflictFile := filepath.Join(root, "Thing__c.cls")
				writeFile(t, conflictFile, "public class Thing__c {}")
				proj.ApexFiles = append(proj.ApexFiles, conflictFile)
			}
			snapshot := fmt.Sprintf(`{"objects":[{"name":%q,"label":"Declared Thing"}]}`, tt.declared)
			proj.SchemaSnapshot = filepath.Join(root, "schema.json")
			proj.SchemaSnapshotSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte(snapshot)))
			writeFile(t, proj.SchemaSnapshot, snapshot)
			declared, err := schema.LoadProject(proj)
			if err != nil {
				t.Fatal(err)
			}
			run := Run(typesys.Build(proj, declared), Options{NoDiskCache: true, Parallelism: 1})
			wantExclusions := 0
			if tt.conflictClass {
				wantExclusions = 1
			}
			checkMissing := func() {
				t.Helper()
				if run.Summary().CompileErrors != 1 {
					t.Fatalf("expected a missing-object compile error, got %+v", run.Summary())
				}
				if len(run.ExcludedClasses) != wantExclusions+1 {
					t.Fatalf("want one additional exclusion, got %+v", run.ExcludedClasses)
				}
				entry := run.ExcludedClasses[0]
				if entry.ClassName != "DescribeTest" || entry.Line != 3 || entry.Column != 55 || entry.Message != "Variable does not exist: "+tt.reference || len(entry.Problems) != 0 {
					t.Fatalf("unexpected missing-object exclusion: %+v", entry)
				}
			}
			// NATIVE package_token_identity: a local declaration does not
			// supply a token in another namespace.
			if tt.missing {
				checkMissing()
			} else {
				if len(run.ExcludedClasses) != wantExclusions || (tt.conflictClass && run.ExcludedClasses[0].ClassName != "Thing__c") {
					t.Fatalf("want %d compile exclusions, got %+v", wantExclusions, run.ExcludedClasses)
				}
				if summary := run.Summary(); summary.Passed != 1 || summary.Total != 1 {
					t.Fatalf("summary = %+v, problem = %s", summary, firstRunProblem(run))
				}
			}
			proj.SchemaSnapshot, proj.SchemaSnapshotSHA256 = "", ""
			run = Run(typesys.Build(proj, schema.Schema{}), Options{NoDiskCache: true, Parallelism: 1})
			checkMissing()
		})
	}
}
