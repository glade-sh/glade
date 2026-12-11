package project

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestScratchSiteSeedUsesDeployedMetadata(t *testing.T) {
	for _, tc := range []struct {
		name, file, metadata, config, ignore string
		seed                                 bool
	}{
		{name: "capability only"},
		{name: "sample outside package", file: "samples/sites/Demo.site-meta.xml"},
		{name: "ignored site", file: "force-app/sites/Demo.site-meta.xml", ignore: "**/Demo.site-meta.xml"},
		{name: "static resource payload", file: "force-app/staticresources/ReviewBundle/sites/Demo.site-meta.xml"},
		{name: "document payload", file: "force-app/documents/Maps/Campus.site"},
		{name: "outside a sites directory", file: "force-app/main/default/pages/Demo.site-meta.xml"},
		{name: "packaged site", file: "force-app/sites/Demo.site-meta.xml", seed: true},
		{name: "experience bundle", file: "force-app/main/default/experiences/Demo1.site-meta.xml", metadata: `<?xml version="1.0" encoding="UTF-8"?>
<ExperienceBundle xmlns="http://soap.sforce.com/2006/04/metadata">
    <type>ChatterNetworkPicasso</type>
    <urlPathPrefix>demo1</urlPathPrefix>
</ExperienceBundle>`},
		// Unreadable site metadata must not stop Load; it stays a site file.
		{name: "blank site metadata", file: "force-app/sites/Demo.site-meta.xml", metadata: "\n", seed: true},
		{name: "truncated site metadata", file: "force-app/sites/Demo.site-meta.xml", metadata: "<CustomSite", seed: true},
		{name: "non-UTF-8 site metadata", file: "force-app/sites/Demo.site-meta.xml", metadata: `<?xml version="1.0" encoding="ISO-8859-1"?><CustomSite/>`, seed: true},
		{name: "site in a staticresources subfolder", file: "force-app/main/default/sites/staticresources/Demo.site-meta.xml", seed: true},
		{name: "site in a documents subfolder", file: "force-app/main/default/sites/documents/Demo.site-meta.xml", seed: true},
		{name: "Documents feature folder", file: "force-app/Documents/main/default/sites/Demo.site-meta.xml", seed: true},
		{name: "StaticResources feature folder", file: "force-app/StaticResources/main/default/sites/Demo.site-meta.xml", seed: true},
		{name: "deployed network", file: "force-app/networks/Demo.network", metadata: "<Network/>", seed: true},
		{name: "extra metadata", file: "../shared/sites/Demo.site", config: "project:\n  extraMetadataDirs: [../shared]\n", seed: true},
		{name: "explicit local seed", config: "org:\n  features: [Sites]\n", seed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "project")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"54.0"}`)
			writeFile(t, filepath.Join(root, "force-app/classes/Example.cls"), "public class Example {}")
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["Sites","Communities"]}`)
			if tc.file != "" {
				metadata := tc.metadata
				if metadata == "" {
					metadata = "<CustomSite/>"
				}
				writeFile(t, filepath.Join(root, tc.file), metadata)
			}
			if tc.config != "" {
				writeFile(t, filepath.Join(root, "glade.yml"), tc.config)
			}
			if tc.ignore != "" {
				writeFile(t, filepath.Join(root, ".forceignore"), tc.ignore+"\n")
			}
			p, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}
			features := RuntimeOrgShapeFeatures(p)
			if seed := !slices.Contains(features, SiteCapabilityOnly); seed != tc.seed {
				t.Errorf("seed Site = %t, want %t", seed, tc.seed)
			}
		})
	}
}

// A SiteDotCom export in siteDotComSites shares the .site suffix with
// CustomSite. Its content is binary and must not reach site seeding, which
// parses every site file as CustomSite XML.
func TestSiteDotComContentIsNotASiteFile(t *testing.T) {
	root := filepath.Join(t.TempDir(), "project")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"54.0"}`)
	writeFile(t, filepath.Join(root, "force-app/classes/Example.cls"), "public class Example {}")
	customSite := filepath.Join(root, "force-app/sites/Demo.site-meta.xml")
	writeFile(t, customSite, `<CustomSite xmlns="http://soap.sforce.com/2006/04/metadata"><siteType>ChatterNetwork</siteType></CustomSite>`)
	content := filepath.Join(root, "force-app/siteDotComSites/Demo1.site")
	writeFile(t, content, "{\"header\":1}\x00\xc6\x9b\xff binary export")
	contentMeta := filepath.Join(root, "force-app/siteDotComSites/Demo1.site-meta.xml")
	writeFile(t, contentMeta, `<?xml version="1.0" encoding="UTF-8"?>
<SiteDotCom xmlns="http://soap.sforce.com/2006/04/metadata">
    <label>Demo1</label>
    <siteType>ChatterNetworkPicasso</siteType>
</SiteDotCom>`)
	p, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.SiteFiles, []string{customSite}) {
		t.Errorf("SiteFiles = %v, want only %s", p.SiteFiles, customSite)
	}
	// Both stay project inputs for the read-only identity check.
	if want := []string{content, contentMeta}; !slices.Equal(p.ExperienceBundleMetaFiles, want) {
		t.Errorf("ExperienceBundleMetaFiles = %v, want %v", p.ExperienceBundleMetaFiles, want)
	}
}
