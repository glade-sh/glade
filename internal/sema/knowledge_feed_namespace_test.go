package sema

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// The standard Knowledge__Feed has no spelling with the project namespace.
func TestKnowledgeFeedHasNoNamespacedType(t *testing.T) {
	for name, valid := range map[string]bool{"Knowledge__Feed": true, "nsx__Knowledge__Feed": false, "nsx__Nope__Feed": false, "nsx__Nope__Share": false} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			classes := filepath.Join(root, "force-app/main/default/classes")
			if err := os.MkdirAll(classes, 0o755); err != nil {
				t.Fatal(err)
			}
			writeSemaFile(t, filepath.Join(root, "sfdx-project.json"), `{"namespace":"nsx","sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			path := filepath.Join(classes, "Uses.cls")
			writeSemaFile(t, path, `public class Uses { public static void run() { List<`+name+`> a = [SELECT Id FROM `+name+`]; } }`)
			writeSemaFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			s, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			if result := Analyze(typesys.Build(p, s)); result.HasErrors() == valid {
				t.Fatalf("valid = %t, diagnostics: %v", valid, result.Diagnostics)
			}
		})
	}
}
