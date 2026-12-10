package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestJSONWireNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/surf_json"
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	cases := strings.Split(strings.TrimSpace(read("cases.tsv")), "\n")
	if len(cases) != 9 || cases[0] != "id\troute\tfile" {
		t.Fatal("incomplete JSON wire case table")
	}
	sources := make(map[string]string, len(cases)-1)
	for _, line := range cases[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 3 || row[1] != "anonymous" || sources[row[0]] != "" {
			t.Fatalf("invalid case row %q", line)
		}
		sources[row[0]] = read(row[2])
	}
	rows := strings.Split(strings.TrimSpace(read("org.tsv")), "\n")
	if len(rows) != 1+8*19 || rows[0] != "case\tapi\troute\toutcome" {
		t.Fatal("incomplete JSON wire observations")
	}
	seen := make(map[string]bool, len(rows)-1)
	for _, line := range rows[1:] {
		row := strings.SplitN(line, "\t", 4)
		if len(row) != 4 || row[2] != "anonymous" || sources[row[0]] == "" {
			t.Fatal("invalid native row")
		}
		id, api := row[0], row[1]
		majorText, wholeVersion := strings.CutSuffix(api, ".0")
		major, err := strconv.Atoi(majorText)
		if !wholeVersion || err != nil || major < 50 || major > 68 || strconv.Itoa(major) != majorText {
			t.Fatalf("invalid native API version %q", api)
		}
		key := api + "/" + id
		if seen[key] {
			t.Fatalf("duplicate native row %s", key)
		}
		seen[key] = true
		var native string
		if err := json.Unmarshal([]byte(row[3]), &native); err != nil {
			t.Fatal(err)
		}
		t.Run(key, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			class := filepath.Join(root, "force-app/main/default/classes/JsonProbe.cls")
			writeFile(t, class, read("project/JsonProbe.cls"))
			writeFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			source := sources[id]
			analysis := sema.AnalyzeAnonymous(index, source, api)
			if want, rejected := strings.CutPrefix(native, "COMPILE|"); rejected {
				if !analysis.HasErrors() || len(analysis.Diagnostics) != 1 || analysis.Diagnostics[0].NativeMessage != want {
					t.Fatalf("native compile error %q, Glade diagnostics %v", want, analysis.Diagnostics)
				}
				return
			}
			if analysis.HasErrors() {
				t.Fatal(analysis.Diagnostics)
			}
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			org.APIVersion = "68.0" // Runtime REST version captured in the queried record URL.
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			want := jsonWireObservations(t, strings.Split(native, "\n"))
			got := jsonWireObservations(t, result.Debug)
			if len(got) != len(want) {
				t.Errorf("native captured %d observations, Glade emitted %d", len(want), len(got))
			}
			for _, nativeLine := range strings.Split(native, "\n") {
				label, _, _ := strings.Cut(strings.TrimPrefix(nativeLine, "OBS|"), "=")
				t.Run(label, func(t *testing.T) {
					actual, ok := got[label]
					if label == "id" || label == "queried" {
						actual = jsonWireRecordID.ReplaceAllString(actual, "<id>")
					}
					if !ok || actual != want[label] {
						t.Errorf("native=%s Glade=%s (present=%t)", strconv.Quote(want[label]), strconv.Quote(actual), ok)
					}
				})
			}
		})
	}
}

var jsonWireRecordID = regexp.MustCompile(`(?:001|003)[[:alnum:]]{12}(?:[[:alnum:]]{3})?`)

func jsonWireObservations(t *testing.T, lines []string) map[string]string {
	t.Helper()
	rows := make(map[string]string, len(lines))
	for _, line := range lines {
		payload, ok := strings.CutPrefix(line, "OBS|")
		if !ok {
			continue
		}
		label, value, ok := strings.Cut(payload, "=")
		if _, exists := rows[label]; !ok || label == "" || exists {
			t.Fatalf("invalid or duplicate observation label %q", label)
		}
		rows[label] = value
	}
	return rows
}
