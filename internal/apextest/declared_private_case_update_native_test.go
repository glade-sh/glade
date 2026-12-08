package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestDeclaredPrivateCaseDatabaseUpdateNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/external_user_case_lead_sharing/private_database_update"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 2 {
		t.Fatalf("native observations = %d, want 2", len(rows))
	}
	for _, row := range rows {
		api := row["api"]
		t.Run(api, func(t *testing.T) {
			root := newDeclaredPrivateCaseProject(t, fixture, api)
			writeDeclaredPrivateCaseClass(t, root, fixture, api, "FirCaseWriter", "FirCaseWriter.cls")
			writeDeclaredPrivateCaseClass(t, root, fixture, api, "PrivateCaseMixedTest", "mixed.istest.cls")
			problem := runDeclaredPrivateCaseUpdate(t, root, "PrivateCaseMixedTest")
			if got := strings.TrimPrefix(problem.Message, "Assertion Failed: "); got != row["outcome"] {
				t.Errorf("Glade = %q, native = %q", got, row["outcome"])
			}
		})
	}
}

func TestDeclaredPrivateCaseStatementUpdateNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/external_user_case_lead_sharing/private_statement_update"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 7 {
		t.Fatalf("native observations = %d, want 7", len(rows))
	}
	for _, row := range rows {
		api := row["api"]
		t.Run(api, func(t *testing.T) {
			root := newDeclaredPrivateCaseProject(t, fixture, api)
			writeDeclaredPrivateCaseClass(t, root, fixture, api, "PrivateCaseStandardTest", "standard.istest.cls")
			writeDeclaredPrivateCaseClass(t, root, fixture, api, "PrivateCaseRestrictedTest", "restricted.istest.cls")
			problem := runDeclaredPrivateCaseUpdate(t, root, "PrivateCaseStandardTest")
			if got := strings.TrimPrefix(problem.Message, "Assertion Failed: "); got != row["outcome"] {
				t.Errorf("Glade = %q, native = %q", got, row["outcome"])
			}
			problem = runDeclaredPrivateCaseUpdate(t, root, "PrivateCaseRestrictedTest")
			if strings.TrimPrefix(problem.Type, "System.") != "SecurityException" || problem.Message != "Access to entity 'Case' denied" {
				t.Errorf("restricted user update = %s: %s, want Case object permission denial", problem.Type, problem.Message)
			}
		})
	}
}

func newDeclaredPrivateCaseProject(t *testing.T, fixture, api string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	copyTree(t, filepath.Join(fixture, "Case.object-meta.xml"), filepath.Join(root, "force-app/main/default/objects/Case/Case.object-meta.xml"), api)
	return root
}

func writeDeclaredPrivateCaseClass(t *testing.T, root, fixture, api, class, filename string) {
	t.Helper()
	source, err := os.ReadFile(filepath.Join(fixture, filename))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	writeFile(t, path, strings.ReplaceAll(string(source), "class CLASS", "class "+class))
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
}

func runDeclaredPrivateCaseUpdate(t *testing.T, root, class string) *testreport.Problem {
	t.Helper()
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: "runProbe", NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
		t.Fatalf("expected one native observation, got %+v", run.Summary())
	}
	return run.Suites[0].Cases[0].Problem
}
