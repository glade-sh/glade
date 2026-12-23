package sema

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

func TestClassicForLegacyNativeConformance(t *testing.T) {
	var fixture struct {
		Rows []struct {
			ID, APIVersion, Context, Source string
			Compiled                        bool
		} `json:"rows"`
	}
	raw, err := os.ReadFile("testdata/for_loop_legacy_scope.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Rows) != 2 {
		t.Fatalf("native rows=%d, want2", len(fixture.Rows))
	}
	for _, row := range fixture.Rows {
		t.Run(row.Context+"/"+row.APIVersion, func(t *testing.T) {
			var result Result
			switch row.Context {
			case "istest":
				result = analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"ScopeSourceProbe.cls": row.Source}, row.APIVersion)
			case "anonymous":
				result = AnalyzeAnonymous(typesys.Index{}, row.Source, row.APIVersion)
			default:
				t.Fatalf("unknown native context %q", row.Context)
			}
			if result.HasErrors() == row.Compiled {
				t.Fatalf("native compilation=%t; diagnostics=%#v", row.Compiled, result.Diagnostics)
			}
		})
	}
}

func TestClassicForInitializerMayPrecedeSameNamedLocalAtLegacySource(t *testing.T) {
	for _, api := range []string{"61.0", "62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
				"Probe.cls": `public class Probe {
  public static Integer run() {
    Integer total = 0;
    for (Integer index = 1; index <= 3; index++) { total += index; }
    Integer index = 10;
    return total + index;
  }
}`,
			}, api)
			if result.HasErrors() {
				t.Fatalf("a completed loop initializer remains visible: %#v", result.Diagnostics)
			}
		})
	}
}

func TestClassicForInitializerStillRejectsVisibleOuterLocalAtLegacySource(t *testing.T) {
	for _, api := range []string{"61.0", "62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
				"Probe.cls": `public class Probe {
  public static void run() {
    Integer index = 10;
    for (Integer index = 1; index <= 3; index++) {}
  }
}`,
			}, api)
			if !hasScopeRedeclareDiagnostic(result, "index") {
				t.Fatalf("visible outer local collision was accepted: %#v", result.Diagnostics)
			}
		})
	}
}

// A loop variable ends with the statement it controls, also when that is
// another loop, a condition or a try without braces around it.
//
// NATIVE internal/apextest/testdata/conformance/recordset_filter_criteria/org.tsv L2Bo.updatesTwoValues, 51.0-68.0
func TestForVariableEndsWithNestedStatement(t *testing.T) {
	for _, api := range []string{"51.0", "62.0", "68.0"} {
		for _, body := range []string{
			"for (Integer b : c) { t += a * b; }",
			"for (Integer i = 0; i < a; i++) { t += i; }",
			"if (a > 1) { t += a; } else { t -= a; }",
			"if (a > 1) t += a; else t -= a;",
			"while (t < a) { t += a; }",
			"try { t += a; } catch (Exception e) { t -= a; } finally { t += a; }",
		} {
			for _, header := range []string{"for (Integer a : c) ", "for (Integer a = 0; a < 3; a++) "} {
				result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": `public class Probe {
  public static Integer run(List<Integer> c) {
    Integer t = 0;
    ` + header + body + `
    ` + header + `{ t += a; }
    return t;
  }
}`}, api)
				if result.HasErrors() {
					t.Errorf("%s %s%s: %#v", api, header, body, result.Diagnostics)
				}
			}
		}
	}
}
