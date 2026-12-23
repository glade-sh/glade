package sema

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func requireIncrementDiagnostic(t *testing.T, diagnostics []diagnostic.Diagnostic, code, message string) {
	t.Helper()
	for _, d := range diagnostics {
		if d.Code == code && strings.Contains(d.Message, message) {
			return
		}
	}
	t.Fatalf("want %s %q, got %#v", code, message, diagnostics)
}

func requireNoIncrementErrors(t *testing.T, result Result) {
	t.Helper()
	if result.HasErrors() {
		t.Fatalf("want no errors, got %#v", result.Diagnostics)
	}
}

func TestIncrementFixPreservesNativeNumericMethodRejections(t *testing.T) {
	// Double/Decimal F04, E05, K10, K11, captured at API 62 and 67.
	for _, body := range []string{
		`Double value = 1.0; value.abs();`,
		`Double value = 1.0; Decimal other = 1.0; value.compareTo(other);`,
		`Double value = 1.0; value.setScale(2);`,
		`Double value = 1.0; value.doubleValue();`,
	} {
		result := analyzeDeclarationProject(t, map[string]string{
			"Widget.cls": "public class Widget { public void run() {" + body + "} }",
		})
		requireIncrementDiagnostic(t, result.Diagnostics, "GLADESEMA023", "invalid collection call")
	}
}

func TestIncrementLiteralIsNotAssignable(t *testing.T) {
	// NATIVE internal/apextest/testdata/conformance/increment-receivers/org.tsv UxLit
	result := analyzeDeclarationProject(t, map[string]string{
		"Widget.cls": "public class Widget { public void run() { Decimal old = 2.0++; } }",
	})
	requireIncrementDiagnostic(t, result.Diagnostics, "GLADESEMA019", "Expression cannot be assigned")
}

// TestAnonymousIncrementShapesKeepCanonicalTwins pins the anonymous behavior
// for shapes outside the captured rows, each beside its captured twin. Class
// code follows one rule instead, see increment_named.go.
// These are local preservation checks, not Salesforce observations.
func TestAnonymousIncrementShapesKeepCanonicalTwins(t *testing.T) {
	const invalidCall = `invalid collection call "__postfix:++"`
	const list = "List<Decimal> l = new List<Decimal>{2};\n"
	const nested = "List<List<Decimal>> l = new List<List<Decimal>>{new List<Decimal>{2}};\n"
	for _, api := range []string{"62.0", "67.0"} {
		named := func(t *testing.T, files map[string]string) Result {
			t.Helper()
			return analyzeDeclarationProjectWithAPIVersion(t, files, api)
		}
		check := func(t *testing.T, body string) Result {
			t.Helper()
			return named(t, map[string]string{"Probe.cls": "public class Probe {\n public static void check() {\n" + body + " }\n}\n"})
		}
		anonymous := func(body string) Result {
			return AnalyzeAnonymous(typesys.Index{}, body, api)
		}
		t.Run(api+"/anonymous consumed list element", func(t *testing.T) {
			// No anonymous compile row: the consumed result keeps the canonical rejection.
			requireIncrementDiagnostic(t, anonymous(list+"Decimal observed = l[0]++;").Diagnostics, "GLADESEMA023", invalidCall)
			// R017: the anonymous statement form compiles.
			requireNoIncrementErrors(t, anonymous(list+"l[0]++;"))
			// C017: the consumed result compiles in a named method.
			requireNoIncrementErrors(t, check(t, list+"Decimal observed = l[0]++;"))
		})

		t.Run(api+"/prefix statement parse", func(t *testing.T) {
			const dates = "List<Date> l = new List<Date>{Date.today()};\n"
			const accounts = "Map<String,Account> m = new Map<String,Account>{'one' => new Account(AnnualRevenue = 2)};\n"
			for _, body := range []string{nested + "++l[0][0];", dates + "++l[0];", dates + "--/* c */l[0];"} {
				requireIncrementDiagnostic(t, anonymous(body).Diagnostics, "GLADESEMA_ANONYMOUS_PARSE", "")
			}
			// R018 and R4-04 compile; a comment between the tokens changes nothing.
			for _, body := range []string{list + "++l[0];", accounts + "--m.get('one').AnnualRevenue;", accounts + "--/*c*/m.get('one').AnnualRevenue;"} {
				requireNoIncrementErrors(t, anonymous(body))
			}
		})
		t.Run(api+"/map key read through a property", func(t *testing.T) {
			const box = "public class Box {\n public String key { get { return 'one'; } }\n public String plain = 'one';\n}\n"
			const accounts = "Map<String,Account> m = new Map<String,Account>{'one' => new Account(AnnualRevenue = 2)};\n"
			const ids = "Map<Id,Account> m = new Map<Id,Account>{'001000000000001' => new Account(AnnualRevenue = 2)};\n"
			probe := func(body string) Result {
				return named(t, map[string]string{"Box.cls": box, "Probe.cls": "public class Probe {\n public static void check() {\n" + body + " }\n}\n"})
			}
			// R4-22: a key read from a field of a local record compiles.
			requireNoIncrementErrors(t, probe(ids+"Account acc = new Account(Id = '001000000000001');\nm.get(acc.Id).AnnualRevenue++;\n"))
			for _, key := range []string{"b.key", "b.plain"} {
				requireNoIncrementErrors(t, probe(accounts+"Box b = new Box();\nm.get("+key+").AnnualRevenue++;\n"))
			}
			root := t.TempDir()
			path := filepath.Join(root, "Box.cls")
			writeSemaFile(t, path, box)
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
			// R4-11 compiles; a property key keeps the name-path rejection.
			requireNoIncrementErrors(t, AnalyzeAnonymous(index, accounts+"Account acc = new Account(Name = 'one');\n++m.get(acc.Name).AnnualRevenue;", api))
			requireIncrementDiagnostic(t, AnalyzeAnonymous(index, accounts+"Box b = new Box();\n++m.get(b.key).AnnualRevenue;", api).Diagnostics, "GLADESEMA_ANONYMOUS_PARSE", "expected ; at byte")
		})
	}
}
