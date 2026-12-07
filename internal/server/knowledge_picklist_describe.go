package server

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// applyKnowledgeRESTPicklists projects only the REST describe route: the native
// REST sweep captures these entries at APIs 50-68, not the Lightning wire route.
func applyKnowledgeRESTPicklists(payload map[string]any, def storage.ObjectDefinition, version string) {
	if strings.EqualFold(def.APIName, "Name") {
		if capturedRESTMajor(version) != 0 {
			applyNameTypeKnowledgeRESTPicklist(payload, def)
		}
		return
	}
	major, known := apexversion.Major(strings.TrimPrefix(version, "v"))
	captured := known && major >= 50 && major <= 68
	fields, _ := payload["fields"].([]map[string]any)
	for _, entry := range fields {
		name, _ := entry["name"].(string)
		restOnly := storage.StandardKnowledgeRESTOnlyField(def.APIName, name)
		if !restOnly && !(storage.StandardFeaturePicklistObject(def.APIName) && storage.StandardFeaturePicklistField(def.APIName, name)) {
			continue
		}
		resolved, ok := storage.ResolveFieldName(def, "", name)
		if !ok {
			continue
		}
		field := def.Fields[resolved]
		values := field.PicklistValues
		// Stored entries are tracked by exact value, the identity the add-only
		// projection uses, so an entry it adds always takes its captured label.
		stored := map[string]bool{}
		if captured {
			values = storage.StandardFeaturePicklistDescribeValues(def, field, values)
			if restOnly {
				for _, value := range values {
					stored[value.Value] = true
				}
				values = storage.StandardKnowledgeRESTOnlyDescribeValues(def, field, values, major)
			}
		}
		described := describePicklistValues(values)
		if captured {
			for i, value := range values {
				projected := restOnly && !stored[value.Value]
				if projected && strings.EqualFold(def.APIName, "KnowledgeArticleVersion") && strings.EqualFold(field.APIName, "ArticleType") {
					described[i]["validFor"] = nil
				}
				if value.Label == "" && (storage.StandardPicklistLabelIsNull(def, field, value.Value) || projected && storage.StandardKnowledgeRESTOnlyLabelIsNull(def, field, value.Value, major)) {
					described[i]["label"] = nil
				}
			}
		}
		entry["picklistValues"] = described
	}
}

func applyNameTypeKnowledgeRESTPicklist(payload map[string]any, def storage.ObjectDefinition) {
	name, ok := storage.ResolveFieldName(def, "", "Type")
	if !ok {
		return
	}
	typeField := def.Fields[name]
	captured, enabled := storage.StandardNameTypeKnowledgePicklist(def, typeField)
	if !captured {
		return
	}
	fields, _ := payload["fields"].([]map[string]any)
	for _, field := range fields {
		if field["name"] != name {
			continue
		}
		entries, _ := field["picklistValues"].([]map[string]any)
		kept := entries[:0]
		missing := []string{"Knowledge__ka", "Knowledge__kav"}
		// describePayload renders these values in order. An entry's provenance
		// marker, not its label or facets, says whether the catalog supplied
		// it: a catalog entry follows the captured shape, and an entry the org
		// stores is described exactly as stored.
		values := storage.StandardDescribePicklistValues(def.APIName, typeField)
		storedOverrides := map[string]bool{}
		for _, value := range values {
			if storage.IsKnowledgeArticleTypePicklistValue(value.Value) && !storage.CatalogKnowledgeArticleTypeEntry(value) {
				storedOverrides[value.Value] = true
			}
		}
		for i, entry := range entries {
			stored := values[i]
			if storage.IsKnowledgeArticleTypePicklistValue(stored.Value) {
				if storage.CatalogKnowledgeArticleTypeEntry(stored) {
					if !enabled || storedOverrides[stored.Value] {
						continue
					}
					entry["label"] = nil
				}
				missing = slices.DeleteFunc(missing, func(want string) bool { return want == stored.Value })
			}
			kept = append(kept, entry)
		}
		// Older stored Name.Type lists can lack either captured entry.
		if enabled {
			for _, value := range missing {
				at := slices.IndexFunc(kept, func(entry map[string]any) bool {
					name, _ := entry["value"].(string)
					return strings.ToLower(name) > strings.ToLower(value)
				})
				if at < 0 {
					at = len(kept)
				}
				kept = slices.Insert(kept, at, map[string]any{
					"value": value, "label": nil, "active": true, "defaultValue": false,
				})
			}
		}
		field["picklistValues"] = kept
		return
	}
}
