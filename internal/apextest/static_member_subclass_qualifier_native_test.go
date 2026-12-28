package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// A static variable belongs to its declaring class alone: a subclass name,
// nested or top level, does not reach it, to read or to write. A static
// method is reached through a subclass name, and a nested class of the
// enclosing class wins over one the calling class inherits.
//
// NATIVE static_member_subclass_qualifier internal/apextest/testdata/conformance/static_member_subclass_qualifier/org.tsv:2-89 saved 50.0,62.0,67.0,68.0
func TestStaticMemberSubclassQualifierMatchesNative(t *testing.T) {
	inBothTiers(t, checkStaticMemberSubclassQualifier)
}

func checkStaticMemberSubclassQualifier(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "static_member_subclass_qualifier")
	rows := readRouteRows(t, dir)
	if len(rows) != 88 {
		t.Fatalf("%d native rows, want 88", len(rows))
	}
	class := func(id string) string {
		source := readFixtureFile(t, filepath.Join(dir, "anonymous", id+".apex"))
		start := strings.Index(source, "R2S")
		return source[start : start+strings.IndexAny(source[start:], ".(")]
	}
	gaps := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "gaps.tsv")) {
		for _, api := range strings.Fields(row["apis"]) {
			gaps[row["id"]+"/"+api] = row["glade"]
		}
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			addClass := func(root, name string) {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, readFixtureFile(t, filepath.Join(dir, "variants", name+".cls")))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			// Every class deploys together; the ones that compile then run.
			var accepted []string
			deployed := newRouteRowsFixture(t, dir, api, func(root string) {
				for _, row := range rows {
					if row.fields["api"] != api {
						continue
					}
					addClass(root, class(row.fields["id"]))
					if row.fields["compiled"] == "true" {
						accepted = append(accepted, class(row.fields["id"]))
					}
				}
			})
			problems := map[string]string{}
			for _, d := range deployed.projectErrors() {
				name := strings.TrimSuffix(filepath.Base(d.File), ".cls")
				problems[name] += name + ": " + routeRowsDiagnosticText(d) + "@" + routeRowsDiagnosticPosition(d)
			}
			f := newRouteRowsFixture(t, dir, api, func(root string) {
				for _, name := range accepted {
					addClass(root, name)
				}
			})
			for _, row := range rows {
				if row.fields["api"] != api {
					continue
				}
				name := class(row.fields["id"])
				if row.fields["compiled"] != "true" {
					if want := row.fields["outcome"] + "@" + row.fields["position"]; problems[name] != want {
						t.Errorf("%s %s\nGlade  %q\nnative %q", row.cite("static_member_subclass_qualifier", dir), row.fields["id"], problems[name], want)
					}
					continue
				}
				if problems[name] != "" {
					t.Errorf("%s %s\nGlade  %q\nnative compiles", row.cite("static_member_subclass_qualifier", dir), row.fields["id"], problems[name])
					continue
				}
				program, err := vm.CompileAnonymousWithOptions(f.anonymousSource(row.fields["id"]+".apex"), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				_, err = f.machine().Execute(program)
				if err == nil {
					t.Errorf("%s passed, native stops at its assertion", row.fields["id"])
					continue
				}
				want, gap := gaps[row.fields["id"]+"/"+api]
				if !gap {
					want = row.fields["outcome"]
				}
				if got := api68RuntimeErrorText(err); got != want {
					t.Errorf("%s %s\nGlade  %q\nnative %q", row.cite("static_member_subclass_qualifier", dir), row.fields["id"], got, row.fields["outcome"])
				}
			}
		})
	}
}
