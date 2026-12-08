package sema

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestAddressLocationAssignmentIdentity(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, shadow := range []string{"", "Address", "Location"} {
			root := t.TempDir()
			files := []string{}
			if shadow != "" {
				file := filepath.Join(root, shadow+".cls")
				writeSemaFile(t, file, "public class "+shadow+" {}")
				files = append(files, file)
			}
			index := typesys.Build(project.Project{Root: root, ApexFiles: files, SourceAPIVersion: api}, schema.Schema{})
			for _, tc := range []struct {
				name, body string
				reject     bool
			}{
				{"qualified", "System.Address a; System.Location l=a;", false},
				{"bare", "Address a; Location l=a;", shadow != ""},
				{"reverse", "System.Location l; System.Address a=l;", true},
				{"schema_source", "Schema.Address a; System.Location l=a;", true},
				{"schema_target", "System.Address a; Schema.Location l=a;", true},
			} {
				t.Run(api+"/"+shadow+"/"+tc.name, func(t *testing.T) {
					result := AnalyzeAnonymous(index, tc.body, api)
					if result.HasErrors() != tc.reject {
						t.Fatalf("reject=%v diagnostics=%v", tc.reject, result.Diagnostics)
					}
				})
			}
		}
	}
}

func TestProjectSchemaAddressMethod(t *testing.T) {
	const caller = `public class Probe {
        public String city(Schema.Address address) { return address.getCity(); }
    }`
	for _, projectAddress := range []bool{false, true} {
		name := "schema record"
		files := map[string]string{"Probe.cls": caller}
		if projectAddress {
			name = "project class"
			files["Schema.cls"] = `public class Schema {
                public class Address { public String getCity() { return 'Paris'; } }
            }`
		}
		t.Run(name, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, files, "67.0")
			if projectAddress {
				if result.HasErrors() {
					t.Fatalf("project method rejected: %v", result.Diagnostics)
				}
			} else if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA008") {
				t.Fatalf("expected record call diagnostic: %v", result.Diagnostics)
			}
		})
	}
}

func TestProjectAccountRecalculateFormulas(t *testing.T) {
	const method = "public String recalculateFormulas() { return 'ok'; }"
	for _, tc := range []struct{ receiver, file, declaration string }{
		{"Account", "Account.cls", "public class Account { " + method + " }"},
		{"Schema.Address", "Schema.cls", "public class Schema { public class Address { " + method + " } }"},
	} {
		files := map[string]string{
			tc.file:     tc.declaration,
			"Probe.cls": "public class Probe { public String run(" + tc.receiver + " a) { return 'result=' + a.recalculateFormulas(); } }",
		}
		for _, api := range []string{"56.0", "67.0"} {
			t.Run(tc.receiver+"/"+api, func(t *testing.T) {
				if result := analyzeDeclarationProjectWithAPIVersion(t, files, api); result.HasErrors() {
					t.Fatalf("project method rejected: %v", result.Diagnostics)
				}
			})
		}
	}
}
