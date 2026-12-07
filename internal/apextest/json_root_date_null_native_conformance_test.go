package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestJSONRootDateNullNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/json-root-date-null"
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
	if len(rows) != 9 || len(cases) != 2 {
		t.Fatal("incomplete native matrix")
	}
	// The original eight rows are native captures. Additional versions below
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
			var debug []string
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1, debugSink: func(_, _ string, lines []string) { debug = append([]string(nil), lines...) }})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Status != "pass" {
				t.Fatalf("native passed; Glade report: %+v", run)
			}
			var expected []struct {
				Debug  []string `json:"debug"`
				Status string   `json:"status"`
			}
			if err := json.Unmarshal([]byte(row[3]), &expected); err != nil || len(expected) != 1 || expected[0].Status != "pass" {
				t.Fatalf("invalid native row: %v", err)
			}
			for i := range expected[0].Debug {
				expected[0].Debug[i] = html.UnescapeString(expected[0].Debug[i])
			}
			if !reflect.DeepEqual(debug, expected[0].Debug) {
				t.Fatalf("native %q; Glade %q", expected[0].Debug, debug)
			}
		})
	}
}

func TestJSONRootDateNullSavedNativeConformance(t *testing.T) {
	const source = `@IsTest private class DateNullTest {
    @IsTest static void probe() {
        try {
            JSON.deserialize('null', Date.class);
            System.assert(false, 'Expected root Date null to fail');
        } catch (System.JSONException e) {
            System.assertEquals('System.JSONException', e.getTypeName());
            System.assertEquals('Invalid format: "null"', e.getMessage());
        }
    }
}`
	for _, api := range []string{"50.0", "58.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			runVMCoreSavedTest(t, "DateNullTest.cls", []byte(source), nil, api, vmCoreNativeObservation{Status: "pass", Method: "probe"})
		})
	}
}
