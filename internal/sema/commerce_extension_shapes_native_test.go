package sema

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestCommerceExtensionShapesNativeConformance(t *testing.T) {
	dir := "../../testdata/conformance/commerce_extension_shapes"
	raw, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ ID, Name, Source, Anonymous string }
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	sources := map[string]struct{ name, source, anonymous string }{}
	for _, c := range cases {
		if c.ID == "" || c.Name == "" || c.Source == "" {
			t.Fatal("incomplete source case")
		}
		if _, exists := sources[c.ID]; exists {
			t.Fatal("duplicate source case")
		}
		sources[c.ID] = struct{ name, source, anonymous string }{c.Name, c.Source, c.Anonymous}
	}
	raw, err = os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	reader := csv.NewReader(strings.NewReader(string(raw)))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 || strings.Join(rows[0], ",") != "api,route,case,outcome,diagnostic" {
		t.Fatal("invalid native table")
	}
	profile, err := os.ReadFile(filepath.Join(dir, "profile-definition.json"))
	if err != nil {
		t.Fatal(err)
	}
	apis := map[string]bool{"60.0": true, "62.0": true, "65.0": true, "66.0": true, "67.0": true, "68.0": true}
	seen := map[string]bool{}
	checked := 0
	for _, row := range rows[1:] {
		anonymous := row[1] == "anonymous" && strings.HasPrefix(row[2], "pricing_contract_")
		if row[1] != "deploy" && !anonymous {
			continue
		}
		key := row[0] + "/" + row[1] + "/" + row[2]
		if seen[key] || !apis[row[0]] {
			t.Fatalf("invalid native key %q", key)
		}
		seen[key] = true
		c, exists := sources[row[2]]
		if !exists {
			t.Fatal("missing source: " + row[2])
		}
		checked++
		t.Run(key, func(t *testing.T) {
			var result Result
			if strings.HasPrefix(row[2], "pricing_contract_") {
				root := t.TempDir()
				configDir := filepath.Join(root, "config")
				if err := os.MkdirAll(configDir, 0700); err != nil {
					t.Fatal(err)
				}
				writeSemaFile(t, filepath.Join(configDir, "project-scratch-def.json"), string(profile))
				probe := project.Project{Root: root, SourceAPIVersion: row[0]}
				if anonymous {
					if c.anonymous == "" {
						t.Fatal("missing anonymous source")
					}
					result = AnalyzeAnonymous(typesys.Build(probe, schema.Schema{}), c.anonymous, row[0])
				} else {
					path := filepath.Join(root, c.name+".cls")
					writeSemaFile(t, path, c.source)
					probe.ApexFiles = []string{path}
					result = Analyze(typesys.Build(probe, schema.Schema{}))
				}
			} else {
				result = analyzeDeclarationProjectWithAPIVersion(t, map[string]string{c.name + ".cls": c.source}, row[0])
			}
			if row[3] == "accepted" {
				if result.HasErrors() {
					t.Fatalf("native accepted; Glade diagnostics: %+v", result.Diagnostics)
				}
				return
			}
			if (row[3] != "rejected" && !(anonymous && row[3] == "compile_error")) || row[4] == "" {
				t.Fatal("unexpected native outcome: " + row[3])
			}
			want := strings.TrimPrefix(row[4], "Compilation failed at Line 1 column 1 with the error: ")
			if strings.HasPrefix(row[2], "pricing_contract_") {
				if len(result.Diagnostics) != 1 || result.Diagnostics[0].Message != want || result.Diagnostics[0].NativeMessage != want {
					t.Fatalf("want one %q diagnostic, got %+v", want, result.Diagnostics)
				}
				return
			}
			for _, d := range result.Diagnostics {
				if d.NativeMessage == want || d.Message == want {
					return
				}
			}
			t.Fatalf("native rejected: %s; Glade diagnostics: %+v", row[4], result.Diagnostics)
		})
	}
	if want := len(apis) * (len(sources) + 2); checked != want || len(seen) != want {
		t.Fatalf("incomplete native table: checked=%d keys=%d", checked, len(seen))
	}
}

func TestCommerceExtensionContractVisibilityObservationBounds(t *testing.T) {
	for _, name := range []string{"commercestorepricing.ContractResolutionRequest", "commercestorepricing.ContractResolutionResponse"} {
		for _, api := range []string{"62.0", "67.0", "v62.0", "067.0"} {
			if !semaPlatformTypeUnavailable(api, name) {
				t.Errorf("captured rejection lost: API %s %s", api, name)
			}
		}
		// These are compatibility bounds, not claims of native visibility at
		// versions for which this family has no captured rows.
		for _, api := range []string{"61.0", "63.0", "64.0", "65.0", "66.0", "68.0", ""} {
			if semaPlatformTypeUnavailable(api, name) {
				t.Errorf("uncaptured version behavior changed: API %s %s", api, name)
			}
		}
	}
}

func TestCommerceExtensionContractVisibilityPreservesOtherTypes(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			// The initial enabled-Commerce capture accepts PricingService at
			// both APIs. The uncatalogued platform name only protects the
			// partial platform catalog; it is not a native acceptance
			// observation. An undeclared package namespace is Invalid type
			// (ruling 49; namespace_external_positions ExtFieldOnlyV035).
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
				"Probe.cls": `public class Probe {
                    commercestorepricing.PricingService pricing;
                    commercestorepricing.UncataloguedShape partialCatalog;
                    syntheticpackage.UncataloguedShape partialPackage;
                }`,
			}, api)
			errors := 0
			for _, d := range result.Diagnostics {
				if d.Severity == diagnostic.Error {
					if d.Code != "GLADESEMA002" || d.NativeMessage != "Invalid type: syntheticpackage.UncataloguedShape" {
						t.Fatalf("unrelated type references changed: %+v", result.Diagnostics)
					}
					errors++
				}
			}
			if errors != 1 {
				t.Fatalf("want one undeclared field-type rejection, got %d: %+v", errors, result.Diagnostics)
			}
			result = analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
				"commercestorepricing.cls": `public class commercestorepricing {
                    public class ContractResolutionRequest { public Integer size() { return 1; } }
                    public class ContractResolutionResponse { public Integer size() { return 2; } }
                }`,
				"Probe.cls": `public class Probe {
                    commercestorepricing.ContractResolutionRequest request;
                    commercestorepricing.ContractResolutionResponse response;
                    public static Integer run() {
                        commercestorepricing.ContractResolutionRequest localRequest = new commercestorepricing.ContractResolutionRequest();
                        commercestorepricing.ContractResolutionResponse localResponse = new commercestorepricing.ContractResolutionResponse();
                        return localRequest.size() + localResponse.size();
                    }
                }`,
			}, api)
			if result.HasErrors() {
				t.Fatalf("source-owned types must shadow platform observations: %+v", result.Diagnostics)
			}
		})
	}
}
