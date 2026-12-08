package gladecli

import (
	"fmt"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/frontendcache"
	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/typesys"
)

func loadDAPTestIndex(root string, view *inputview.View) (typesys.Index, error) {
	return loadDAPTestIndexWithBuilder(root, view, typesys.BuildWithArtifacts)
}

func loadDAPTestIndexWithBuilder(root string, view *inputview.View, builder func(project.Project, gladeschema.Schema) (typesys.Index, typesys.BuildArtifacts)) (typesys.Index, error) {
	p, err := project.LoadWithInputs(root, view)
	if err != nil {
		return typesys.Index{}, err
	}
	s, err := gladeschema.LoadProject(p)
	if err != nil {
		index, _ := builder(p, gladeschema.Schema{})
		index.Diagnostics = append(index.Diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESCHEMA001", Message: fmt.Sprintf("metadata schema load failed: %v", err)})
		return index, nil
	}
	build := func() (typesys.Index, typesys.BuildArtifacts) { return builder(p, s) }
	if apextest.ResolveDiskRuntimeCachePolicy(apextest.Options{}).Enabled {
		return frontendcache.LoadOrBuild(p, s, build).Index, nil
	}
	index, _ := build()
	return index, nil
}

// loadDAPWarmTestIndex returns an index only when the cached runtime observed
// every input the index used, including source discovery and absent sidecars.
func loadDAPWarmTestIndex(root string, runtime *startupcache.Entry) (*typesys.Index, error) {
	view := inputview.New()
	defer view.Close()
	index, err := dapTestIndexLoader(root, view)
	if view.Err() != nil {
		return nil, nil
	}
	observed := make(map[inputview.Observation]bool, len(runtime.Inputs))
	for _, input := range runtime.Inputs {
		input.ModTime = 0 // Content hashes identify file bytes across touches.
		observed[input] = true
	}
	// The compiler can supply source digests directly to the manifest without
	// reading those files through the cold build's input view.
	files := dapManifestHashes(root, runtime.Manifest)
	for _, input := range view.Observations() {
		input.ModTime = 0
		if observed[input] {
			continue
		}
		if input.Kind != "file" || !input.Exists || input.Err != "" || files[input.Path] != input.SHA256 {
			return nil, nil
		}
	}
	if err != nil {
		return nil, err
	}
	return &index, nil
}
