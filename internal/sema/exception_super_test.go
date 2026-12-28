package sema

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// NATIVE internal/apextest/testdata/conformance/exception-own-message/open-org.tsv:2-9 istest 50,62,67,68
func TestExceptionSuperStringNativeConformance(t *testing.T) {
	const dir = "../apextest/testdata/conformance/exception-own-message/"
	data, err := os.ReadFile(dir + "open-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ ID, Source string }
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	table, err := os.ReadFile(dir + "open-org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, line := range strings.Split(strings.TrimSpace(string(table)), "\n")[1:] {
		row := strings.Split(line, "\t")
		if row[3] != "false" {
			continue
		}
		for _, c := range cases {
			if c.ID != row[0] {
				continue
			}
			count++
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{c.ID + ".cls": c.Source}, row[1])
			if len(result.Diagnostics) != 1 || c.ID+": "+semaNativeDiagnosticText(result.Diagnostics[0]) != row[4] {
				t.Errorf("%s/%s: want %q, got %+v", c.ID, row[1], row[4], result.Diagnostics)
			}
		}
	}
	if count != 8 {
		t.Errorf("got %d refused deployments", count)
	}
}
