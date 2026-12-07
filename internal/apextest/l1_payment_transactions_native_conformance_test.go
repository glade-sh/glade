package apextest

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestL1PaymentTransactionsNativeConformance(t *testing.T) {
	runL1CommerceCases(t, "l1_payment_transactions", func(org *storage.OrgState) {
		seedL1Record(org, "Payment", "0aQ000000000001")
		seedL1Record(org, "Refund", "0cb000000000001", map[string]storage.Value{"Status": storage.StringValue("Draft")})
		seedL1Record(org, "Refund", "0cb000000000002", map[string]storage.Value{"Status": storage.StringValue("Processed")})
	})
}

func TestL1FinanceReferenceEntityTypeNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata/conformance", "l1_finance_reference_entity_type")
	rows, err := readTypeNamePinRowsForApextest(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 {
		t.Fatal("missing native observations")
	}
	probe := readFixtureFile(t, filepath.Join(dir, "../nulls_order_finother_lookup/describe.apex"))
	shapes := map[string][]string{
		"Developer":              {project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape},
		"EnableSetPasswordInApi": {project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"},
		"MultiCurrency":          {"MultiCurrency"},
	}
	for _, row := range rows[1:] {
		api, shape, route, values := row[0], row[1], row[2], row[3]
		t.Run(shape+"/"+api+"/"+route, func(t *testing.T) {
			var activeValues []string
			if err := json.Unmarshal([]byte(values), &activeValues); err != nil {
				t.Fatal(err)
			}
			want, err := json.Marshal(activeValues)
			if err != nil {
				t.Fatal(err)
			}
			source := probe + "\nSystem.assertEquals(" + l1ApexString(string(want)) + ", JSON.serialize(a));"
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			features, ok := shapes[shape]
			if !ok {
				t.Fatalf("unknown scratch shape %q", shape)
			}
			org := shapedStandardApexTestOrg(features, "")
			org.APIVersion = api
			runner := newConformanceRunner(t, typesys.Index{}, conformanceRunnerOptions{Org: &org})
			machine := runner.newMachine()
			switch route {
			case "anonymous":
				_, err = machine.Execute(program)
			case "istest":
				_, err = machine.ExecuteTestInClass(program, "FinanceReferenceEntityTypeProbe")
			default:
				t.Fatalf("unknown Apex route %q", route)
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
