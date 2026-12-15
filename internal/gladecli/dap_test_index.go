package gladecli

import (
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/frontendcache"
	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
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
		result := frontendcache.LoadOrBuild(p, s, build)
		return sema.HistoricalPaymentLaunchIndex(result.Index, &result.Artifacts), nil
	}
	index, artifacts := build()
	return sema.HistoricalPaymentLaunchIndex(index, &artifacts), nil
}

// dapWarmIndexMatches verifies that the cached runtime observed every input
// the launch index used, including source discovery and absent sidecars.
func dapWarmIndexMatches(root string, runtime *startupcache.Entry, view *inputview.View, index typesys.Index) bool {
	if view.Err() != nil {
		return false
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
			return false
		}
	}
	// A frontend build may read Apex outside the shared input view. Compare
	// the captured bytes even when another declaration in the index is invalid.
	for path, hash := range files {
		switch strings.ToLower(filepath.Ext(path)) {
		case ".cls", ".trigger":
			digest, captured := index.SourceDigest(path)
			if !captured || hex.EncodeToString(digest[:]) != hash {
				return false
			}
		}
	}
	return true
}
