package project

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/namespaceremap"
)

// DataWeaveSource declares a script and its optional companion metadata file.
type DataWeaveSource struct {
	Name         string
	Namespace    string
	ContentPath  string
	MetadataPath string
	APIVersion   string
	IsGlobal     bool
}

// DataWeaveSources resolves script ownership and reads the same metadata for
// generated Apex symbols and the runtime resource registry.
func (p Project) DataWeaveSources() ([]DataWeaveSource, error) {
	if len(p.DataWeaveFiles) == 0 && len(p.DataWeaveMetas) == 0 {
		return []DataWeaveSource{}, nil
	}
	resolveNamespace := p.SourceNamespaceResolver()
	type scriptKey struct{ namespace, name string }
	scripts := make(map[scriptKey]*DataWeaveSource)
	scriptFor := func(path, suffix string) *DataWeaveSource {
		name := filepath.Base(path)
		if strings.HasSuffix(strings.ToLower(name), suffix) {
			name = name[:len(name)-len(suffix)]
		}
		name = namespaceremap.ApplyMetadataName(p.NamespaceRemaps, name)
		namespace := strings.TrimSpace(resolveNamespace(path, p.Namespace))
		namespace = namespaceremap.ApplyNamespace(p.NamespaceRemaps, namespace)
		key := scriptKey{strings.ToLower(namespace), strings.ToLower(strings.TrimSpace(name))}
		if existing := scripts[key]; existing != nil {
			return existing
		}
		script := &DataWeaveSource{Name: name, Namespace: namespace, APIVersion: p.SourceAPIVersion}
		scripts[key] = script
		return script
	}
	for _, path := range p.DataWeaveFiles {
		script := scriptFor(path, ".dwl")
		if script.ContentPath != "" && filepath.Clean(script.ContentPath) != filepath.Clean(path) {
			return nil, fmt.Errorf("duplicate DataWeave source %s: %s and %s", script.Name, script.ContentPath, path)
		}
		script.ContentPath = path
	}
	for _, path := range p.DataWeaveMetas {
		script := scriptFor(path, ".dwl-meta.xml")
		if script.MetadataPath != "" && filepath.Clean(script.MetadataPath) != filepath.Clean(path) {
			return nil, fmt.Errorf("duplicate DataWeave metadata %s: %s and %s", script.Name, script.MetadataPath, path)
		}
		if script.ContentPath != "" && filepath.Clean(script.ContentPath+"-meta.xml") != filepath.Clean(path) {
			return nil, fmt.Errorf("DataWeave metadata %s is not the companion of %s", path, script.ContentPath)
		}
		data, err := p.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("load DataWeave metadata %s: %w", path, err)
		}
		var metadata struct {
			XMLName    xml.Name
			APIVersion string `xml:"apiVersion"`
			IsGlobal   bool   `xml:"isGlobal"`
		}
		if err := xml.Unmarshal(data, &metadata); err != nil {
			return nil, fmt.Errorf("load DataWeave metadata %s: %w", path, err)
		}
		if metadata.XMLName.Local != "DataWeaveResource" {
			return nil, fmt.Errorf("invalid DataWeave metadata root in %s: %s", path, metadata.XMLName.Local)
		}
		script.MetadataPath = path
		script.IsGlobal = metadata.IsGlobal
		if version := strings.TrimSpace(metadata.APIVersion); version != "" {
			script.APIVersion = cmp.Or(apexversion.Execution(version), version)
		}
	}
	out := make([]DataWeaveSource, 0, len(scripts))
	for _, script := range scripts {
		out = append(out, *script)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Namespace != out[j].Namespace {
			return out[i].Namespace < out[j].Namespace
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}
