package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestNullsOrderLookupInsertNativeConformance(t *testing.T) {
	rows := nullsOrderRows(t)
	for _, probe := range []struct {
		class, method, object string
		fields                []string
	}{
		{"NullProbe67_04", "m02", "FinanceTransaction", []string{"AccountId", "LegalEntityId"}},
		{"NullProbe67_05", "m09", "Order", []string{"AccountId", "ContractId"}},
	} {
		t.Run(probe.object, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
			classes := filepath.Join("force-app", "main", "default", "classes")
			for _, class := range []string{"NullCore67", probe.class} {
				for _, suffix := range []string{".cls", ".cls-meta.xml"} {
					path := filepath.Join(classes, class+suffix)
					body := readFixtureFile(t, filepath.Join(nullsOrderStandardLookupsFixture, "project", path))
					writeFile(t, filepath.Join(root, path), body)
				}
			}
			index := loadTestIndex(t, root)
			run := Run(index, Options{
				SelectedClasses: []string{probe.class},
				SelectedMethod:  probe.method,
				NoDiskCache:     true,
				Parallelism:     1,
			})
			var observations map[string]map[string]any
			for _, suite := range run.Suites {
				for _, tc := range suite.Cases {
					if tc.MethodName != probe.method || tc.Problem == nil {
						continue
					}
					_, capture, ok := strings.Cut(tc.Problem.Message, "CAPTURE|"+probe.object+"|")
					if !ok {
						t.Fatal(tc.Problem.Message)
					}
					if err := json.Unmarshal([]byte(strings.TrimSpace(capture)), &observations); err != nil {
						t.Fatal(err)
					}
				}
			}
			if observations == nil {
				t.Fatalf("missing capture for %s.%s", probe.class, probe.method)
			}
			for _, field := range probe.fields {
				var want string
				for _, row := range rows {
					if row.api == "67.0" && row.object == probe.object && row.field == field && row.source == "generic" {
						want, _ = row.observation["skip"].(string)
						break
					}
				}
				if want == "" {
					t.Fatalf("missing native observation for %s", field)
				}
				if got := observations[field]["skip"]; got != want {
					t.Errorf("%s: got %q, want %q", field, got, want)
				}
			}
		})
	}
}

// The native matrix uses the same Schema constructor as the lookup probes.
// An unset required field distinguishes validation from a constructor default
// that is actually sent through the saved-class access check.
func TestNullsOrderLookupInsertDefaultsNativeConformance(t *testing.T) {
	rows, err := readTypeNamePinRowsForApextest("testdata/conformance/nulls_order_lookup_insert_defaults/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	org := StandardOrgSeed()
	runner := newConformanceRunner(t, typesys.Index{}, conformanceRunnerOptions{Org: &org})
	for _, row := range rows[1:] {
		api, route, object, defaults, list := row[0], row[1], row[2], row[3], row[4]
		field, loaded, message, status, denied := row[5], row[6], row[7], row[8], row[9]
		if denied == "-" {
			denied = ""
		}
		t.Run(fmt.Sprintf("%s/%s/%s/defaults=%s/list=%s", api, route, object, defaults, list), func(t *testing.T) {
			operand := "record"
			if list == "true" {
				operand = "new List<SObject>{record}"
			}
			setup := ""
			if object == "Order" {
				setup = "record.put('EffectiveDate', Date.newInstance(2026, 1, 1)); record.put('Status', 'Draft');"
			}
			source := fmt.Sprintf(`
SObject record = %s.SObjectType.newSObject(null, %s);
System.assertEquals(%s, record.get('%s'));
%s
Boolean rejected = false;
try {
	insert %s;
} catch (DmlException e) {
	rejected = true;
	System.assertEquals(%s, e.getMessage());
	System.assertEquals(%s, String.valueOf(e.getDmlStatusCode(0)));
	System.assertEquals(%s, String.join(e.getDmlFieldNames(0), ','));
}
System.assert(rejected);
`, object, defaults, loaded, field, setup, operand, l1ApexString(message), l1ApexString(status), l1ApexString(denied))
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := runner.newMachine()
			switch route {
			case "istest":
				_, err = machine.ExecuteTestInClass(program, "LookupInsertDefaults")
			case "anonymous":
				_, err = machine.Execute(program)
			default:
				t.Fatalf("unknown Apex route %q", route)
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
