package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestAdjacentVersionEvidenceDiagnosticFallback(t *testing.T) {
	const scope = `CLASS { @AuraEnabled(cacheable=true scope='global') public static String run() { return 'ok'; } }`
	const overload = `CLASS { @AuraEnabled public static String ping(String s) { return s; } @AuraEnabled public static String ping(Integer i) { return ''; } }`
	const iterable = `CLASS { public virtual class Base {} public class Sub extends Base {} METHOD { List<Sub> xs = new List<Sub>(); Boolean result = xs instanceof Iterable<Base>; END } }`
	type fallbackCase struct {
		name, api, decl, source, native string
		want                            bool
	}
	cases := []fallbackCase{
		{"scope_captured", "54.0", "@IsTest private class Probe", scope, "Annotation property, scope on AuraEnabled, must be in version 55 or higher", true},
		{"scope_captured_53", "53.0", "@IsTest private class Probe", scope, "Annotation property, scope on AuraEnabled, must be in version 55 or higher", true},
		// NATIVE internal/sema/testdata/conformance/aura-scope-ordinary-class/org.tsv:2-6:
		// an ordinary top-level class reports the version message at 50.0-54.0.
		{"scope_ordinary_class", "54.0", "public class Probe", scope, "Annotation property, scope on AuraEnabled, must be in version 55 or higher", true},
		{"overload_captured", "55.0", "@IsTest private class Probe", overload, "Overload of AuraEnabled method: ping overload is not permitted", true},
		{"overload_captured_56", "56.0", "@IsTest private class Probe", overload, "Overload of AuraEnabled method: ping overload is not permitted", true},
		{"overload_captured_class", "55.0", "public class Probe", overload, "Overload of AuraEnabled method: ping overload is not permitted", true},
		{"iterable_captured", "60.0", "@IsTest private class Probe", `CLASS { public virtual class Base {} public class Sub extends Base {} @IsTest static void run() { List<Sub> xs = new List<Sub>(); Boolean b = xs instanceof Iterable<Base>; } }`, "Operation instanceof is always true", true},
	}
	// The nested rows in testdata/conformance/iterable_instanceof/saved_classes/org.tsv
	// compile and run through API 59. Both saved routes reject them from API 60.
	const native = "Operation instanceof is always true since an instance of List<Probe.Sub> is always an instance of System.Iterable<Probe.Base>"
	test := strings.NewReplacer("METHOD", "@IsTest static void observe()", "END", "System.assert(false, 'OBS=' + result);").Replace(iterable)
	ordinary := strings.NewReplacer("METHOD", "public static Boolean evaluate()", "END", "return result;").Replace(iterable)
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		cases = append(cases,
			fallbackCase{"iterable_saved_istest_" + api, api, "@IsTest private class Probe", test, native, major >= 60},
			fallbackCase{"iterable_ordinary_class_" + api, api, "public class Probe", ordinary, native, major >= 60},
		)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": strings.Replace(tc.source, "CLASS", tc.decl, 1)}, tc.api)
			found := false
			for _, d := range result.Diagnostics {
				if strings.Contains(d.NativeMessage, tc.native) || strings.Contains(d.Message, tc.native) {
					found = true
				}
			}
			if found != tc.want {
				t.Fatalf("native message present = %v, want %v; diagnostics=%#v", found, tc.want, result.Diagnostics)
			}
		})
	}
}

func TestSavedClassIterableInstanceofNativeConformance(t *testing.T) {
	const path = "testdata/conformance/iterable-instanceof-diagnostic/saved-class-60-61/org.tsv"
	f, err := os.Open(path)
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
	if len(rows) != 15 || len(rows[0]) != 8 {
		t.Fatalf("expected fourteen native results, got %v", rows)
	}
	for _, row := range rows[1:] {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			want := row[5]
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": row[7]}, row[1])
			saved, err := strconv.ParseBool(row[2])
			if err != nil || saved == result.HasErrors() {
				t.Fatalf("native saved=%s, local diagnostics=%+v", row[2], result.Diagnostics)
			}
			count := 0
			other := ""
			for _, d := range result.Diagnostics {
				if d.Severity != diagnostic.Error {
					continue
				}
				if !strings.Contains(d.NativeMessage, "Operation instanceof is always true") &&
					!strings.Contains(d.Message, "instanceof comparison") {
					if other != "" || d.NativeMessage == "" {
						t.Fatalf("unexpected diagnostic: %+v", d)
					}
					other = d.NativeMessage
					continue
				}
				count++
				if d.NativeMessage != want || d.Range == nil ||
					strconv.Itoa(d.Range.Start.Line) != row[3] || strconv.Itoa(d.Range.Start.Column) != row[4] {
					t.Fatalf("Iterable diagnostic = %+v, want %q at %s:%s", d, want, row[3], row[4])
				}
			}
			if other != row[6] {
				t.Fatalf("other diagnostic = %q, want %q", other, row[6])
			}
			if want != "" && count != 1 {
				t.Fatalf("expected one matching Iterable diagnostic, got %d; diagnostics=%+v", count, result.Diagnostics)
			}
		})
	}
}
