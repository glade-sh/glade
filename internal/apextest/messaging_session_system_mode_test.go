package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestSystemModeMessagingSessionRequiredFields(t *testing.T) {
	const table = "testdata/conformance/g2p_session_system_mode/org.tsv"
	rows, err := readTSV(table)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+19*3 {
		t.Fatalf("expected three native results per API, got %d results", len(rows)-1)
	}
	const fixture = "testdata/conformance/g2p_dml_references/MessagingSessionSystemModeTest.cls"
	body := readTestFile(t, filepath.FromSlash(fixture))
	files := map[string]string{
		"config/project-scratch-def.json": readTestFile(t, "testdata/conformance/nulls_order_workplan_messaging/scratch-def.json"),
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			class := fmt.Sprintf("SessionRequiredProbe%d", major)
			source := strings.ReplaceAll(body, "MessagingSessionSystemModeTest", class)
			if major < 57 {
				source = strings.ReplaceAll(source, ", AccessLevel.SYSTEM_MODE", "")
			}
			result := Run(flowRefsIndex(t, api, map[string]string{class: source}, files), Options{
				SelectedClasses: []string{class}, Parallelism: 1, NoDiskCache: true,
			})
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 3 {
				t.Fatalf("expected three saved test results: %+v", result.Summary())
			}
			offset := 1 + 3*(major-50)
			got := map[string]testreport.Case{}
			for _, entry := range result.Suites[0].Cases {
				got[entry.MethodName] = entry
			}
			for j, method := range []string{"emptySession", "statusOnly", "validAccount"} {
				row := rows[offset+j]
				if len(row) != 4 || row[0] != api || row[1] != "istest" || row[2] != method {
					t.Fatalf("invalid native row %d", offset+j+1)
				}
				t.Run(fmt.Sprintf("NATIVE %s %s:%d istest %s", method, table, offset+j+1, api), func(t *testing.T) {
					entry := got[method]
					if entry.Status != testreport.StatusFail || entry.Problem == nil || entry.Problem.Type != "System.AssertException" {
						t.Fatalf("missing native observation assertion: %s, %+v", entry.Status, entry.Problem)
					}
					if want := "Assertion Failed: CAPTURE|" + row[3]; entry.Problem.Message != want {
						t.Fatalf("Glade %q, Salesforce %q", entry.Problem.Message, want)
					}
				})
			}
		})
	}
}
