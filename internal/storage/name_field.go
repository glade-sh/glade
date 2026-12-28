package storage

import (
	"maps"
	"slices"
	"strings"
)

// NameFieldName returns the field that names a record of the object, such as
// CaseNumber for Case, or "" where none is known.
func NameFieldName(definition ObjectDefinition) string {
	if name, ok := ResolveFieldName(definition, "", "Name"); ok {
		return name
	}
	for _, name := range slices.Sorted(maps.Keys(definition.Fields)) {
		if nameField, known := StandardFieldNameFlag(definition, name); known && nameField {
			return name
		}
	}
	// Activities are named by Subject, and some records by their number.
	if name, ok := ResolveFieldName(definition, "", "Subject"); ok && strings.EqualFold(definition.Fields[name].DisplayType, "COMBOBOX") {
		return name
	}
	if number := standardGeneratedNumberField(definition.APIName); number != "" {
		if name, ok := ResolveFieldName(definition, "", number); ok {
			return name
		}
	}
	return ""
}
