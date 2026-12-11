package startupcache

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

const deployedSiteMetadataPath = "sites/SyntheticRoot.site-meta.xml"

func TestSetupMetadataInputsInvalidateStartupCache(t *testing.T) {
	for _, path := range []string{deployedSiteMetadataPath, "settings/BusinessHours.settings-meta.xml", "duplicateRules/Contact.Grove.duplicateRule-meta.xml"} {
		t.Run(path, func(t *testing.T) {
			root := t.TempDir()
			writeStartupCacheTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
			target := filepath.Join(root, "force-app", "main", "default", path)
			writeMetadata := func(prefix string) {
				content := "<Metadata>" + prefix + "</Metadata>"
				if path == deployedSiteMetadataPath {
					content = "<CustomSite><siteType>Visualforce</siteType><urlPathPrefix>" + prefix + "</urlPathPrefix></CustomSite>"
				}
				writeStartupCacheTestFile(t, target, content)
			}
			buildEntry := func() Entry {
				loaded, err := project.Load(root)
				if err != nil {
					t.Fatal(err)
				}
				org := storage.NewOrgState()
				if path == deployedSiteMetadataPath {
					storage.ApplyProjectOrgShape(&org, []string{"Sites"})
					if err := resource.ApplyProjectSites(&org, loaded, loaded.ReadFile); err != nil {
						t.Fatal(err)
					}
				}
				return NewEntry(root, loaded, typesys.Index{}, org, CompiledRuntime{})
			}
			writeMetadata("before")
			entry := buildEntry()
			if !Fresh(&entry, root, Version) {
				t.Fatal("initial cache entry is stale")
			}
			before, err := os.Stat(target)
			if err != nil {
				t.Fatal(err)
			}
			writeMetadata("afterx")
			if err := os.Chtimes(target, before.ModTime(), before.ModTime()); err != nil {
				t.Fatal(err)
			}
			if Fresh(&entry, root, Version) {
				t.Fatal("setup metadata edit did not invalidate startup cache")
			}
			if path == deployedSiteMetadataPath {
				rebuilt := buildEntry()
				details := storage.SiteDetailReadView(&rebuilt.Org).Objects["SiteDetail"].Records
				if len(details) != 1 {
					t.Fatalf("rebuilt startup state has %d SiteDetail rows, want one", len(details))
				}
				for _, detail := range details {
					if got := detail.Fields["SecureUrl"].String; got != "https://local.glade.example/afterx" {
						t.Errorf("rebuilt SiteDetail URL = %q", got)
					}
				}
			}
		})
	}
}

func TestStartupCacheRejectsLegacySiteSnapshot(t *testing.T) {
	root := t.TempDir()
	writeStartupCacheTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeStartupCacheTestFile(t, filepath.Join(root, "force-app", "main", "default", deployedSiteMetadataPath),
		"<CustomSite><siteType>Visualforce</siteType><masterLabel>Synthetic Root</masterLabel></CustomSite>")
	loaded, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name            string
		legacy, current int
	}{
		{"test", 17, Version},
		{"dap", 31, DAPCacheVersion},
		{"test rolling", 20, Version},
		{"dap rolling", 35, DAPCacheVersion},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := NewEntry(root, loaded, typesys.Index{}, storage.NewOrgState(), CompiledRuntime{})
			entry.Version = tc.current
			if !Fresh(&entry, root, tc.current) {
				t.Fatal("current cache entry is stale")
			}
			// Keep the current source manifest so the version alone must
			// reject the snapshot whose org predates the SiteDetail object.
			entry.Version = tc.legacy
			if Fresh(&entry, root, tc.current) {
				t.Fatalf("accepted pre-SiteDetail cache version %d", tc.legacy)
			}
		})
	}
}

func TestStartupCacheRejectsSnapshotWithUnpackagedSite(t *testing.T) {
	root := t.TempDir()
	writeStartupCacheTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	metadata := filepath.Join(root, "force-app", "main", "default")
	site := filepath.Join(metadata, deployedSiteMetadataPath)
	writeStartupCacheTestFile(t, site, "<CustomSite/>")
	writeStartupCacheTestFile(t, filepath.Join(metadata, "staticresources/Stray.site-meta.xml"), "<CustomSite/>")
	loaded, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	current := NewEntry(root, loaded, typesys.Index{}, storage.NewOrgState(), CompiledRuntime{})
	if !Fresh(&current, root, Version) {
		t.Fatal("current cache entry is stale")
	}

	// The previous discovery rule kept the Site even though conversion failed.
	loaded.SiteFiles = []string{site}
	previous := NewEntry(root, loaded, typesys.Index{}, storage.NewOrgState(), CompiledRuntime{})
	if Fresh(&previous, root, Version) {
		t.Fatal("accepted a snapshot containing a Site from a rejected package")
	}
}
