package apextest

import (
	"encoding/csv"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const fieldServiceValidationFixtures = "testdata/conformance/nulls_order_field_service_validation/"

func TestFieldServiceValidationNativeConformance(t *testing.T) {
	const class = "FieldServiceValidationTest"
	source, err := os.ReadFile(fieldServiceValidationFixtures + class + ".cls")
	if err != nil {
		t.Fatal(err)
	}
	table, err := os.ReadFile(fieldServiceValidationFixtures + "cases.tsv")
	if err != nil {
		t.Fatal(err)
	}
	reader := csv.NewReader(strings.NewReader(string(table)))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	methodsByAPI := make(map[string]map[string]bool)
	var versions []string
	for _, row := range rows[1:] {
		for _, api := range strings.Split(row[2], ",") {
			if methodsByAPI[api] == nil {
				versions = append(versions, api)
				methodsByAPI[api] = make(map[string]bool)
			}
			methodsByAPI[api][row[1]] = true
		}
	}

	for _, api := range versions {
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{class: string(source)}, nil, nil)
			methods := methodsByAPI[api]
			for _, row := range rows[1:] {
				method := row[1]
				if !methods[method] {
					continue
				}
				t.Run(method, func(t *testing.T) {
					run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("expected one test case, got %+v", run.Summary())
					}
					if problem := run.Suites[0].Cases[0].Problem; problem != nil {
						t.Fatalf("%s: %+v", row[0], problem)
					}
				})
			}
		})
	}
}

// R5G3-1 and R5G3-2 also used typed lists in executeAnonymous.
func TestFieldServicePricebookAnonymousNativeConformance(t *testing.T) {
	source, err := os.ReadFile(fieldServiceValidationFixtures + "pricebook_batch.apex")
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, api, nil, nil, nil)
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
			if _, err := runEdgeAnonymous(t, runner.newMachine(), index, api, string(source), vm.LimitModeStrict); err != nil {
				t.Fatal(err)
			}
		})
	}
}
