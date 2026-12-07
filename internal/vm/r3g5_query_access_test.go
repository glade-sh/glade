package vm

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestR3G5QueryAccessPrecedenceNativeConformance(t *testing.T) {
	t.Run("declared_inventory", func(t *testing.T) { runR3G5QueryAccessPrecedence(t, true) })
	t.Run("open_inventory", func(t *testing.T) { runR3G5QueryAccessPrecedence(t, false) })
}

func runR3G5QueryAccessPrecedence(t *testing.T, packageFieldsNarrow bool) {
	data, err := os.ReadFile("../apextest/testdata/conformance/namespaced_standard_field_soql/r3g5-45/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	const missing = "g5reed__Missing__c"
	methods := map[string]string{"query": "query", "count": "countQuery", "locator": "getQueryLocator"}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.Split(line, "\t")
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			api := row[1]
			restricted := row[2] == "istest"
			var route, mode, field string
			var bound bool
			var machine *VM
			if restricted {
				parts := strings.Split(strings.TrimSuffix(row[0], "_istest"), "/")
				route, mode, field, bound = parts[1], "USER_MODE", parts[2], true
				machine = objectDenialRouteVM(t, api)
				machine.EnableTestContext()
				machine.testContext.RunAsDepth = 1
			} else {
				parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(row[0], "R3G5-45_"), "_anonymous"), "-")
				route, mode, field, bound = parts[0], strings.ToUpper(parts[2]), missing, parts[1] == "bound"
				org := storage.NewOrgState()
				machine = New(nil)
				machine.SetOrg(&org)
			}
			machine.Org.APIVersion = api
			machine.Org.Metadata.PackageFieldsNarrow = packageFieldsNarrow
			storage.EnsureStandardObject(machine.Org, "Account")

			selectList, value := "Id", "null"
			if route == "count" {
				selectList = "COUNT()"
			}
			method := methods[route]
			extra := ""
			if bound {
				method += "WithBinds"
				value = ":sample"
				extra = ", new Map<String,Object>{'sample' => null}"
			}
			source := fmt.Sprintf("Database.%s('SELECT %s FROM Account WHERE %s = %s'%s, AccessLevel.%s);",
				method, selectList, field, value, extra, mode)
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			_, err = machine.Execute(program)
			want := strings.TrimPrefix(strings.TrimPrefix(row[5], "runtime "), "observation ")
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("runtime = %v, want %q", err, want)
			}
		})
	}
}
