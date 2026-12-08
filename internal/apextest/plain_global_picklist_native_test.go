package apextest

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestPlainGlobalDescribePicklistsNative(t *testing.T) {
	rows := readNativeTSV(t, filepath.Join(plainGlobalDescribeFixture, "picklists", "assertions.tsv"))
	classes := []string{"LaneHProbe62Test", "LaneHProbe67Test"}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			want := map[string]string{}
			for _, row := range rows {
				if row["source_api"] == api {
					want[row["probe"]] = row["observation"]
				}
			}
			if len(want) != len(classes) {
				t.Fatalf("captured %d observations at API %s", len(want), api)
			}
			root := t.TempDir()
			copyTree(t, filepath.Join(plainGlobalDescribeFixture, "project"), root, api)
			classDir := filepath.Join(root, "force-app", "main", "default", "classes")
			// Both callers and their helper were saved at the selected source API.
			writeFile(t, filepath.Join(classDir, classes[0]+".cls-meta.xml"), readTestFile(t, filepath.Join(classDir, classes[1]+".cls-meta.xml")))
			result := Run(loadTestIndex(t, root), Options{
				SelectedClasses: classes, SelectedMethod: "picks", NoDiskCache: true, Parallelism: 1,
			})
			for _, suite := range result.Suites {
				for _, test := range suite.Cases {
					key := test.ClassName + "." + test.MethodName
					expected, ok := want[key]
					if !ok || test.Problem == nil {
						t.Fatalf("unexpected result for %s: %+v", key, test)
					}
					body, found := strings.CutPrefix(test.Problem.Message, "Assertion Failed: OBS|")
					if !found || body != expected {
						t.Errorf("%s: got %s, want %s", key, test.Problem.Message, expected)
					}
					delete(want, key)
				}
			}
			if len(want) != 0 {
				t.Fatalf("missing tests: %v", want)
			}
		})
	}
}

// The historical capture identifies the field counts, while the fresh
// plain Developer capture also identifies the runtime release (68.0).
func TestPlainGlobalDescribeRowCauseNativeConformance(t *testing.T) {
	shares := []string{"AccountShare", "ConsumptionScheduleShare"}
	rows := readNativeTSV(t, filepath.Join(plainGlobalDescribeFixture, "org.tsv"))
	rows = append(rows, readNativeTSV(t, filepath.Join(plainGlobalDescribeFixture, "picklists", "share-row-cause.tsv"))...)
	for _, api := range []string{"62.0", "67.0"} {
		for _, capture := range []struct {
			shape, probe, runtimeAPI, route string
		}{
			{"plain", "picklists", "67.0", "isTest"},
			{"plain-rest68", "shareRowCause", "68.0", "isTest"},
			{"plain-rest68", "shareRowCause", "68.0", "anonymous"},
		} {
			t.Run(api+"/"+capture.shape+"/"+capture.route, func(t *testing.T) {
				var want map[string]string
				for _, row := range rows {
					if row["api"] != api || row["route"] != capture.route || row["shape"] != capture.shape || row["probe"] != capture.probe {
						continue
					}
					if capture.probe == "shareRowCause" {
						if err := json.Unmarshal([]byte(row["observation"]), &want); err != nil {
							t.Fatal(err)
						}
					} else {
						var picks map[string][]string
						if err := json.Unmarshal([]byte(row["observation"]), &picks); err != nil {
							t.Fatal(err)
						}
						want = make(map[string]string, len(shares))
						for _, share := range shares {
							for _, pick := range picks[share] {
								if strings.HasPrefix(pick, "RowCause:") {
									want[share] = pick
								}
							}
						}
					}
				}
				if len(want) != len(shares) {
					t.Fatalf("missing captured RowCause counts: %v", want)
				}
				root := t.TempDir()
				copyTree(t, filepath.Join(plainGlobalDescribeFixture, "project"), root, api)
				writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"),
					readTestFile(t, filepath.Join(plainGlobalDescribeFixture, "shapes", "plain.json")))
				var body string
				if capture.route == "anonymous" {
					index := loadTestIndex(t, root)
					org := capturedFixtureOrg(t, index, capture.runtimeAPI)
					runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
					program, err := vm.CompileAnonymousWithOptions(plainShareRowCauseProbe+
						"System.debug(LoggingLevel.ERROR, 'OBS|' + JSON.serialize(rows));", vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					result, err := runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
					if err != nil {
						t.Fatal(err)
					}
					for _, line := range result.Debug {
						if _, observation, ok := strings.Cut(line, "OBS|"); ok {
							body = observation
						}
					}
				} else {
					classes := filepath.Join(root, "force-app", "main", "default", "classes")
					writeFile(t, filepath.Join(classes, "ShareRowCauseTest.cls"), plainShareRowCauseTest)
					writeFile(t, filepath.Join(classes, "ShareRowCauseTest.cls-meta.xml"),
						readTestFile(t, filepath.Join(classes, "LaneHProbe67Test.cls-meta.xml")))
					run := Run(loadTestIndex(t, root), Options{
						SelectedClasses: []string{"ShareRowCauseTest"}, RuntimeRESTAPIVersion: capture.runtimeAPI,
						NoDiskCache: true, Parallelism: 1,
					})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
						t.Fatalf("expected one RowCause observation: %+v", run.Summary())
					}
					message := run.Suites[0].Cases[0].Problem.Message
					var ok bool
					body, ok = strings.CutPrefix(message, "Assertion Failed: OBS|")
					if !ok {
						t.Fatalf("missing RowCause observation: %s", message)
					}
				}
				var got map[string]string
				if err := json.Unmarshal([]byte(body), &got); err != nil {
					t.Fatalf("invalid RowCause observation %q: %v", body, err)
				}
				if !maps.Equal(got, want) {
					t.Errorf("RowCause got %v, want %v", got, want)
				}
			})
		}
	}
}

