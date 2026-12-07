package typesys

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
)

// The v0.4.0 floor applies independently to the project and its class metadata.
func TestSourceFloorAdvisoriesForProjectAndClass(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"43.0"}`)
	path := filepath.Join(root, "force-app", "main", "default", "classes", "FloorFallback.cls")
	writeFile(t, path, "public class FloorFallback {}")
	writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>43.0</apiVersion><status>Active</status></ApexClass>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.SourceWarnings) != 1 {
		t.Errorf("expected one project floor warning: %v", p.SourceWarnings)
	}
	idx := Build(p, schema.Schema{})
	warnings := 0
	for _, d := range idx.Diagnostics {
		if d.Code == "GLADEVERSION001" {
			warnings++
		}
	}
	if warnings != 1 {
		t.Fatalf("expected one class floor warning: %#v", idx.Diagnostics)
	}
}
