package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJSONOwnerDiscriminatorNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/json-owner-discriminator"
	readTSV := func(name string) [][]string {
		t.Helper()
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		r := csv.NewReader(f)
		r.Comma = '\t'
		records, err := r.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return records
	}
	cases := map[string][]string{}
	for _, row := range readTSV("cases.tsv")[1:] {
		cases[row[0]] = row
	}
	rows := readTSV("org.tsv")
	if len(rows) != 49 || len(cases) != 12 {
		t.Fatal("incomplete native matrix")
	}
	// The original 48 rows are native captures. Additional versions below
	// exercise the general rule inferred from those unchanged samples.
	for api := 50; api <= 68; api++ {
		if api == 50 || api == 58 || api == 62 || api == 68 {
			continue
		}
		for _, captured := range rows[1:] {
			if captured[1] == "50.0" {
				extrapolated := append([]string(nil), captured...)
				extrapolated[1] = fmt.Sprintf("%d.0", api)
				rows = append(rows, extrapolated)
			}
		}
	}
	for _, row := range rows[1:] {
		row := row
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			c := cases[row[0]]
			if len(c) != 5 || row[2] != "istest" {
				t.Fatal("invalid route")
			}
			source, err := os.ReadFile(filepath.Join(dir, c[2]))
			if err != nil {
				t.Fatal(err)
			}
			class, method, ok := strings.Cut(c[3], ".")
			if !ok {
				t.Fatal("invalid method")
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+row[1]+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			var expected []struct {
				ExceptionType string `json:"exception_type"`
				Message       string `json:"message"`
				Method        string `json:"method"`
				Status        string `json:"status"`
			}
			if err := json.Unmarshal([]byte(row[3]), &expected); err != nil || len(expected) != 1 || expected[0].Status != "fail" || expected[0].Method != method {
				t.Fatalf("invalid native observation: %v", err)
			}
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("invalid Glade report: %+v", run)
			}
			got := run.Suites[0].Cases[0]
			if got.Status != "fail" || got.Problem == nil {
				t.Fatalf("native failed; Glade: %+v", got)
			}
			if got.Problem.Type != expected[0].ExceptionType || got.Problem.Message != expected[0].Message {
				t.Fatalf("native %s: %s; Glade %s: %s", expected[0].ExceptionType, expected[0].Message, got.Problem.Type, got.Problem.Message)
			}

		})
	}
}
