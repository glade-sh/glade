package watch

import (
	"path/filepath"
	"strings"
)

type FileKind string

const (
	FileKindIgnored               FileKind = "ignored"
	FileKindTopology              FileKind = "topology"
	FileKindApexMetadata          FileKind = "apex_metadata"
	FileKindApexClass             FileKind = "apex_class"
	FileKindApexTrigger           FileKind = "apex_trigger"
	FileKindObjectMeta            FileKind = "object_metadata"
	FileKindNetworkMeta           FileKind = "network_metadata"
	FileKindSiteMeta              FileKind = "site_metadata"
	FileKindDataWeaveResource     FileKind = "dataweave_resource"
	FileKindSlackMeta             FileKind = "slack_metadata"
	FileKindFieldMeta             FileKind = "field_metadata"
	FileKindLightningWebComponent FileKind = "lwc_bundle"
	FileKindAuraBundle            FileKind = "aura_bundle"
	FileKindVisualforcePage       FileKind = "visualforce_page"
	FileKindVisualforceComponent  FileKind = "visualforce_component"
	FileKindStaticResource        FileKind = "static_resource"
	FileKindMetadata              FileKind = "metadata" // only in a Scope with AllMetadata
)

type FileClassification struct {
	Path       string   `json:"path"`
	Kind       FileKind `json:"kind"`
	Name       string   `json:"name,omitempty"`
	ObjectName string   `json:"objectName,omitempty"`
	Watchable  bool     `json:"watchable"`
}

func ClassifyPath(path string) FileClassification {
	clean := filepath.Clean(path)
	slash := filepath.ToSlash(clean)
	base := filepath.Base(clean)
	lowerBase := strings.ToLower(base)
	lowerSlash := strings.ToLower(slash)
	folder := filepath.Base(filepath.Dir(lowerSlash))

	switch {
	case lowerBase == "sfdx-project.json" || lowerBase == "glade.yml" || lowerBase == ".forceignore":
		return FileClassification{
			Path:      clean,
			Kind:      FileKindIgnored,
			Watchable: true,
		}
	case strings.HasSuffix(lowerBase, ".cls"):
		return FileClassification{
			Path:      clean,
			Kind:      FileKindApexClass,
			Name:      trimSuffixFold(base, ".cls"),
			Watchable: true,
		}
	case strings.HasSuffix(lowerBase, ".trigger"):
		return FileClassification{
			Path:      clean,
			Kind:      FileKindApexTrigger,
			Name:      trimSuffixFold(base, ".trigger"),
			Watchable: true,
		}
	case strings.HasSuffix(lowerBase, ".network-meta.xml"):
		return FileClassification{
			Path:      clean,
			Kind:      FileKindNetworkMeta,
			Name:      trimSuffixFold(base, ".network-meta.xml"),
			Watchable: true,
		}
	case strings.HasSuffix(lowerBase, ".network"):
		return FileClassification{
			Path:      clean,
			Kind:      FileKindNetworkMeta,
			Name:      trimSuffixFold(base, ".network"),
			Watchable: true,
		}
	case strings.HasSuffix(lowerBase, ".site-meta.xml"), strings.HasSuffix(lowerBase, ".site"):
		suffix := ".site"
		if strings.HasSuffix(lowerBase, ".site-meta.xml") {
			suffix = ".site-meta.xml"
		}
		return FileClassification{
			Path:      clean,
			Kind:      FileKindSiteMeta,
			Name:      trimSuffixFold(base, suffix),
			Watchable: true,
		}
	case strings.HasSuffix(lowerBase, ".dwl"), strings.HasSuffix(lowerBase, ".dwl-meta.xml"):
		return FileClassification{
			Path:      clean,
			Kind:      FileKindDataWeaveResource,
			Name:      trimSuffixFold(trimSuffixFold(base, "-meta.xml"), ".dwl"),
			Watchable: true,
		}
	case folder == "slackapps" && (strings.HasSuffix(lowerBase, ".slackapp") || strings.HasSuffix(lowerBase, ".slackapp-meta.xml")),
		folder == "viewdefinitions" && (strings.HasSuffix(lowerBase, ".view") || strings.HasSuffix(lowerBase, ".view-meta.xml")):
		return FileClassification{
			Path:      clean,
			Kind:      FileKindSlackMeta,
			Watchable: true,
		}
	case strings.HasSuffix(lowerBase, ".object-meta.xml"):
		return FileClassification{
			Path:       clean,
			Kind:       FileKindObjectMeta,
			Name:       trimSuffixFold(base, ".object-meta.xml"),
			ObjectName: trimSuffixFold(base, ".object-meta.xml"),
			Watchable:  true,
		}
	case strings.HasSuffix(lowerBase, ".field-meta.xml"):
		objectName := ""
		parent := filepath.Base(filepath.Dir(clean))
		if parent == "fields" {
			objectName = filepath.Base(filepath.Dir(filepath.Dir(clean)))
		}
		return FileClassification{
			Path:       clean,
			Kind:       FileKindFieldMeta,
			Name:       trimSuffixFold(base, ".field-meta.xml"),
			ObjectName: objectName,
			Watchable:  true,
		}
	}

	if bundleName, ok := pathSegmentAfter(slash, lowerSlash, "lwc"); ok {
		return FileClassification{
			Path:      clean,
			Kind:      FileKindLightningWebComponent,
			Name:      bundleName,
			Watchable: true,
		}
	}
	if bundleName, ok := pathSegmentAfter(slash, lowerSlash, "aura"); ok {
		return FileClassification{
			Path:      clean,
			Kind:      FileKindAuraBundle,
			Name:      bundleName,
			Watchable: true,
		}
	}

	switch {
	case strings.HasSuffix(lowerBase, ".page"):
		return FileClassification{
			Path:      clean,
			Kind:      FileKindVisualforcePage,
			Name:      trimSuffixFold(base, ".page"),
			Watchable: true,
		}
	case strings.HasSuffix(lowerBase, ".component"):
		return FileClassification{
			Path:      clean,
			Kind:      FileKindVisualforceComponent,
			Name:      trimSuffixFold(base, ".component"),
			Watchable: true,
		}
	case strings.HasSuffix(lowerBase, ".app"):
		return FileClassification{
			Path:      clean,
			Kind:      FileKindAuraBundle,
			Name:      trimSuffixFold(base, ".app"),
			Watchable: true,
		}
	}

	if resourceName, ok := staticResourceName(slash, lowerSlash); ok {
		return FileClassification{
			Path:      clean,
			Kind:      FileKindStaticResource,
			Name:      resourceName,
			Watchable: true,
		}
	}

	if strings.HasSuffix(lowerBase, ".object") && strings.Contains("/"+lowerSlash, "/objects/") {
		name := trimSuffixFold(base, ".object")
		return FileClassification{
			Path: clean, Kind: FileKindObjectMeta, Name: name, ObjectName: name, Watchable: true,
		}
	}

	if strings.HasSuffix(lowerBase, ".cls-meta.xml") || strings.HasSuffix(lowerBase, ".trigger-meta.xml") {
		return FileClassification{Path: clean, Kind: FileKindApexMetadata, Name: trimSuffixFold(base, "-meta.xml"), Watchable: true}
	}

	return FileClassification{
		Path: clean,
		Kind: FileKindIgnored,
	}
}

