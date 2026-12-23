package project

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/config"
)

// EffectiveOrgShapeFeatures reports the org shape of the effective project:
// the project root plus every loaded dependency view (dependencyPaths and SFDX
// package dependencies resolved to source, managed-package sources and package
// shims, at any depth). Those views deploy into the same org, so a feature that
// any of them declares or evidences belongs to the org. The root's features
// come first, so a project without contributing dependencies keeps exactly
// OrgShapeFeatures(p.Root).
func EffectiveOrgShapeFeatures(p Project) []string {
	return effectiveOrgShapeFeatures(p, nil)
}

func effectiveOrgShapeFeatures(p Project, deployed *scratchOrgDefinition) []string {
	var features []string
	for _, root := range effectiveOrgShapeRoots(p) {
		if deployed != nil && root == p.Root {
			features = append(features, orgShapeFeaturesForProject(p, deployed)...)
		} else {
			features = append(features, orgShapeFeatures(p.inputs, root)...)
		}
	}
	return dedupeStrings(features)
}

// EffectiveOrgShapeInputFiles lists OrgShapeInputFiles for every root that
// EffectiveOrgShapeFeatures reads, so dependency evidence edits invalidate
// caches keyed on the org shape.
func EffectiveOrgShapeInputFiles(p Project) []string {
	var paths []string
	for _, root := range effectiveOrgShapeRoots(p) {
		paths = append(paths, OrgShapeInputFiles(root)...)
	}
	return dedupeStrings(paths)
}

// SiteCapabilityOnly is a runtime seed instruction. It is consumed before
// the scratch capabilities are installed in the org's feature profile.
const SiteCapabilityOnly = "__glade_site_capability_only"

// RuntimeOrgShapeFeatures includes seed policy in the project org cache key.
func RuntimeOrgShapeFeatures(p Project) []string {
	features := StandardFieldPolicyFeatures(p)
	if !slices.ContainsFunc(features, enablesSiteShape) || len(p.SiteFiles) > 0 || len(p.NetworkFiles) > 0 {
		return features
	}
	// A standalone project's inventory can establish that no Site was deployed.
	// A package dependency or shim can supply metadata outside that inventory.
	if len(p.ManagedPackageDependencies) > 0 || len(p.PackageShims) > 0 {
		return features
	}
	cfg, _, err := config.LoadNearestWithInputs(p.Root, p.inputs)
	if (err != nil && err != config.ErrNotFound) || slices.ContainsFunc(cfg.Org.Features, enablesSiteShape) {
		return features
	}
	return append(features, SiteCapabilityOnly)
}

func enablesSiteShape(feature string) bool {
	name, _, _ := strings.Cut(strings.TrimSpace(feature), ":")
	switch strings.ToLower(name) {
	case "sites", "communities", "flowsites", "networksenabled":
		return true
	}
	return false
}

func effectiveOrgShapeRoots(p Project) []string {
	var roots []string
	seenRoots := map[string]bool{}
	seenProjects := map[*Project]bool{}
	var visit func(*Project)
	visit = func(current *Project) {
		if current == nil || seenProjects[current] {
			return
		}
		seenProjects[current] = true
		if current.Root != "" {
			root := filepath.Clean(current.Root)
			if !seenRoots[root] {
				seenRoots[root] = true
				roots = append(roots, current.Root)
			}
		}
		for _, dep := range current.ManagedPackageDependencies {
			if dep.Status == "loaded" {
				visit(dep.Project)
			}
		}
		for _, shim := range current.PackageShims {
			if shim.Status == "loaded" {
				visit(shim.Project)
			}
		}
	}
	visit(&p)
	return roots
}
