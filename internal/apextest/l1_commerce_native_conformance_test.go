package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestL1PaymentsNativeConformance(t *testing.T) {
	runL1CommerceCases(t, "l1_payments", func(org *storage.OrgState) {
		seedL1Record(org, "PaymentGatewayProvider", "0cJ000000000001")
		seedL1Record(org, "NamedCredential", "0XA000000000001")
	})
}

func seedL1Record(org *storage.OrgState, objectName string, id storage.ID, fields ...map[string]storage.Value) {
	storage.EnsureStandardObject(org, objectName)
	object, _ := storage.EnsureMutableObjectRecords(org, objectName)
	record := storage.Record{ID: id, Object: objectName}
	if len(fields) > 0 {
		record.Fields = fields[0]
	}
	object.PutRecord(id, record)
}

func runL1CommerceCases(t *testing.T, family string, seed func(*storage.OrgState)) {
	t.Helper()
	dir := filepath.Join("testdata/conformance", family)
	rows, err := readTypeNamePinRowsForApextest(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 {
		t.Fatal("missing native observations")
	}
	runners := make(map[string]*conformanceRunner)
	for _, row := range rows[1:] {
		api, name, status, message, fields := row[0], row[1], row[2], row[3], row[4]
		route := "istest"
		if len(row) > 6 {
			route = row[6]
		}
		label := api + "/" + name
		if route != "istest" {
			label += "/" + route
		}
		t.Run(label, func(t *testing.T) {
			runner := runners[api]
			if runner == nil {
				org := StandardOrgSeed()
				org.APIVersion = api
				if seed != nil {
					seed(&org)
				}
				runner = newConformanceRunner(t, typesys.Index{}, conformanceRunnerOptions{Org: &org})
				runners[api] = runner
			}
			source := readFixtureFile(t, filepath.Join(dir, name+".apex"))
			source += fmt.Sprintf(`
System.assertEquals(false, outcome.isSuccess(), 'Expected native DML rejection');
Database.Error failure = outcome.getErrors()[0];
System.assertEquals(1, outcome.getErrors().size());
System.assertEquals(%s, String.valueOf(failure.getStatusCode()));
System.assertEquals(%s, failure.getMessage());
System.assertEquals(%s, String.join(failure.getFields(), ','));
`, l1ApexString(status), l1ApexString(message), l1ApexString(fields))
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := runner.newMachine()
			switch route {
			case "istest":
				// Native @IsTest runs word some DML faults without the
				// anonymous-route field suffix; mirror that test context.
				machine.EnableTestContext()
				_, err = machine.ExecuteTestInClass(program, "L1CommerceProbe")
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

func l1ApexString(value string) string {
	return "'" + strings.NewReplacer("\\", "\\\\", "'", "\\'").Replace(value) + "'"
}
