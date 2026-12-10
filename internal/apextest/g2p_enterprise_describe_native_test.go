package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestG2PEnterpriseDescribeNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_enterprise_describe"
	const table = fixture + "/org.tsv"
	rows := readNativeTSV(t, table)
	if len(rows) != 19 {
		t.Fatalf("expected one saved Enterprise test at each API 50–68, got %d", len(rows))
	}
	for i, row := range rows {
		api := fmt.Sprintf("%d.0", 50+i)
		t.Run(api, func(t *testing.T) {
			if row["ledger_row"] != "1602" || row["api"] != api || row["route"] != "saved-test" || row["case"] != "describe" {
				t.Fatalf("unexpected capture row at line %d", i+2)
			}
			root := t.TempDir()
			copyTree(t, filepath.Join(fixture, "project"), root, api)
			index := loadTestIndex(t, root)
			report := Run(index, Options{SelectedClasses: []string{"EnterpriseDescribeTest"}, NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("missing saved test: %+v", report.Summary())
			}
			test := report.Suites[0].Cases[0]
			if test.MethodName != "describe" || test.Problem == nil || test.Problem.Type != "System.AssertException" {
				t.Fatalf("expected assertion carrying the four observations, got %+v", test)
			}
			cite := fmt.Sprintf("NATIVE Enterprise app/module describe internal/apextest/%s:%d saved-test %s", table, i+2, api)
			t.Log(cite)
			outcome, ok := strings.CutPrefix(test.Problem.Message, "Assertion Failed: V060OBS|")
			if !ok || outcome != row["outcome"] {
				t.Errorf("%s: Salesforce %q, Glade %q", cite, row["outcome"], test.Problem.Message)
			}
		})
	}
}
