package apextest

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

// P10/enablement-differences.tsv:239-240,544-545 records both fields
// absent with licenses alone and present after Commerce enablement at 62/67.
// b5b9_probe/org.tsv:20,46 independently captures ProductSellingModelId.
func TestB5B9CommercePricebookNativeRoutes(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, enabled := range []bool{false, true} {
			label, setting, want := "license-only", "false", "false"
			if enabled {
				label, setting, want = "enabled", "true", "true"
			}
			t.Run(api+"/"+label, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["B2BCommerce","Communities"],"settings":{"communitiesSettings":{"enableNetworksEnabled":true},"commerceSettings":{"commerceEnabled":`+setting+`}}}`)
				body := `Map<String,Schema.SObjectField> f=PricebookEntry.SObjectType.getDescribe().fields.getMap();` +
					`System.assertEquals(` + want + `,f.containsKey('ProductSellingModelId'));` +
					`System.assertEquals(` + want + `,f.containsKey('ActivePriceAdjustmentQuantity'));`
				runStandardFieldEvidenceRoutes(t, root, api, body)
			})
		}
	}
}

func TestB5B9DeveloperAnonymousNative(t *testing.T) {
	runB5B9Capture(t, "developer")
}

func TestB5B9CommerceNative(t *testing.T) {
	runB5B9Capture(t, "commerce")
}

func runB5B9Capture(t *testing.T, profile string) {
	profiles := filepath.Join("testdata", "conformance", "standard_describe_profiles")
	dir := filepath.Join(profiles, "b5b9_probe")
	rows := testutil.ReadCaptureTSV(t, filepath.Join(dir, "org.tsv"))
	for _, api := range testutil.ApexCaptureAPIs() {
		t.Run(api, func(t *testing.T) {
			want := map[string]string{}
			for _, row := range rows[1:] {
				if row[0] == api && row[1] == profile {
					if _, duplicate := want[row[3]]; duplicate {
						t.Fatalf("duplicate native case %s", row[3])
					}
					want[row[3]] = row[4]
				}
			}
			if len(want) != 13 {
				t.Fatalf("expected 13 native observations, got %d", len(want))
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			definition := `{"edition":"Developer"}`
			programs := []string{"describe-anonymous.apex"}
			class := "B5B9Synthetic" + strings.TrimSuffix(api, ".0")
			if profile == "commerce" {
				definition = readTestFile(t, filepath.Join(profiles, "profiles", "P10.json"))
				source := readTestFile(t, filepath.Join(dir, "B5B9Synthetic62.cls"))
				writeEnhancedOrdersClass(t, root, api, class, strings.Replace(source, "B5B9Synthetic62", class, 1))
			} else {
				programs = append(programs, "builder-anonymous.apex")
			}
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), definition)
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			got := map[string]string{}
			for _, name := range programs {
				source := readTestFile(t, filepath.Join(dir, name))
				result, err := runAnonymousObservation(t, runner, index, source, api)
				if err != nil {
					t.Fatal(err)
				}
				for _, line := range result.Debug {
					if line == "B5_BUILDER_OK" {
						got["builder-assertions"] = "pass"
					} else if fields := strings.Fields(line); len(fields) == 3 && fields[0] == "ROW" {
						got[fields[1]] = fields[2]
					}
				}
			}
			if profile == "commerce" {
				run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one saved test: %+v", run.Summary())
				}
				got["named-assertions"] = "pass"
				if p := run.Suites[0].Cases[0].Problem; p != nil {
					got["named-assertions"] = "fail: " + p.Type + ": " + p.Message
				}
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Glade %v; native %v", got, want)
			}
		})
	}
}
