package typesys

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
)

// A class whose companion metadata declares a source version below the
// checked window floor runs at the floor's behavior (its symbol carries the
// floor version, so every version-gated surface compares against 50.0) and
// the index reports one clear warning naming the requested version. No
// silent parity claim is left for a version Glade has not checked.
func TestBuildRunsBelowFloorClassVersionAtFloorWithOneWarning(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "force-app", "main", "default", "classes", "FloorProbe.cls")
	writeFile(t, path, "public class FloorProbe { public void run() {} }")
	writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>43.0</apiVersion><status>Active</status></ApexClass>`)

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	idx := Build(p, schema.Schema{})
	if len(idx.Types) != 1 {
		t.Fatalf("indexed %d types, want 1: %#v", len(idx.Types), idx.Types)
	}
	if got := idx.Types[0].RequestedAPIVersion; got != "43.0" {
		t.Fatalf("requested API = %q, want 43.0", got)
	}
	if got := idx.Types[0].EffectiveAPIVersion; got != "50.0" {
		t.Fatalf("effective API version = %q, want the floor 50.0", got)
	}
	var warnings []diagnostic.Diagnostic
	for _, d := range idx.Diagnostics {
		if d.Severity == diagnostic.Warning {
			warnings = append(warnings, d)
		}
	}
	if len(warnings) != 1 {
		t.Fatalf("warnings = %#v, want exactly one floor diagnostic", warnings)
	}
	for _, want := range []string{"43.0", "50.0"} {
		if !strings.Contains(warnings[0].Message, want) {
			t.Fatalf("floor warning %q does not name %q", warnings[0].Message, want)
		}
	}
}

func TestBuildKeepsAtAndAboveFloorClassVersionsSilent(t *testing.T) {
	for _, version := range []string{"50.0", "61.0", "67.0"} {
		root := t.TempDir()
		path := filepath.Join(root, "force-app", "main", "default", "classes", "WindowProbe.cls")
		writeFile(t, path, "public class WindowProbe { public void run() {} }")
		writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+version+`</apiVersion><status>Active</status></ApexClass>`)
		p, err := project.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		idx := Build(p, schema.Schema{})
		if len(idx.Types) != 1 || idx.Types[0].EffectiveAPIVersion != version {
			t.Fatalf("API %s: indexed %#v", version, idx.Types)
		}
		for _, d := range idx.Diagnostics {
			if d.Severity == diagnostic.Warning && strings.Contains(d.Message, "floor") {
				t.Fatalf("API %s: unexpected floor warning %#v", version, d)
			}
		}
	}
}

func TestRequestedSourceVersionChangesProjectIdentity(t *testing.T) {
	first := project.Project{Root: t.TempDir(), SourceAPIVersion: "50.0", RequestedSourceAPIVersion: "29.0"}
	second := first
	second.RequestedSourceAPIVersion = "30.0"
	if incrementalProjectConfigForIdentity(first).RequestedSourceAPIVersion == incrementalProjectConfigForIdentity(second).RequestedSourceAPIVersion {
		t.Fatal("distinct requested versions have the same project identity")
	}
}
