package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestMessagingSessionSystemModeNative(t *testing.T) {
	const dir = "testdata/conformance/g2p_messaging_session_system_mode"
	const table = dir + "/org.tsv"
	const template = "MessagingSessionSystemModeTest"
	rows, err := readTSV(table)
	if err != nil || len(rows) != 58 || strings.Join(rows[0], ",") != "api,route,method,observation" {
		t.Fatalf("invalid native matrix: %d rows, %v", len(rows), err)
	}
	source, err := os.ReadFile("testdata/conformance/g2p_dml_references/" + template + ".cls")
	if err != nil {
		t.Fatal(err)
	}
	scratch, err := os.ReadFile("testdata/conformance/nulls_order_messaging_conversation_boundary/scratch-def.json")
	if err != nil {
		t.Fatal(err)
	}
	methods := []string{"emptySession", "statusOnly", "validAccount"}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			class := fmt.Sprintf("MessagingSessionMode%d", version)
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(scratch))
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, strings.ReplaceAll(string(source), template, class))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != len(methods) {
				t.Fatalf("unexpected test selection: %+v", report.Summary())
			}
			for i, method := range methods {
				line := 2 + (version-50)*len(methods) + i
				row := rows[line-1]
				if len(row) != 4 || row[0] != api || row[1] != "istest-system-mode" || row[2] != method {
					t.Fatalf("unexpected %s:%d %q", table, line, row)
				}
				t.Run(method, func(t *testing.T) {
					t.Logf("NATIVE %s internal/apextest/%s:%d %s %s", method, table, line, row[1], api)
					for _, result := range report.Suites[0].Cases {
						if result.MethodName != method {
							continue
						}
						if result.Status != testreport.StatusFail || result.Problem == nil ||
							result.Problem.Type != "System.AssertException" || result.Problem.Message != "Assertion Failed: CAPTURE|"+row[3] {
							t.Fatalf("Salesforce %q, Glade %s %+v", row[3], result.Status, result.Problem)
						}
						return
					}
					t.Fatal("missing selected method")
				})
			}
		})
	}
}
