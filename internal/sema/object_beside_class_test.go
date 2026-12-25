package sema

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/typesys"
)

// A class can have the name of a standard object: one of the project, one of a
// package without a namespace, or an inner class. A class that reads a child
// relationship of the object, in a method or where it initializes a field, must
// not take the name from the classes that are checked after it, whichever way
// the project is checked.
func TestObjectReadEarlierDoesNotHideAClass(t *testing.T) {
	const metadata = `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`
	for _, object := range []struct{ name, relationship string }{{"Order", "OrderItems"}, {"Account", "Contacts"}, {"Task", "Attachments"}} {
		for _, holder := range []string{"project", "package", "inner"} {
			t.Run(object.name+" of the "+holder, func(t *testing.T) {
				findings := func(initial, reads string) (plain, incremental string) {
					own, inner := "public class "+object.name+" { public Integer mine; }", ""
					if holder == "inner" {
						inner = own
					}
					classes := map[string]string{
						"Earlier": "public class Earlier { public static Schema." + object.name + " so; public static Object start = " + initial + "; public Object read() { return " + reads + "; } }",
						"Later": "public class Later { " + inner + " public " + object.name + " o; public Object known() { return o.mine; }\n" +
							" public Object missing() { return o." + object.relationship + "; } }",
					}
					if holder == "project" {
						classes[object.name] = own
					}
					root := t.TempDir()
					incrementalWrite(t, root, "sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
					for name, body := range classes {
						incrementalWrite(t, root, "force-app/main/default/classes/"+name+".cls", body)
						incrementalWrite(t, root, "force-app/main/default/classes/"+name+".cls-meta.xml", metadata)
					}
					loaded := incrementalLoad(t, root)
					if holder == "package" {
						loaded.index.Types = append(loaded.index.Types, typesys.TypeSymbol{
							Kind: apexast.DeclarationClass, Name: object.name, LocalName: object.name, Modifiers: []string{"public"}, Dependency: true,
							Members: []typesys.MemberSymbol{{Kind: apexast.DeclarationField, Name: "mine", Type: "Integer", Modifiers: []string{"public"}}},
						})
					}
					text := func(result Result) string {
						var out []string
						for _, d := range result.Diagnostics {
							out = append(out, fmt.Sprintf("%s %s %d:%d", filepath.Base(d.File), d.Message, d.Range.Start.Line, d.Range.Start.Column))
						}
						return strings.Join(out, "\n")
					}
					result, _ := NewIncrementalState().Analyze(loaded.index, incrementalOptions(&loaded.artifacts))
					return text(AnalyzeWithOptions(loaded.index, incrementalOptions(&loaded.artifacts))), text(result)
				}
				want, _ := findings("null", "null")
				if strings.Contains(want, "mine") || strings.Contains(want, "Earlier.cls") {
					t.Fatalf("findings before the object is read: %q", want)
				}
				if holder != "package" && (strings.Contains(want, "\n") || !strings.Contains(want, object.relationship)) {
					t.Fatalf("findings before the object is read: %q, want only that the class has no %s", want, object.relationship)
				}
				relationship := "so." + object.relationship
				for _, reads := range [][2]string{{relationship, "null"}, {"null", relationship}} {
					if plain, incremental := findings(reads[0], reads[1]); plain != want || incremental != want {
						t.Errorf("after a class that reads the object (field %s, method %s):\nfull check        %q\nincremental check %q\nwant              %q", reads[0], reads[1], plain, incremental, want)
					}
				}
			})
		}
	}
}
