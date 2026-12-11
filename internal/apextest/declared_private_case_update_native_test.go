package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestDeclaredPrivateCaseDeployedUpdateNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/external_user_case_lead_sharing/private_database_update"
	rows := readNativeTSV(t, filepath.Join(fixture, "deployed.tsv"))
	if len(rows) != 4 {
		t.Fatalf("native deployed observations = %d, want 4", len(rows))
	}
	for i, row := range rows {
		api, mode := row["api"], row["mode"]
		t.Run(api+"/"+mode, func(t *testing.T) {
			t.Logf("NATIVE deployed private Case update internal/apextest/%s/deployed.tsv:%d deployed Apex %s", fixture, i+2, api)
			root := newDeclaredPrivateCaseProject(t, fixture, api)
			writeDeclaredPrivateCaseClass(t, root, fixture, api, "FirCaseWriter", "FirCaseWriter.cls")
			index := loadTestIndex(t, root)
			org := orgFromIndexLazy(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
			machine := runner.newMachine()
			const owned, hidden storage.ID = "500000000000123", "500000000000124"
			actor := storage.Record{Object: "User", ID: "005000000000123"}
			for id, profile := range machine.Org.Objects["Profile"].Records {
				if storage.ProfileName(profile) == "Standard User" {
					actor.Fields = map[string]storage.Value{"ProfileId": storage.IDValue(id)}
					break
				}
			}
			if actor.Fields == nil {
				t.Fatal("missing Standard User profile")
			}
			machine.Org.Objects["User"].Records[actor.ID] = actor
			cases := machine.Org.Objects["Case"].Records
			for id, owner := range map[storage.ID]storage.ID{owned: actor.ID, hidden: "005000000000124"} {
				cases[id] = storage.Record{ID: id, Object: "Case", System: storage.SystemFields{OwnerID: owner},
					Fields: map[string]storage.Value{"Subject": storage.StringValue("original"), "Status": storage.StringValue("New"), "Origin": storage.StringValue("Web")}}
			}
			machine.SetCurrentUser(actor)
			source := fmt.Sprintf("String observed = FirCaseWriter.mixed('%s', '%s', %t);", owned, hidden, mode == "atomic")
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if got := result.Vars["observed"].Text; err != nil || got != row["result"] {
				t.Errorf("deployed result = %q (%v), native %q", got, err, row["result"])
			}
			for id, side := range map[storage.ID]string{owned: "owned", hidden: "hidden"} {
				want := "original"
				if row[side+"_subject"] == "changed" {
					want = "Fir " + side + " edited"
				}
				record := machine.Org.Objects["Case"].Records[id]
				subject, _ := record.GetField("Subject")
				if subject.String != want {
					t.Errorf("saved %s Subject = %q, native %q", side, subject.String, want)
				}
			}
		})
	}
}

func TestDeclaredPrivateCaseDatabaseUpdateNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/external_user_case_lead_sharing/private_database_update"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 11 {
		t.Fatalf("native observations = %d, want 11", len(rows))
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
	if len(rows) != 11 {
		t.Fatalf("native observations = %d, want 11", len(rows))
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
