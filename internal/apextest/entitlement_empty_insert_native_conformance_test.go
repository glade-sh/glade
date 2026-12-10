package apextest

import (
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// Compare the Entitlement projection of each captured saved-test observation.
func TestEntitlementEmptyInsertNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/entitlement-empty-insert"
	read := func(name string) [][]string {
		t.Helper()
		f, err := os.Open(filepath.Join(dir, name))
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
		return rows[1:]
	}
	cases := map[string][]string{}
	for _, r := range read("cases.tsv") {
		cases[r[0]] = r
	}
	rows := read("org.tsv")
	if len(rows) != 57 {
		t.Fatalf("native row count %d", len(rows))
	}
	projection := func(s string) any {
		t.Helper()
		s = html.UnescapeString(s)
		if b, e := base64.StdEncoding.DecodeString(s); e == nil {
			s = string(b)
		}
		_, v, ok := strings.Cut(s, "OBSERVED|capture|")
		if !ok {
			t.Fatalf("missing observation: %q", s)
		}
		var data map[string]any
		if err := json.Unmarshal([]byte(v), &data); err != nil {
			t.Fatal(err)
		}
		return data["Entitlement.dml"]
	}
	for _, row := range rows {
		row := row
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			c, ok := cases[row[0]]
			if !ok || row[2] != "istest" {
				t.Fatal("unknown route or source")
			}
			var captured []struct {
				Debug  []string `json:"debug"`
				Status string   `json:"status"`
			}
			if err := json.Unmarshal([]byte(row[3]), &captured); err != nil || len(captured) != 1 || captured[0].Status != "pass" || len(captured[0].Debug) != 1 {
				t.Fatalf("invalid native row: %v", err)
			}
			want := projection(captured[0].Debug[0])
			source, err := os.ReadFile(filepath.Join(dir, c[2]))
			if err != nil {
				t.Fatal(err)
			}
			class, method, ok := strings.Cut(c[3], ".")
			if !ok {
				t.Fatal("missing method")
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			org := orgFromIndex(index)
			org.APIVersion = row[1]
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			selected := Discover(index, Options{SelectedClasses: []string{class}, SelectedMethod: method})
			if len(selected) != 1 {
				t.Fatalf("selected %d", len(selected))
			}
			methods, me := compileTestMethods(selected)
			programs, pe := compileTestInvokePrograms(selected)
			key := testCaseKey(selected[0])
			if me[key] != nil || pe[key] != nil {
				t.Fatal(me[key], pe[key])
			}
			machine := runner.newMachine()
			if err := machine.RegisterMethod(methods[key]); err != nil {
				t.Fatal(err)
			}
			machine.EnableTestContext()
			result, err := machine.ExecuteInClass(programs[key], class)
			if err != nil || len(result.Debug) != 1 {
				t.Fatalf("execution: %v debug %v", err, result.Debug)
			}
			got := projection(result.Debug[0])
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native %v; Glade %v", want, got)
			}
		})
	}
}
