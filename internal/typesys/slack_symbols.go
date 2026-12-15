package typesys

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/slacklocal"
)

// SlackCatalog is the immutable Slack app and view metadata of this project.
func (idx Index) SlackCatalog() *slacklocal.Catalog {
	return idx.slackCatalog
}

func loadSlackCatalog(p project.Project) (*slacklocal.Catalog, error) {
	if len(p.SlackAppFiles)+len(p.SlackViewFiles) == 0 {
		return nil, nil
	}
	return slacklocal.Load(p)
}

func appendSlackResourceSymbols(idx *Index, p project.Project) {
	catalog, err := loadSlackCatalog(p)
	if err != nil {
		idx.Diagnostics = append(idx.Diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error, Code: "GLADESLACK001", Message: err.Error(),
		})
		return
	}
	idx.slackCatalog = catalog
	appendAssetTypes := func(names []string, parent, returnType string) {
		seen := make(map[string]bool, len(names))
		appendAsset := func(name string) {
			key := strings.ToLower(name)
			if seen[key] {
				return
			}
			seen[key] = true
			idx.Types = append(idx.Types, TypeSymbol{
				Kind: apexast.DeclarationClass, Name: parent + "." + name,
				OwnerName: parent, LocalName: name, NestingDepth: 1, Dependency: true,
				Members: []MemberSymbol{{
					Kind: apexast.DeclarationMethod, Name: "get", Type: returnType,
					Modifiers: []string{"public", "static"},
				}},
			})
		}
		for _, name := range names {
			namespace, localName, qualified := strings.Cut(name, ".")
			if qualified {
				appendAsset(namespace + "__" + localName)
				if strings.EqualFold(namespace, p.Namespace) {
					appendAsset(localName)
				}
			} else {
				appendAsset(name)
			}
		}
	}
	appendAssetTypes(catalog.AppNames(), "Slack.App", "Slack.App")
	appendAssetTypes(catalog.ViewNames(), "Slack.View", "Slack.ViewReference")
}

func slackMetadataDigests(p project.Project) map[string]string {
	if len(p.SlackAppFiles)+len(p.SlackAppMetas)+len(p.SlackViewFiles)+len(p.SlackViewMetas) == 0 {
		return nil
	}
	digests := make(map[string]string)
	for _, files := range [][]string{p.SlackAppFiles, p.SlackAppMetas, p.SlackViewFiles, p.SlackViewMetas} {
		for _, path := range files {
			contents, err := p.ReadFile(path)
			if err != nil {
				digests[path] = "unreadable"
				continue
			}
			digests[path] = fmt.Sprintf("%x", sha256.Sum256(contents))
		}
	}
	return digests
}
