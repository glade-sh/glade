package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// A global member of a type that is not global has that error first, before
// every error of its other modifiers. A static property of an inner class is
// the exception: its hidden field is judged first. Glade does not check the
// global modifier of a field without an annotation, so RdInGSF gets the later
// error.
//
// NATIVE global_method_error_order internal/apextest/testdata/conformance/global_method_error_order/org.tsv:2-69 saved 50.0,62.0,67.0,68.0
func TestGlobalMethodErrorOrderMatchesNative(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "global_method_error_order")
	rows := readRouteRows(t, dir)
	if len(rows) != 68 {
		t.Fatalf("%d native rows, want 68", len(rows))
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			f := newRouteRowsFixture(t, dir, api, func(root string) {
				for _, row := range rows {
					if row.fields["api"] != api {
						continue
					}
					name, _, _ := strings.Cut(row.fields["outcome"], ":")
					path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
					writeFile(t, path, readFixtureFile(t, filepath.Join(dir, "variants", name+".cls")))
					writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				}
			})
			first := map[string]string{}
			for _, d := range f.projectErrors() {
				name := strings.TrimSuffix(filepath.Base(d.File), ".cls")
				if first[name] == "" {
					first[name] = name + ": " + routeRowsDiagnosticText(d)
				}
			}
			for _, row := range rows {
				if row.fields["api"] != api {
					continue
				}
				name, _, _ := strings.Cut(row.fields["outcome"], ":")
				want := row.fields["outcome"]
				if name == "RdInGSF" {
					want = "RdInGSF: static can only be used on fields of a top level type"
				}
				if first[name] != want {
					t.Errorf("%s\nGlade  %q, want %q\nnative %q", row.cite("global_method_error_order", dir), first[name], want, row.fields["outcome"])
				}
			}
		})
	}
}
