package typesys

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
)

func TestFrontendSnapshotPlainTriggerWork(t *testing.T) {
	root := t.TempDir()
	p := project.Project{Root: root, SourceAPIVersion: "68.0"}
	for i := 0; i < 500; i++ {
		name := fmt.Sprintf("Collect%d", i)
		path := filepath.Join(root, name+".trigger")
		writeFile(t, path, "trigger "+name+" on Account (before insert) { Set<Id> ids = new Set<Id>{}; }")
		p.ApexFiles = append(p.ApexFiles, path)
	}
	index, artifacts := BuildWithArtifacts(p, schema.Schema{})
	data, err := EncodeFrontendSnapshot(index, &artifacts)
	if err != nil {
		t.Fatal(err)
	}
	parses := 0
	previous := apexast.SetSourceObserver(func(text string) {
		if strings.Contains(text, "Set<Id> ids") {
			parses++
		}
	})
	defer apexast.SetSourceObserver(previous)
	restored, sources, err := RestoreFrontendSnapshot(p, schema.Schema{}, data)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.Triggers) != 500 {
		t.Fatal(len(restored.Triggers))
	}
	for _, tr := range restored.Triggers {
		src, ok := sources.SourceForTrigger(tr)
		if !ok || tr.TriggerSource() == nil || tr.TriggerSource().HasMembers() {
			t.Fatal(tr.Name)
		}
		text := src.NormalizedString()
		if parts := tr.TriggerSource().Parts(tr.File, text); parts.Statements != text || len(parts.Members) != 0 {
			t.Fatal(tr.Name)
		}
	}
	if parses != 0 {
		t.Errorf("restoring and reading 500 plain triggers took %d parses", parses)
	}
}
