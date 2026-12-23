package apextest

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/testreport"
)

// The native unloaded_dependency and namespace_external_positions fixtures
// establish that static references fail when their provider is absent. This
// test exercises how Glade scopes those failures in a partial local project.
func TestUnavailablePackageKeepsIndependentTestsRunnable(t *testing.T) {
	const manifest = `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true%s}]}`
	const dependency = `,"dependencies":[{"package":"Cedar Provider"}]`
	for _, tc := range []struct {
		name, dependency, config, reference, diagnostic string
	}{
		{"declared", dependency, "", "CedarUtility", "dependency_missing"},
		{"managed-source", "", "project:\n  managedPackageDependencies: [\"cedarext:../unavailable:1.0\"]\n", "cedarext.CedarUtility", "dependency_missing"},
		{"managed-artifact", "", "project:\n  managedPackageDependencies: [\"cedarext:artifact:../unavailable.json\"]\n", "cedarext.CedarUtility", "dependency_missing"},
		{"undeclared-namespace", "", "", "cedarext.CedarUtility", "Invalid type: cedarext.CedarUtility"},
		{"undeclared-class", "", "", "CedarUtility", "Invalid type: CedarUtility"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "consumer")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(manifest, tc.dependency))
			if tc.config != "" {
				writeFile(t, filepath.Join(root, "glade.yml"), tc.config)
			}
			for name, source := range map[string]string{
				"UnavailableCaller": `public class UnavailableCaller {
					public static Object create() { return new ` + tc.reference + `(); }
				}`,
				"DependentTest": `@IsTest private class DependentTest {
					@IsTest static void observes() { UnavailableCaller.create(); }
				}`,
				"IndependentTest": `@IsTest private class IndependentTest {
					@IsTest static void observes() { System.assertEquals(null, Type.forName('` + tc.reference + `')); }
				}`,
			} {
				file := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, file, source)
				writeFile(t, file+"-meta.xml", "<ApexClass><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>")
			}

			index := loadTestIndex(t, root)
			run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
			if s := run.Summary(); s.Total != 2 || s.Passed != 1 || s.CompileErrors != 1 {
				t.Errorf("summary=%+v, exclusions=%+v, first error=%s", s, run.ExcludedClasses, firstRunProblem(run))
			}
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					switch result.ClassName {
					case "IndependentTest":
						if result.Status != testreport.StatusPass {
							t.Errorf("independent test status=%s, problem=%+v", result.Status, result.Problem)
						}
					case "DependentTest":
						diagnostic := result.Problem
						text := diagnostic.ResultMessage()
						managed := strings.HasPrefix(tc.name, "managed-")
						if managed && diagnostic != nil {
							// The dependent-class message shows the underlying
							// problem. Detail preserves its Glade diagnostic code.
							text = diagnostic.Detail
						}
						if result.Status != testreport.StatusCompileError || result.Problem == nil ||
							!strings.Contains(text, tc.diagnostic) {
							t.Errorf("dependent test status=%s, problem=%+v, want %q", result.Status, result.Problem, tc.diagnostic)
						}
						if managed && result.Problem != nil &&
							(!strings.Contains(result.Problem.Message, "cedarext") ||
								!strings.Contains(result.Problem.Message, "unavailable")) {
							t.Errorf("missing package diagnostic must name the namespace and source location: %q", result.Problem.Message)
						}
					}
				}
			}
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := CompileSavedTestForRequest(context.Background(), index, p, "IndependentTest", "observes"); err != nil {
				t.Errorf("compiling independent saved test: %v", err)
			}
			wantSavedProblem := tc.reference
			if strings.HasPrefix(tc.name, "managed-") {
				wantSavedProblem = "cedarext"
			}
			if _, err := CompileSavedTestForRequest(context.Background(), index, p, "DependentTest", "observes"); err == nil ||
				!strings.Contains(err.Error(), wantSavedProblem) {
				t.Errorf("compiling dependent saved test returned %v, want a diagnostic for %q", err, wantSavedProblem)
			}
		})
	}
}

// A glade.yml `dependencies` entry maps a package name to a source path but
// gives no namespace. When that source is missing, no native capture shows
// which tests Salesforce would still run (docs/corpus/pkg-deps-capture-requests.tsv,
// pkgdeps-mapped-name-only). Glade keeps merge-base behaviour: the unattributable
// dependency_missing diagnostic makes every test in the project a compile error,
// including tests that do not reference the package.
func TestUnavailableMappedPackageKeepsEveryTestACompileError(t *testing.T) {
	const manifest = `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true,"dependencies":[{"package":"Cedar Provider"}]}]}`
	const config = "project:\n  dependencies:\n    - name: Cedar Provider\n      path: ../unavailable\n"
	const classMeta = "<ApexClass><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>"
	for _, tc := range []struct {
		name     string
		classes  map[string]string
		triggers map[string]string
		total    int
	}{
		{"class", map[string]string{
			"UnavailableCaller": "public class UnavailableCaller { public static Object create() { return new CedarUtility(); } }",
			"DependentTest":     "@IsTest private class DependentTest { @IsTest static void observes() { UnavailableCaller.create(); } }",
			"IndependentTest":   "@IsTest private class IndependentTest { @IsTest static void observes() { System.assertEquals(null, Type.forName('CedarUtility')); } }",
		}, nil, 2},
		{"trigger", map[string]string{
			"IndependentTest": `@IsTest private class IndependentTest { @IsTest static void observes() {
				Account local = new Account(Name='Local'); insert local;
				System.assertEquals(null, [SELECT Description FROM Account WHERE Id = :local.Id].Description);
			} }`,
			"CedarHelper": "public class CedarHelper { public static void apply(Account row) { row.Description = CedarUtility.value(); } }",
		}, map[string]string{
			"CedarStamp": "trigger CedarStamp on Account (before insert) { for (Account row : Trigger.new) CedarHelper.apply(row); }",
		}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "consumer")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), manifest)
			writeFile(t, filepath.Join(root, "glade.yml"), config)
			base := filepath.Join(root, "force-app/main/default")
			for name, source := range tc.classes {
				file := filepath.Join(base, "classes", name+".cls")
				writeFile(t, file, source)
				writeFile(t, file+"-meta.xml", classMeta)
			}
			for name, source := range tc.triggers {
				file := filepath.Join(base, "triggers", name+".trigger")
				writeFile(t, file, source)
				writeFile(t, file+"-meta.xml", "<ApexTrigger><apiVersion>67.0</apiVersion><status>Active</status></ApexTrigger>")
			}

			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if s := run.Summary(); s.Total != tc.total || s.CompileErrors != tc.total {
				t.Fatalf("summary=%+v, exclusions=%+v, problem=%s", s, run.ExcludedClasses, firstRunProblem(run))
			}
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					if result.Status != testreport.StatusCompileError || result.Problem == nil ||
						!strings.Contains(result.Problem.ResultMessage()+"\n"+result.Problem.Detail, "dependency_missing") {
						t.Errorf("%s status=%s, problem=%+v, want a dependency_missing compile error", result.ClassName, result.Status, result.Problem)
					}
				}
			}
		})
	}
}
