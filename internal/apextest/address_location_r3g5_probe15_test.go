package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestAddressLocationR3G5Probe15NativeConformance(t *testing.T) {
	const source = `SObject parcel = (Schema.Address) JSON.deserialize('{"attributes":{"type":"Address"},"City":"Brackenford"}', Schema.Address.class);
	return (String)parcel.get(Schema.Address.City);`
	testAddressLocationR3G5Runtime(t, "15", source, func(t *testing.T, expected map[string]json.RawMessage) string {
		t.Helper()
		var writes []string
		if err := json.Unmarshal(expected["Brackenford"], &writes); err != nil || len(writes) == 0 {
			t.Fatalf("invalid captured Address writes: %v", err)
		}
		return writes[0]
	})
}

func testAddressLocationR3G5Runtime(t *testing.T, probe, body string, native func(*testing.T, map[string]json.RawMessage) string) {
	t.Helper()
	fixture := filepath.Join("testdata/conformance/address_location_review", "r3g5-"+probe)
	for _, row := range readAddressLocationR3G5Rows(t, fixture) {
		t.Run(row[1]+"/"+row[2], func(t *testing.T) {
			root := newAddressLocationR3G5Project(t, row[1])
			source := "String observation;\n" + strings.ReplaceAll(body, "return ", "observation = ")
			if row[2] == "saved" {
				writeAddressLocationR3G5Class(t, root, row[1], body)
				source = "String observation = NeighborAddressProbe.observe();"
			}
			index := loadTestIndex(t, root)
			if diagnostics := sema.Analyze(index); diagnostics.HasErrors() {
				t.Fatal(diagnostics.Diagnostics)
			}
			if diagnostics := sema.AnalyzeAnonymous(index, source, row[1]); diagnostics.HasErrors() {
				t.Fatal(diagnostics.Diagnostics)
			}
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: row[1]})
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			org.APIVersion = row[1]
			storage.EnsureStandardObject(&org, "Address")
			storage.EnsureStandardObject(&org, "Location")
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			var expected map[string]json.RawMessage
			if err := json.Unmarshal([]byte(row[5]), &expected); err != nil {
				t.Fatalf("invalid native observation %q: %v", row[5], err)
			}
			if got, want := result.Vars["observation"].Text, native(t, expected); got != want {
				t.Fatalf("Glade %q, native %q", got, want)
			}
		})
	}
}

func readAddressLocationR3G5Rows(t *testing.T, fixture string) [][]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) < 2 {
		t.Fatal("missing Address native observations")
	}
	var rows [][]string
	for _, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 9 {
			t.Fatalf("invalid native row: %q", line)
		}
		rows = append(rows, row)
	}
	return rows
}

func newAddressLocationR3G5Project(t *testing.T, api string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), "{\"sourceApiVersion\":\""+api+"\",\"packageDirectories\":[{\"path\":\"force-app\",\"default\":true}]}")
	if err := os.MkdirAll(filepath.Join(root, "force-app"), 0755); err != nil {
		t.Fatal(err)
	}
	return root
}

func writeAddressLocationR3G5Class(t *testing.T, root, api, body string) {
	t.Helper()
	path := filepath.Join(root, "force-app/main/default/classes/NeighborAddressProbe.cls")
	writeFile(t, path, "public class NeighborAddressProbe { public static String observe() {\n"+body+"\n} }")
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
}