const plainShareRowCauseProbe = `Map<String, String> rows = new Map<String, String>();
for (Schema.SObjectType share : new List<Schema.SObjectType>{AccountShare.SObjectType, ConsumptionScheduleShare.SObjectType}) {
    Schema.DescribeFieldResult field = share.getDescribe().fields.getMap().get('RowCause').getDescribe();
    rows.put(share.getDescribe().getName(), 'RowCause:' + (field.isRestrictedPicklist() ? 'R' : 'U') + ':' + field.getPicklistValues().size());
}
`

const plainShareRowCauseTest = `@IsTest private class ShareRowCauseTest {
    @IsTest static void observe() {
        ` + plainShareRowCauseProbe + `
        System.assert(false, 'OBS|' + JSON.serialize(rows));
    }
}`

func TestPlainDeveloperDescribePreservesProjectFields(t *testing.T) {
	const body = `
System.assert(Idea.SObjectType.getDescribe().fields.getMap().containsKey('RecordTypeId'));
System.assert(AccountCleanInfo.SObjectType.getDescribe().fields.getMap().containsKey('CurrencyIsoCode'));
System.assert(ContactCleanInfo.SObjectType.getDescribe().fields.getMap().containsKey('CurrencyIsoCode'));
System.assert(AccountCleanInfo.Ownership.getDescribe().isRestrictedPicklist());`
	const currency = "<CustomField><fullName>CurrencyIsoCode</fullName><type>Picklist</type></CustomField>"
	runStandardFieldPolicyProvenanceProjectRoute(t, "67.0", "test-runner", body, map[string]string{
		"Idea/fields/RecordTypeId.field-meta.xml":                "<CustomField><fullName>RecordTypeId</fullName><type>Lookup</type><referenceTo>RecordType</referenceTo></CustomField>",
		"AccountCleanInfo/fields/CurrencyIsoCode.field-meta.xml": currency,
		"ContactCleanInfo/fields/CurrencyIsoCode.field-meta.xml": currency,
		"AccountCleanInfo/fields/Ownership.field-meta.xml":       "<CustomField><fullName>Ownership</fullName><type>Picklist</type><valueSet><restricted>true</restricted></valueSet></CustomField>",
	})
}

func TestPlainDeveloperPicklistControllerOrder(t *testing.T) {
	const body = `
Schema.DescribeFieldResult dependent = Case.Choice__c.getDescribe();
Integer emailIndex = dependent.getControllerValues().get('Email');
System.assertEquals('Email', dependent.getController().getDescribe().getPicklistValues()[emailIndex].getValue());`
	field := readTestFile(t, "testdata/conformance/dependent_picklist_boundary/project/force-app/main/default/objects/ChoiceBoundary__c/fields/Choice__c.field-meta.xml")
	runStandardFieldPolicyProvenanceProjectRoute(t, "61.0", "test-runner", body, map[string]string{
		"Case/fields/Choice__c.field-meta.xml": strings.NewReplacer("Control__c", "Origin", "Red", "Email").Replace(field),
	})
}
