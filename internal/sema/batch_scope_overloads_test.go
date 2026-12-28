package sema

import (
	"os"
	"strings"
	"testing"
)

// NATIVE batch_two_execute_methods/org.tsv:2-5,10-37,62-65
func TestBatchScopeOverloadsNativeConformance(t *testing.T) {
	const dir = "../apextest/testdata/conformance/batch_two_execute_methods/"
	raw, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		row := strings.Split(line, "\t")
		name := strings.TrimSuffix(row[0], "T.run")
		switch name {
		case "BatAccountContact", "BatContactAccount", "BatAccountsACS", "BatAccountsASC", "BatAccountsCAS", "BatAccountsCSA", "BatAccountsSAC", "BatAccountsSCA", "BatContactsOnlyAccount":
		default:
			continue
		}
		count++
		files := map[string]string{}
		for _, cls := range []string{name, "BatRun"} {
			code, err := os.ReadFile(dir + "force-app/main/default/classes/" + cls + ".cls")
			if err != nil {
				t.Fatal(err)
			}
			files[cls+".cls"] = string(code)
		}
		result := analyzeDeclarationProjectWithAPIVersion(t, files, row[1])
		if row[3] == "true" {
			if result.HasErrors() {
				t.Errorf("%s/%s: %+v", name, row[1], result.Diagnostics)
			}
			continue
		}
		if !result.HasErrors() || len(result.Diagnostics) != 1 || result.Diagnostics[0].Message != strings.TrimPrefix(row[5], "1:14 ") {
			t.Errorf("%s/%s: want %s, got %+v", name, row[1], row[5], result.Diagnostics)
		}
	}
	if count != 36 {
		t.Errorf("read %d rows, want 36", count)
	}
}
