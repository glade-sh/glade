package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"testing"
)

// The native Knowledge rows were captured through REST describe and query.
// Saved Apex probes have their own fixture and replay.
func TestKnowledgeVersionFieldsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/knowledge_version_fields/"
	f, err := os.Open(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	apis := map[string]bool{}
	describe := map[string][]string{}
	soql := map[string][]string{}
	for _, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("bad knowledge_version_fields row %q", row)
		}
		apis[row[0]] = true
		switch row[1] {
		case "describe":
			if row[3] != "true" && row[3] != "false" {
				t.Fatalf("bad describe result %q", row)
			}
			describe[row[0]] = append(describe[row[0]], row[2]+":"+row[3])
		case "soql":
			soql[row[0]] = append(soql[row[0]], row[2]+":"+row[3])
		default:
			t.Fatalf("unrecognized route %q", row)
		}
	}
	if len(apis) == 0 {
		t.Fatal("no native rows")
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		if !apis[api] || len(describe[api])+len(soql[api]) == 0 {
			t.Fatalf("missing REST evidence for %s", api)
		}
	}
}
