package resource

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestApplyProjectSitesKeepsOneDetailPerSite(t *testing.T) {
	p := project.Project{SiteFiles: []string{"sites/Root.site", "sites/ROOT.site-meta.xml"}}
	read := func(path string) ([]byte, error) {
		return []byte("<CustomSite><siteType>Visualforce</siteType><masterLabel>Root</masterLabel></CustomSite>"), nil
	}
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{"Sites"})
	for range 2 {
		if err := ApplyProjectSites(&org, p, read); err != nil {
			t.Fatal(err)
		}
	}
	sites, details := org.Objects["Site"].Records, storage.SiteDetailReadView(&org).Objects["SiteDetail"].Records
	if len(sites) != 1 || len(details) != 1 {
		t.Fatalf("got %d sites and %d details, want one of each", len(sites), len(details))
	}
	for id, site := range sites {
		for _, detail := range details {
			if site.Fields["Name"].String != "Root" || detail.Fields["DurableId"].String != string(storage.IDIdentityKey(id)) {
				t.Fatal("duplicate metadata did not preserve the original Site and its durable key")
			}
		}
	}
}

func TestApplyProjectSitesIdentifiesCustomSiteByDocumentElement(t *testing.T) {
	root := t.TempDir()
	for path, body := range map[string]string{
		"sites/Root.site-meta.xml":                          "<?xml version=\"1.0\"?>\n<!-- deployed -->\n<CustomSite><siteType>Visualforce</siteType><masterLabel>Root</masterLabel></CustomSite>",
		"experiences/Portal.site-meta.xml":                  "<ExperienceBundle><label>Portal</label></ExperienceBundle>",
		"staticresources/Bundle/sites/sample.site-meta.xml": "<sample/>",
		"docs/Notes.site":                                   "plain notes & comments",
		"visualforce/Stray.site-meta.xml":                   "<CustomSite><siteType>Visualforce</siteType><masterLabel>Stray</masterLabel></CustomSite>",
		"supplemental/sites/Supplemental.site-meta.xml":     "<CustomSite><siteType>Visualforce</siteType><masterLabel>Supplemental</masterLabel><urlPathPrefix>extra</urlPathPrefix></CustomSite>",
	} {
		writeFile(t, filepath.Join(root, "force-app", path), body)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{"Sites"})
	if err := ApplyProjectSites(&org, p, p.ReadFile); err != nil {
		t.Fatal(err)
	}
	names := make(map[string]bool)
	for _, site := range org.Objects["Site"].Records {
		names[site.Fields["Name"].String] = true
	}
	if len(names) != 2 || !names["Root"] || !names["Supplemental"] {
		t.Fatalf("deployed Sites = %v, want only the CustomSite documents", names)
	}
	for _, file := range []string{"sites/Broken.site", "sites/Broken.site-meta.xml"} {
		p.SiteFiles = []string{file}
		for _, broken := range []string{"", " \n\t", "<?xml version=\"1.0\"?>", "<CustomSite", "<CustomSite><active>maybe</active></CustomSite>"} {
			if err := ApplyProjectSites(&org, p, func(string) ([]byte, error) { return []byte(broken), nil }); err == nil {
				t.Errorf("%s accepted malformed CustomSite metadata %q", file, broken)
			}
		}
	}
}
