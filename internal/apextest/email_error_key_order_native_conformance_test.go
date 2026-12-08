package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestEmailErrorKeyOrderNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g2p_email_error_key_order/"
	cases := readScopeRunnerTSV(t, dir+"cases.tsv", []string{"case", "route", "source"})
	rows := readScopeRunnerTSV(t, dir+"org.tsv", []string{"case", "api", "route", "observed"})
	if len(cases) != 37 || len(rows) != 19*len(cases) {
		t.Fatalf("incomplete capture: %d cases, %d observations", len(cases), len(rows))
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			org := orgFromIndex(typesys.Index{})
			org.APIVersion = api
			for i, c := range cases {
				n := (version-50)*len(cases) + i
				row := rows[n]
				if row[0] != c[0] || row[1] != api || row[2] != c[1] {
					t.Fatalf("capture mismatch at org.tsv:%d for %s/%s", n+2, c[0], api)
				}
				citation := fmt.Sprintf("NATIVE %s %sorg.tsv:%d %s %s", c[0], dir, n+2, row[2], api)
				source := "Object r; " + c[2]
				switch row[2] {
				case "anonymous":
					program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatalf("%s: %v", citation, err)
					}
					machine := vm.New(nil)
					machine.SetOrg(&org)
					result, err := machine.Execute(program)
					if err != nil {
						t.Errorf("%s: %v", citation, err)
						continue
					}
					v, ok := result.Vars["r"]
					if !ok || v.Kind != vm.ValueString || v.Text != row[3] {
						t.Errorf("%s: got %q, want %q", citation, v.Text, row[3])
					}
				case "istest":
					root := t.TempDir()
					class := fmt.Sprintf("EmailKeyProjection%d", version)
					writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
					path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
					writeFile(t, path, "@IsTest private class "+class+" { @IsTest static void email() { "+source+" System.assert(false,'KEYORDER|'+r); } }")
					writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
					got := runIsTestRouteProbe(t, loadTestIndex(t, root), class, "email")
					if want := "Assertion Failed: KEYORDER|" + row[3]; got != want {
						t.Errorf("%s: got %q, want %q", citation, got, want)
					}
				default:
					t.Fatalf("%s: unknown route", citation)
				}
			}
		})
	}
}
