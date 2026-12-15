package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Native observations: testdata/conformance/commerce_enabled_surface/istest/org.tsv,
// Commerce-enabled and contract-pricing-enabled at APIs 50.0–68.0.
func TestCommerceContractPricingAPI68NativeRoutes(t *testing.T) {
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		for _, enabled := range []bool{false, true} {
			for _, name := range []string{"ContractResolutionRequest", "ContractResolutionResponse"} {
				t.Run(api+"/"+name+map[bool]string{false: "/disabled", true: "/enabled"}[enabled], func(t *testing.T) {
					root := t.TempDir()
					if err := os.MkdirAll(filepath.Join(root, "config"), 0755); err != nil {
						t.Fatal(err)
					}
					setting := "false"
					if enabled {
						setting = "true"
					}
					writeSemaFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["B2BCommerce","Communities"],"settings":{"commerceSettings":{"commerceEnabled":true,"commerceContractPricing":`+setting+`}}}`)
					source := "commercestorepricing." + name + " value;"
					path := filepath.Join(root, "Probe.cls")
					writeSemaFile(t, path, "public class Probe { "+source+" }")
					idx := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
					wantErrors := api != "68.0" || !enabled
					// The named capture covers all APIs with contract pricing enabled.
					wantAnonymous := major == 62 || major == 67 || !enabled && (major == 60 || major == 65 || major == 66 || major == 68)
					wantNamed := wantAnonymous || enabled && major < 68
					if got := Analyze(idx).HasErrors(); got != wantNamed {
						t.Errorf("named errors=%t want=%t", got, wantNamed)
					}
					if got := AnalyzeAnonymous(idx, source, api).HasErrors(); got != wantAnonymous {
						t.Errorf("anonymous errors=%t want=%t", got, wantAnonymous)
					}
					testPath := filepath.Join(root, "TestProbe.cls")
					writeSemaFile(t, testPath, "@IsTest private class TestProbe { @IsTest static void sample() { "+source+" System.assertEquals(null,value); } }")
					testIndex := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{testPath}}, schema.Schema{})
					result := Analyze(testIndex)
					want := "Type is not visible: commercestorepricing." + name
					if !wantErrors {
						if result.HasErrors() {
							t.Errorf("istest accepted natively, got %+v", result.Diagnostics)
						}
					} else if len(result.Diagnostics) != 1 || result.Diagnostics[0].Message != want || result.Diagnostics[0].NativeMessage != want {
						t.Errorf("istest want one %q diagnostic, got %+v", want, result.Diagnostics)
					}
				})
			}
		}
	}
}

func TestCommerceContractPricingNamedNativeCapture(t *testing.T) {
	f, err := os.Open("../../testdata/conformance/commerce_enabled_surface/named/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		api, profile, caseID := row[0], row[1], row[3]
		t.Run(api+"/"+profile+"/"+caseID, func(t *testing.T) {
			if row[2] != "named" || (profile != "commerce-enabled" && profile != "contract-pricing-enabled") {
				t.Fatalf("unexpected native route or profile: %v", row)
			}
			types := map[string]string{
				"request":  "ContractResolutionRequest",
				"response": "ContractResolutionResponse",
			}
			name, ok := types[caseID]
			if !ok {
				t.Fatalf("unknown native case %q", caseID)
			}
			root := t.TempDir()
			if err := os.MkdirAll(filepath.Join(root, "config"), 0755); err != nil {
				t.Fatal(err)
			}
			setting := "false"
			if profile == "contract-pricing-enabled" {
				setting = "true"
			}
			writeSemaFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["B2BCommerce","Communities"],"settings":{"commerceSettings":{"commerceEnabled":true,"commerceContractPricing":`+setting+`}}}`)
			path := filepath.Join(root, "Probe.cls")
			writeSemaFile(t, path, "public class Probe { commercestorepricing."+name+" value; }")
			idx := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
			result := Analyze(idx)
			switch row[4] {
			case "accepted":
				if result.HasErrors() || row[5] != "-" {
					t.Fatalf("native accepted %v; Glade returned %v", row, result.Diagnostics)
				}
			case "rejected":
				for _, diagnostic := range result.Diagnostics {
					if diagnostic.Message == row[5] || diagnostic.NativeMessage == row[5] {
						return
					}
				}
				t.Fatalf("native diagnostic %q; Glade returned %v", row[5], result.Diagnostics)
			default:
				t.Fatalf("unknown native outcome %q", row[4])
			}
		})
	}
}

func TestCommerceContractPricingWarmIndex(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "config"), 0755); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(root, "config/project-scratch-def.json")
	setPricing := func(value string) {
		writeSemaFile(t, config, `{"edition":"Developer","features":["B2BCommerce"],"settings":{"commerceSettings":{"commerceEnabled":true,"commerceContractPricing":`+value+`}}}`)
	}
	path := filepath.Join(root, "Probe.cls")
	writeSemaFile(t, path, `public class Probe { commercestorepricing.ContractResolutionRequest value; }`)
	p := project.Project{Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{path}}
	setPricing("false")
	old := typesys.Build(p, schema.Schema{})
	if !Analyze(old).HasErrors() {
		t.Fatal("disabled setting must reject")
	}
	setPricing("true")
	if !Analyze(old).HasErrors() {
		t.Fatal("captured index changed after config edit")
	}
	if typesys.MatchesProjectIdentity(old, p) {
		t.Fatal("setting change reused index identity")
	}
	fresh := typesys.Build(p, schema.Schema{})
	if typesys.SameProjectIdentity(old, fresh) {
		t.Fatal("different settings share index identity")
	}
	if result := Analyze(fresh); result.HasErrors() {
		t.Fatalf("enabled setting must accept: %+v", result.Diagnostics)
	}
}
