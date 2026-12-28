package project

import (
	"path/filepath"
	"sort"
	"strings"
)

// ManagedLabelNamespaces lists external packages represented by source metadata.
func (p Project) ManagedLabelNamespaces() []string {
	aliases := make(map[string]bool)
	add := func(value string) {
		token := namespaceToken(value)
		if token == "" {
			return
		}
		if p.Namespace != "" && strings.EqualFold(token, p.Namespace) {
			return
		}
		aliases[strings.ToLower(token)] = true
	}
	for _, paths := range [][]string{
		p.ObjectFiles,
		p.FieldFiles,
		p.FieldSetFiles,
		p.DataCategoryGroupFiles,
		p.RecordTypeFiles,
		p.ValidationRuleFiles,
		p.CustomMetadataFiles,
		p.LayoutFiles,
		p.CompactLayoutFiles,
		p.TabFiles,
		p.WebLinkFiles,
		p.QuickActionFiles,
		p.ApexFiles,
		p.VisualforcePageFiles,
		p.VisualforceComponentFiles,
		p.AuraFiles,
		p.LWCFiles,
	} {
		for _, path := range paths {
			if !strings.Contains(path, "__") {
				continue
			}
			for _, part := range strings.Split(filepath.ToSlash(path), "/") {
				add(part)
			}
		}
	}
	if len(aliases) == 0 {
		return nil
	}
	out := make([]string, 0, len(aliases))
	for alias := range aliases {
		out = append(out, alias)
	}
	sort.Strings(out)
	return out
}

func namespaceToken(name string) string {
	name = strings.TrimSpace(name)
	first := strings.Index(name, "__")
	last := strings.LastIndex(name, "__")
	if first <= 0 || first >= last {
		return ""
	}
	token := name[:first]
	if strings.Contains(token, ".") {
		token = token[strings.LastIndex(token, ".")+1:]
	}
	return token
}
