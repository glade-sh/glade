package gladecli

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestApprovalSubmitMissingProcessNativeConformance(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	family := "../apextest/testdata/conformance/approval_submission"
	fixture := filepath.Join(family, "empty_account")
	probe, err := os.ReadFile(filepath.Join(fixture, "submit.apex"))
	if err != nil {
		t.Fatal(err)
	}
	const activeProcess = "force-app/main/default/approvalProcesses/Account.Owned_Active.approvalProcess-meta.xml"
	control, err := os.ReadFile(filepath.Join(family, "project", activeProcess))
	if err != nil {
		t.Fatal(err)
	}
	rows := readSemaNativeTSV(t, fixture, "org.tsv")
	if len(rows) != 181 || strings.Join(rows[0], " ") != "api route lookup mode definitions envelope status instances workitems steps" {
		t.Fatal("incomplete approval submission capture")
	}
	// Each probe submits six distinct records in scalar and singleton-list order.
	expected := map[string][]string{}
	for _, row := range rows[1:] {
		group := strings.Join(row[:3], "/")
		expected[group] = append(expected[group], strings.Join(row[2:], "|"))
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		for _, route := range []string{"anonymous", "istest"} {
			for _, lookup := range []string{"default", "unknown", "active", "foreign_name", "foreign_id"} {
				group := strings.Join([]string{api, route, lookup}, "/")
				t.Run(group, func(t *testing.T) {
					want := expected[group]
					if len(want) != 6 {
						t.Fatalf("got %d native rows, want 6", len(want))
					}
					root := t.TempDir()
					writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
					if lookup == "active" || lookup == "foreign_name" || lookup == "foreign_id" {
						writeTestFile(t, filepath.Join(root, activeProcess), string(control))
					}
					source := "String lookup = '" + lookup + "';\n" + string(probe) +
						"\nSystem.assertEquals('" + strings.Join(want, ";") + "', String.join(observed, ';'));"
					if route == "anonymous" {
						if err := runExec(context.Background(), []string{"--project", root, source}, io.Discard); err != nil {
							t.Fatal(err)
						}
						return
					}
					const class = "MissingApprovalProcessTest"
					path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
					writeTestFile(t, path, "@IsTest private class "+class+" { @IsTest static void observe() {\n"+source+"\n} }")
					writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
					result := runSemaNativeTest(t, root, class, 0)
					if result.MethodName != "observe" || result.Status != testreport.StatusPass {
						t.Fatalf("unexpected approval test result: %+v", result)
					}
				})
			}
		}
	}
}
