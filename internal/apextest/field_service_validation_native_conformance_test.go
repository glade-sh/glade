package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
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

func TestFieldServicePaddedKeyNativeConformance(t *testing.T) {
	const api = "62.0"
	const class = "PaddedKeyPricebookTest"
	const fixture = fieldServiceValidationFixtures + "padded_key/"
	const evidence = fixture + "org.tsv"
	body := readCapturedApex(t, fixture+"probe.apex")
	rows := readReleaseGateTSV(t, evidence, "api,route,key,entryless_status,conflicting_status,saved_count")
	if len(rows) != 4 {
		t.Fatalf("expected two keys per Apex route, got %d rows", len(rows))
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/objects/WorkOrderLineItem/fields/Token__c.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Token__c</fullName><externalId>true</externalId><label>Token</label><length>5</length><type>Text</type><unique>false</unique></CustomField>`)
	writeHarnessAccessPermissionSet(t, root, "PaddedKeyAccess", "WorkOrderLineItem", []string{"Token__c"}, false)
	writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [PaddedKeyAccess]\n")

	savedBody := strings.Replace(body, "[SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id", "Test.getStandardPricebookId()", 1)
	path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	writeFile(t, path, "@IsTest private class "+class+" { @IsTest static void observe() {\n"+routeProbeBody(savedBody)+"\n} }")
	writeFile(t, path+"-meta.xml", gapClassMeta(api))
	index := loadTestIndex(t, root)
	for i, route := range []string{"anonymous", "isTest"} {
		t.Run(route, func(t *testing.T) {
			var want []string
			for j, key := range []string{"one🚀 ", "four🚀 "} {
				offset := 2*i + j
				row := rows[offset]
				t.Logf("NATIVE padded external ID width precedes the pricebook mismatch %s:%d %s %s", evidence, offset+2, route, api)
				if row[0] != api || row[1] != route || row[2] != key {
					t.Fatalf("unexpected observation %v", row)
				}
				payload, err := json.Marshal(row[3:])
				if err != nil {
					t.Fatal(err)
				}
				want = append(want, "PRICEBOOK|"+string(payload))
			}
			expected := "Assertion Failed: " + strings.Join(want, ";")
			var got string
			if route == "anonymous" {
				got = runAnonymousRouteProbe(t, index, api, body)
			} else {
				got = runIsTestRouteProbe(t, index, class, "observe")
			}
			if got != expected {
				t.Fatalf("native=%q\nGlade=%q", expected, got)
			}
		})
	}
}
