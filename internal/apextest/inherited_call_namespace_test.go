package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// A package prefix adds no enclosing declaration to the captured caller.
// NATIVE static_member_subclass_qualifier/org.tsv:58-61 bus_inherited_call
func TestInheritedCallInsideNamespace(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "static_member_subclass_qualifier")
	inBothTiers(t, func(t *testing.T) {
		for _, row := range readRouteRows(t, dir) {
			if row.fields["id"] != "bus_inherited_call" {
				continue
			}
			api := row.fields["api"]
			t.Run(api, func(t *testing.T) {
				f := newRouteRowsFixture(t, dir, api, func(root string) {
					writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"namespace":"pkg","sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
					classes := filepath.Join(root, "force-app", "main", "default", "classes")
					writeFile(t, filepath.Join(classes, "Bus.cls"), "public class Bus extends R2Outer {}")
					writeFile(t, filepath.Join(classes, "R2SBICall.cls"), readFixtureFile(t, filepath.Join(dir, "variants", "R2SBICall.cls")))
					for _, name := range []string{"Bus", "R2SBICall"} {
						writeFile(t, filepath.Join(classes, name+".cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
					}
				})
				program, err := vm.CompileAnonymousWithOptions(f.anonymousSource("bus_inherited_call.apex"), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := f.machine()
				machine.SetCurrentNamespace("pkg")
				_, err = machine.Execute(program)
				if err == nil || api68RuntimeErrorText(err) != row.fields["outcome"] {
					t.Errorf("got %v, want %s", err, row.fields["outcome"])
				}
			})
		}
	})
}
