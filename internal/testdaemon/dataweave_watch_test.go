package testdaemon

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/watch"
)

func TestDataWeaveWatcherReloadsScriptAndVisibility(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	source := filepath.Join(root, "force-app/main/default/dw/Echo.dwl")
	meta := source + "-meta.xml"
	writeFile(t, source, "output application/json\n---\n1")
	writeFile(t, meta, `<DataWeaveResource><isGlobal>false</isGlobal></DataWeaveResource>`)
	d, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	scope := d.WatchScopeSnapshot(root)
	before, err := watch.CaptureScope(scope)
	if err != nil {
		t.Fatal(err)
	}
	const updated = "output application/json\n---\n22"
	writeFile(t, source, updated)
	writeFile(t, meta, `<DataWeaveResource><isGlobal>true</isGlobal></DataWeaveResource>`)
	after, err := watch.CaptureScope(scope)
	if err != nil {
		t.Fatal(err)
	}
	changes := watch.DiffSnapshots(before, after)
	if len(changes) != 2 {
		t.Fatalf("changes = %+v, want script and companion edits", changes)
	}
	for _, change := range changes {
		if change.Kind != watch.FileKindDataWeaveResource || change.Op != watch.ChangeModified || change.Name != "Echo" {
			t.Fatalf("unexpected change: %+v", change)
		}
	}
	if err := d.UpdateChanges(changes); err != nil {
		t.Fatal(err)
	}
	registry, err := resource.LoadProject(d.project)
	if err != nil {
		t.Fatal(err)
	}
	if scripts := registry.DataWeaveResources; len(scripts) != 1 || scripts[0].Content != updated || !scripts[0].IsGlobal {
		t.Fatalf("updated scripts = %+v", scripts)
	}
}
