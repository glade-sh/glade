package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDeployedQuoteSettingOrderReferences(t *testing.T) {
	const dir = "testdata/conformance/standard_field_policy_combinations"
	for _, tc := range []struct{ name, setting string }{{"true", "true"}, {"false", "false"}, {"loaded dependency", "false"}} {
		t.Run(tc.name, func(t *testing.T) {
			dirRoot := t.TempDir()
			root := filepath.Join(dirRoot, "consumer")
			setting := tc.setting
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), readTestFile(t, filepath.Join(dir, "quotes-and-orders-definition.json")))
			manifest := `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`
			if tc.name == "loaded dependency" {
				manifest = `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true,"dependencies":[{"package":"QuotesBase"}]}]}`
				writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  dependencyPaths: [../dependency]\n")
				dep := filepath.Join(dirRoot, "dependency")
				writeFile(t, filepath.Join(dep, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","package":"QuotesBase"}]}`)
				writeFile(t, filepath.Join(dep, "config/project-scratch-def.json"), readTestFile(t, filepath.Join(dir, "quotes-only-definition.json")))
				writeFile(t, filepath.Join(dep, "force-app/main/default/classes/Dependency.cls"), "public class Dependency {}")
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), manifest)
			writeFile(t, filepath.Join(root, "force-app/main/default/settings/Quote.settings-meta.xml"), `<QuoteSettings xmlns="http://soap.sforce.com/2006/04/metadata"><enableQuote>`+setting+`</enableQuote></QuoteSettings>`)
			// The both-enabled and orders-only native rows disagree on these
			// two fields in named Apex and the test runner.
			const probe = "String.valueOf(Order.SObjectType.getDescribe().fields.getMap().containsKey('QuoteId')) + ',' + String.valueOf(OrderItem.SObjectType.getDescribe().fields.getMap().containsKey('QuoteLineItemId'))"
			classes := filepath.Join(root, "force-app/main/default/classes")
			writeFile(t, filepath.Join(classes, "QuoteSettingProbe.cls"), "public class QuoteSettingProbe { public static String observe() { return "+probe+"; } }")
			writeFile(t, filepath.Join(classes, "QuoteSettingProbeTest.cls"), "@IsTest private class QuoteSettingProbeTest { @IsTest static void sample() { System.assert(false, 'OBSERVED|'+("+probe+")); } }")
			index := loadTestIndex(t, root)
			want := setting + "," + setting
			t.Run("named", func(t *testing.T) {
				if got := runAnonymousRouteProbe(t, index, "62.0", "System.assert(false, 'OBSERVED|'+QuoteSettingProbe.observe());"); !strings.HasSuffix(got, "OBSERVED|"+want) {
					t.Fatalf("named references = %q, want %q", got, want)
				}
			})
			t.Run("test-runner", func(t *testing.T) {
				if got := runIsTestRouteProbe(t, index, "QuoteSettingProbeTest", "sample"); !strings.HasSuffix(got, "OBSERVED|"+want) {
					t.Fatalf("test-runner references = %q, want %q", got, want)
				}
			})
		})
	}
}
