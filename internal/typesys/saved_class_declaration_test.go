package typesys

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
)

// NATIVE restart orchestration_start_observations/org.tsv:5 istest 62.0
// A saved class needs a declaration even when the same statements are legal
// anonymous Apex. The class sidecar determines the version.
func TestSavedClassDeclarationRequired(t *testing.T) {
	const statements = "/* public class Decoy {} */\nSystem.debug('ok');"
	for _, tc := range []struct{ name, kind, api, body, want string }{
		{"qualified name after comment", "ApexClass", "62.0", statements, "Unexpected token 'System.debug'."},
		{"real declaration", "ApexClass", "67.0", "public class Example { public static void run(){" + statements + "} }", ""},
		{"empty", "ApexClass", "68.0", "// comments only", ""},
		{"other API", "ApexClass", "66.0", statements, ""},
		{"trigger metadata", "ApexTrigger", "68.0", statements, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "Example.cls")
			writeFile(t, path, tc.body)
			writeFile(t, path+"-meta.xml", "<"+tc.kind+"><apiVersion>"+tc.api+"</apiVersion></"+tc.kind+">")
			index := Build(project.Project{Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{path}}, schema.Schema{})
			if tc.want == "" {
				if index.HasErrors() {
					t.Fatalf("unexpected diagnostics: %+v", index.Diagnostics)
				}
				return
			}
			if len(index.Diagnostics) != 1 || index.Diagnostics[0].NativeMessage != tc.want || index.Diagnostics[0].Range == nil || index.Diagnostics[0].Range.Start.Line != 2 {
				t.Fatalf("got %+v, want %q on line 2", index.Diagnostics, tc.want)
			}
		})
	}
}
