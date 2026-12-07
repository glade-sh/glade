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

func TestEmailErrorJSONOrderNativeConformance(t *testing.T) {
	runEmailNativeRows(t, "email-error-json-order", 40)
}

func runEmailNativeRows(t *testing.T, family string, count int) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	readTSV := func(name string) [][]string {
		t.Helper()
		file, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		reader := csv.NewReader(file)
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows[1:]
	}

	cases := make(map[string][]string)
	for _, row := range readTSV("cases.tsv") {
		cases[row[0]] = row
	}
	rows := readTSV("org.tsv")
	if len(rows) != count {
		t.Fatalf("loaded %d native rows, want %d", len(rows), count)
	}
	// Use the unchanged floor observations to check Glade at unmeasured APIs.
	// Repeated captures still replay at their original versions.
	captured := make(map[[2]string]bool, len(rows))
	for _, row := range rows {
		captured[[2]string{row[0], row[1]}] = true
	}
	for _, row := range rows {
		if row[1] != "50.0" || strings.Contains(row[0], "-repeat-") {
			continue
		}
		for major := 51; major <= 68; major++ {
			api := fmt.Sprintf("%d.0", major)
			if !captured[[2]string{row[0], api}] {
				rows = append(rows, []string{row[0], api, row[2], row[3]})
			}
		}
	}
	for _, row := range rows {
		id, api, route, observation := row[0], row[1], row[2], row[3]
		t.Run(fmt.Sprintf("%s/%s", id, api), func(t *testing.T) {
			probe, ok := cases[id]
			if !ok || route != "istest" || probe[1] != route {
				t.Fatal("invalid case or route")
			}
			class, method, ok := strings.Cut(probe[3], ".")
			if !ok {
				t.Fatal("invalid selected method")
			}
			var want []struct {
				Type    string `json:"exception_type"`
				Message string `json:"message"`
				Method  string `json:"method"`
				Status  string `json:"status"`
			}
			if err := json.Unmarshal([]byte(observation), &want); err != nil || len(want) != 1 || want[0].Status != "fail" || want[0].Method != method {
				t.Fatalf("invalid native observation: %v", err)
			}
			source, err := os.ReadFile(filepath.Join(dir, probe[2]))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("missing selected test observation: %+v", run)
			}
			got := run.Suites[0].Cases[0]
			if got.Status != "fail" || got.Problem == nil {
				t.Fatalf("missing native failure: %+v", got)
			}
			if actual := maskGapIDs(got.Problem.Message); got.Problem.Type != want[0].Type || actual != want[0].Message {
				t.Errorf("Glade %s: %s\nnative %s: %s", got.Problem.Type, actual, want[0].Type, want[0].Message)
			}
		})
	}
}
