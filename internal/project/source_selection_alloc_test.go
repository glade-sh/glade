package project_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestSelectedApexFilesNamespaceIndexAllocations(t *testing.T) {
	const files, extraRoots = 512, 64
	p := project.Project{SourceNamespaceRoots: map[string]string{"pkg": "ns"}}
	for i := range files {
		p.ApexFiles = append(p.ApexFiles, filepath.Join("pkg", "classes", fmt.Sprintf("c%d.cls", i)))
	}

	allocations := func() float64 {
		return testing.AllocsPerRun(3, func() {
			if !slices.Equal(p.SelectedApexFiles(), p.ApexFiles) {
				t.Fatal("selection changed file order or membership")
			}
		})
	}
	oneRoot := allocations()
	for i := range extraRoots {
		p.SourceNamespaceRoots[fmt.Sprintf("other%d", i)] = "other"
	}

	// Extra roots may allocate while building the index. Rebuilding it
	// for every file in both selection passes multiplies that cost.
	if extra := allocations() - oneRoot; extra > 4*extraRoots {
		t.Fatalf("%d extra namespace roots added %.0f allocations for %d files", extraRoots, extra, files)
	}
}
