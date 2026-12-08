package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The verified C1 ledger at 8cd4ff1680aa binds probe
// remaining-42f6b599784d82e5f18a0550 to the two checked-in ValueV classes
// and the default Developer shape. Both classes use the captured source API.
// The grid transport retains the first line of the CAPTURE assertion.
func TestProductTransferRecordModeNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/load_defaults_values"
	classes := []string{"ValueV62", "ValueV67"}
	sources := make([][]byte, 0, len(classes))
	for _, class := range classes {
		body, err := os.ReadFile(filepath.Join(fixture, "project", "force-app", "main", "default", "classes", class+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		sources = append(sources, body)
	}

	file, err := os.Open(filepath.Join(fixture, "r3-transfer-record-mode-org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 || strings.Join(rows[0], "\t") != "source_api\texception_type\tmessage" {
		t.Fatalf("invalid native rows: %v", err)
	}
	for i, row := range rows[1:] {
		api := row[0]
		if api != fmt.Sprintf("%d.0", 50+i) {
			t.Fatalf("unexpected native API version %q", api)
		}
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), "{\"packageDirectories\":[{\"path\":\"force-app\",\"default\":true}],\"sourceApiVersion\":\""+api+"\"}")
			for i, class := range classes {
				path := filepath.Join(root, "force-app", "main", "default", "classes", class+".cls")
				writeFile(t, path, string(sources[i]))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"ValueV62"}, SelectedMethod: "adminMarketing", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing observation: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			message, _, _ := strings.Cut(problem.Message, "\n")
			if problem.Type != row[1] || message != row[2] {
				t.Fatalf("native=%s %q; Glade=%s %q", row[1], row[2], problem.Type, problem.Message)
			}
		})
	}
}
