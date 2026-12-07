package resource

import (
	"encoding/xml"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// ApplyProjectSites loads deployed Visualforce Site records without establishing
// a Site request context.
func ApplyProjectSites(org *storage.OrgState, p project.Project, read func(string) ([]byte, error)) error {
	if org == nil || len(p.SiteFiles) == 0 ||
		!(org.HasFeature("Sites") || org.HasFeature("Communities") || org.HasFeature("NetworksEnabled")) {
		return nil
	}
	for _, file := range p.SiteFiles {
		data, err := read(file)
		if err != nil {
			return err
		}
		var metadata struct {
			XMLName       xml.Name `xml:"CustomSite"`
			Active        bool     `xml:"active"`
			MasterLabel   string   `xml:"masterLabel"`
			SiteType      string   `xml:"siteType"`
			URLPathPrefix string   `xml:"urlPathPrefix"`
		}
		if err := xml.Unmarshal(data, &metadata); err != nil {
			return fmt.Errorf("CustomSite metadata %s: %w", file, err)
		}
		if strings.TrimSpace(metadata.SiteType) != "Visualforce" {
			continue
		}
		name := filepath.Base(file)
		suffix := ".site"
		if strings.HasSuffix(strings.ToLower(name), ".site-meta.xml") {
			suffix = ".site-meta.xml"
		}
		name = name[:len(name)-len(suffix)]
		storage.SeedInitialProjectVisualforceSite(org, name, strings.TrimSpace(metadata.MasterLabel), strings.TrimSpace(metadata.URLPathPrefix), metadata.Active)
	}
	return nil
}
