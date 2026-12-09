package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestStandardCustomFieldExplicitUserModeAPIGrid(t *testing.T) {
	const fixture = "testdata/conformance/standard_custom_field_policy"
	classes := []string{"PolicyProbe62", "PolicyProbe67"}
	grid := readNativeTSV(t, filepath.Join(fixture, "user_mode_grid.tsv"))
	if len(grid) != 296 {
		t.Fatalf("got %d native grid rows, want 296", len(grid))
	}

	// org.tsv also supplies the granted-field controls and the partial
	// insert observations at the two original fixture versions.
	original := make(map[string]string)
	for _, row := range readNativeTSV(t, filepath.Join(fixture, "org.tsv")) {
		if (row["api"] == "62.0" || row["api"] == "67.0") && strings.HasSuffix(row["method"], "_user") {
			class := "PolicyProbe" + strings.TrimSuffix(row["api"], ".0")
			original[class+"."+row["method"]] = row["observation"]
		}
	}
	if len(original) != 24 {
		t.Fatalf("got %d explicit user-mode fixture rows, want 24", len(original))
	}

	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			want := make(map[string]string)
			for name, observation := range original {
				// Only the original API 62 and 67 fixtures supply the missing
				// partial-result rows. The granted controls succeed at each API.
				if strings.Contains(name, ".A_") || ((version == 62 || version == 67) && strings.HasSuffix(name, "_dbi_f_user")) {
					want[name] = observation
				}
			}
			for _, row := range grid {
				if row["api"] == api {
					name := row["class"] + "." + row["method"]
					if _, known := original[name]; !known {
						t.Fatalf("unknown native probe %s", name)
					}
					if _, duplicate := want[name]; duplicate {
						t.Fatalf("duplicate native outcome for %s", name)
					}
					want[name] = row["observation"]
				}
			}

			if len(want) != len(original) {
				t.Fatalf("got %d expected results, want %d", len(want), len(original))
			}

			root := t.TempDir()
			copyTreePlain(t, filepath.Join(fixture, "project"), root)
			for _, class := range classes {
				meta := filepath.Join(root, "force-app/main/default/classes", class+".cls-meta.xml")
				writeFile(t, meta, "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}

			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: classes, Filter: "_user", NoDiskCache: true, Parallelism: 1,
			})
			for _, suite := range run.Suites {
				for _, tc := range suite.Cases {
					name := tc.ClassName + "." + tc.MethodName
					expected, ok := want[name]
					if !ok || tc.Problem == nil {
						t.Fatalf("unexpected result for %s: %s", name, tc.Status)
					}
					delete(want, name)
					principal, operation, _ := strings.Cut(tc.MethodName, "_")
					field := "Probe_A__c"
					if principal == "B" {
						field = "Probe_B__c"
					}
					expected = fmt.Sprintf("Assertion Failed: %s %s ps=%t => %s", operation, field, principal != "Anops", expected)
					if string(tc.Status) != "fail" || tc.Problem.Type != "System.AssertException" || tc.Problem.NativeResultMessage() != expected {
						t.Errorf("%s: native %q, Glade %q", name, expected, tc.Problem.Message)
					}
				}
			}
			if len(want) != 0 {
				t.Fatalf("missing observations: %v", want)
			}
		})
	}
}