// metadataFolders are the folders whose files the project loader also reads
// without the -meta.xml suffix.
var metadataFolders = map[string]bool{
	"labels": true, "translations": true, "flows": true, "workflows": true, "custommetadata": true,
	"permissionsets": true, "permissionsetgroups": true, "profiles": true, "roles": true, "groups": true,
	"queues": true, "sharingrules": true, "tabs": true, "layouts": true, "quickactions": true,
	"flexipages": true, "globalvaluesets": true, "standardvaluesets": true, "duplicaterules": true,
	"matchingrules": true, "assignmentrules": true, "autoresponserules": true, "namedcredentials": true,
	"remotesitesettings": true, "settings": true, "custompermissions": true, "emailservices": true,
}

// isMetadataPath reports a project metadata file of any type.
func isMetadataPath(path string) bool {
	slash := strings.ToLower(filepath.ToSlash(path))
	if strings.HasSuffix(slash, "-meta.xml") {
		return true
	}
	return filepath.Ext(slash) != "" && metadataFolders[filepath.Base(filepath.Dir(slash))]
}

func pathSegmentAfter(slashPath, lowerSlashPath, segment string) (string, bool) {
	parts := strings.Split(slashPath, "/")
	lowerParts := strings.Split(lowerSlashPath, "/")
	for i := 0; i < len(lowerParts)-1; i++ {
		if lowerParts[i] == segment && parts[i+1] != "" {
			return parts[i+1], true
		}
	}
	return "", false
}

func staticResourceName(slashPath, lowerSlashPath string) (string, bool) {
	name, ok := pathSegmentAfter(slashPath, lowerSlashPath, "staticresources")
	if !ok {
		return "", false
	}
	name = trimSuffixFold(name, ".resource-meta.xml")
	name = trimSuffixFold(name, ".resource")
	return name, name != ""
}

func trimSuffixFold(s, suffix string) string {
	if len(s) < len(suffix) {
		return s
	}
	if !strings.EqualFold(s[len(s)-len(suffix):], suffix) {
		return s
	}
	return s[:len(s)-len(suffix)]
}
