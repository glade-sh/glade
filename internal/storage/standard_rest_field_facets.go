package storage

import (
	"maps"
	"reflect"
	"slices"
	"strings"
)

const standardRESTConfiguredFields = "__glade_standard_rest_configured_fields"

// RESTFieldFacets holds the captured wire properties of a generated field.
// The returned maps and slices are read-only catalog data.
type RESTFieldFacets struct {
	Scalars     map[string]any `json:"scalars"`
	ReferenceTo []string       `json:"referenceTo"`
}

func snapshotConfiguredRESTFields(definition *ObjectDefinition) {
	// Past overlays and their saved fixtures may already have enriched
	// fields. Their contents cannot establish pre-overlay provenance.
	if _, overlaid := definition.Metadata[standardFieldsOverlayMarker]; overlaid {
		return
	}
	if _, recorded := definition.Metadata[standardRESTConfiguredFields]; recorded {
		return
	}
	if loadStandardFeatureDescribes().RESTFieldFacets[strings.ToLower(definition.APIName)] == nil {
		return
	}
	if definition.Metadata == nil {
		definition.Metadata = make(map[string]string)
	}
	// An empty snapshot records that the overlay supplied every field.
	definition.Metadata[standardRESTConfiguredFields] = strings.Join(slices.Sorted(maps.Keys(definition.Fields)), ",")
}

// StandardRESTGeneratedFieldFacets returns the captured facets eligible for
// replay on the installed definition. The origin snapshot records what the
// overlay supplied initially. The current schema can contain later edits.
func StandardRESTGeneratedFieldFacets(definition ObjectDefinition, profile, api string) map[string]RESTFieldFacets {
	configured, recorded := definition.Metadata[standardRESTConfiguredFields]
	if !recorded {
		return nil
	}
	captured := loadStandardFeatureDescribes().RESTFieldFacets[strings.ToLower(definition.APIName)][profile+"/"+api]
	if len(captured) == 0 {
		return nil
	}
	generated := standardCatalogDefinition(definition.APIName, strings.Split(definition.Metadata[standardFieldsOverlayMarker], ","))
	eligible := make(map[string]RESTFieldFacets, len(captured))
	for name, facets := range captured {
		current, installed := definition.Fields[name]
		original, existsInCatalog := generated.Fields[name]
		if !installed || !existsInCatalog || standardFieldSnapshotContains(configured, name) ||
			current.Type != original.Type || current.DisplayType != original.DisplayType {
			continue
		}
		if current.Length != original.Length || current.NamePointing != original.NamePointing ||
			!reflect.DeepEqual(current.Filterable, original.Filterable) ||
			!reflect.DeepEqual(current.Sortable, original.Sortable) {
			facets.Scalars = nil
		}
		if facets.ReferenceTo != nil && !slices.Equal(current.ReferenceTo, original.ReferenceTo) {
			facets.ReferenceTo = nil
		}
		if len(facets.Scalars) != 0 || facets.ReferenceTo != nil {
			eligible[name] = facets
		}
	}
	return eligible
}
