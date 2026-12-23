package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// The saved probes record the child before and after a stale update. The
// anonymous probe records which validation wins for each SYSTEM_MODE overload.
// The captures support ledger entries 991–1002. Entry 993 has no captured row.
func TestNativeSOQLImplicitLookupPopulation(t *testing.T) {
	const dir = "testdata/conformance/g2p_soql_implicit_lookup"
	cases := readReleaseGateTSV(t, filepath.Join(dir, "cases.tsv"), "id,route,file,api")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	var classes []string
	for _, c := range cases {
		if c[1] == "istest" {
			classes = append(classes, c[0])
		}
	}
	apis := nativeAPIs50Through68()
	if len(classes) != 31 || len(cases) != 32 || len(rows) != len(cases)*len(apis) {
		t.Fatalf("incomplete capture: %d saved classes, %d cases, %d observations", len(classes), len(cases), len(rows))
	}
	lines := make(map[[2]string]int, len(rows))
	for i, row := range rows {
		key := [2]string{row[0], row[1]}
		if _, exists := lines[key]; exists {
			t.Fatalf("duplicate observation for %v", key)
		}
		lines[key] = i + 2
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			root := g2p037Project(t, filepath.Join(dir, "source"), api)
			report := Run(loadTestIndex(t, root), Options{SelectedClasses: classes, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			observed := make(map[string]string, len(classes))
			for _, suite := range report.Suites {
				if len(suite.Cases) != 1 || suite.Cases[0].MethodName != "probe" {
					t.Fatalf("expected one probe in %s", suite.Name)
				}
				c := suite.Cases[0]
				if _, duplicate := observed[c.ClassName]; duplicate {
					t.Fatalf("duplicate result for %s", c.ClassName)
				}
				got := "probe=" + string(c.Status)
				if c.Status == testreport.StatusFail && c.Problem != nil {
					// The saved-test capture strips trailing spaces from the message.
					got = "probe=Fail " + c.Problem.Type + ": " + strings.TrimRight(c.Problem.Message, " ")
				}
				observed[c.ClassName] = got
			}
			if len(observed) != len(classes) {
				t.Fatalf("got %d saved results, want %d", len(observed), len(classes))
			}
			for _, c := range cases {
				t.Run(c[0], func(t *testing.T) {
					line := lines[[2]string{c[0], api}]
					if line == 0 {
						t.Fatal("missing native observation")
					}
					row := rows[line-2]
					if row[2] != c[1] {
						t.Fatalf("unexpected route %q at org.tsv:%d", row[2], line)
					}
					got := observed[c[0]]
					switch row[2] {
					case "istest":
						if row[3] != "true" || row[4] != "Failed" || row[6] != api {
							t.Fatalf("expected saved assertion at org.tsv:%d", line)
						}
					case "anonymous":
						if row[3] != "True" || row[4] != "False" {
							t.Fatalf("expected anonymous assertion at org.tsv:%d", line)
						}
						got = anonymousLookupObservation(t, filepath.Join(dir, c[2]), api)
					default:
						t.Fatalf("unexpected route %q", row[2])
					}
					if got != row[5] {
						t.Errorf("NATIVE %s %s/org.tsv:%d %s %s\nSalesforce %q\nGlade      %q", c[0], dir, line, row[2], api, row[5], got)
					}
				})
			}
		})
	}
}

func anonymousLookupObservation(t *testing.T, path, api string) string {
	t.Helper()
	return anonymousProjectObservation(t, path, api, typesys.Index{})
}

// anonymousProjectObservation runs an anonymous block, with the methods and
// classes it declares, beside the saved classes of the index.
func anonymousProjectObservation(t *testing.T, path, api string, index typesys.Index) string {
	t.Helper()
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := PrepareAnonymousSource(string(source), index, api)
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	program, err := vm.CompileAnonymousWithOptions(prepared.Body, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.APIVersion = api
	for _, name := range []string{"Account", "Contact", "Opportunity", "Product2", "Pricebook2", "PricebookEntry", "OpportunityLineItem", "OpportunityContactRole", "Attachment"} {
		storage.EnsureStandardObject(&org, name)
	}
	seedL1Record(&org, "Pricebook2", "01s000000000001", map[string]storage.Value{
		"Name": storage.StringValue("Standard Price Book"), "IsActive": storage.BooleanValue(true), "IsStandard": storage.BooleanValue(true),
	})
	machine := vm.New(nil)
	if len(index.Types) > 0 {
		machine = newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org}).newMachine()
	} else {
		machine.SetOrg(&org)
	}
	if err := prepared.RegisterRuntime(machine); err != nil {
		t.Fatal(err)
	}
	_, err = machine.Execute(program)
	var exception *vm.RuntimeError
	if !errors.As(err, &exception) {
		t.Fatalf("expected an Apex assertion, got %v", err)
	}
	return exception.Type + ": " + exception.ExceptionMessage()
}
