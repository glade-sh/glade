package sema

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Native saved-test receipts: chunk-09.jsonl rows 3713–3723 and 4733–4743
// exercise the access-level overload. Rows 343–353 of chunk-08.jsonl run a
// saved helper that calls the bound factory in both user and system mode.
func TestPaginationFactoryVersionedComponents(t *testing.T) {
	const testCall = "@IsTest private class Probe { @IsTest static void run() { Object c = Database.getPaginationCursor('SELECT Id FROM Account', AccessLevel.USER_MODE); } }"
	const helper = `public class Probe {
		public static void read(String query, Map<String,Object> binds) {
			Database.getPaginationCursorWithBinds(query, binds, AccessLevel.USER_MODE);
			Database.getPaginationCursorWithBinds(query, binds, AccessLevel.SYSTEM_MODE);
		}
	}`
	const initializer = `public class Probe {
			static {
				Database.getPaginationCursorWithBinds('SELECT Id FROM Account', new Map<String,Object>(), AccessLevel.USER_MODE);
			}
		}`
	for _, tc := range []struct {
		name, api, source string
		wantGate          bool
	}{
		{"access at floor", "50.0", testCall, false},
		{"access at 60", "60.0", testCall, false},
		{"bound at 50", "50.0", helper, false},
		{"bound at 51", "51.0", helper, false},
		{"bound at 52", "52.0", helper, false},
		{"bound at 53", "53.0", helper, false},
		{"bound at 54", "54.0", helper, false},
		{"bound at 55", "55.0", helper, false},
		{"bound at 56", "56.0", helper, false},
		{"bound at 57", "57.0", helper, false},
		{"bound at 58", "58.0", helper, false},
		{"bound at 59", "59.0", helper, false},
		{"bound at 60", "60.0", helper, false},
		// NATIVE compiled internal/apextest/testdata/conformance/g2p_pagination/g2p-074.tsv:333 deploy/static-initializer 60.0
		{"bound in static initializer", "60.0", initializer, false},
		{"ordinary access overload", "60.0", "public class Probe { public static void run() { Object c = Database.getPaginationCursor('SELECT Id FROM Account', AccessLevel.USER_MODE); } }", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "Probe.cls")
			writeSemaFile(t, path, tc.source)
			writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+tc.api+"</apiVersion><status>Active</status></ApexClass>")
			result := Analyze(typesys.Build(project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: []string{path}}, schema.Schema{}))
			if tc.wantGate {
				if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA028") {
					t.Fatalf("missing pagination factory diagnostic at %s: %v", tc.api, result.Diagnostics)
				}
			} else if result.HasErrors() {
				t.Fatalf("captured factory rejected at %s: %v", tc.api, result.Diagnostics)
			}
		})
	}
	t.Run("bound in initializer without companion metadata", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, "Probe.cls")
		writeSemaFile(t, path, initializer)
		result := Analyze(typesys.Build(project.Project{Root: root, SourceAPIVersion: "60.0", ApexFiles: []string{path}}, schema.Schema{}))
		if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA028") {
			t.Fatalf("missing pagination factory diagnostic at 60.0: %v", result.Diagnostics)
		}
	})
}
