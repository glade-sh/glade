package storage

import (
	_ "embed"
	"strconv"
	"strings"
	"sync"
)

// Each row is one Boolean observed by the saved PermissionSet builder describe,
// with identical write flags throughout the inclusive source API interval.
//
//go:embed seeddata/saved_permission_set_checkboxes.tsv
var savedPermissionCheckboxRows string

var savedPermissionCheckboxes = sync.OnceValue(func() map[string]map[string]Field {
	result := make(map[string]map[string]Field)
	_, rows, _ := strings.Cut(savedPermissionCheckboxRows, "\n")
	for line := range strings.SplitSeq(strings.TrimSuffix(rows, "\n"), "\n") {
		cells := strings.Split(line, "\t")
		if len(cells) != 4 {
			panic("invalid saved PermissionSet checkbox row")
		}
		first, firstErr := strconv.Atoi(cells[1])
		last, lastErr := strconv.Atoi(cells[2])
		flags, flagsErr := strconv.Atoi(cells[3])
		if firstErr != nil || lastErr != nil || flagsErr != nil || first < 50 || last > 68 || first > last || flags < 0 || flags > 7 {
			panic("invalid saved PermissionSet checkbox interval or facets")
		}
		field := Field{
			APIName: cells[0], Type: FieldBoolean, DisplayType: "BOOLEAN",
			Createable: BoolFlag(flags&1 != 0), Nillable: BoolFlag(flags&2 != 0), DefaultedOnCreate: BoolFlag(flags&4 != 0),
		}
		for version := first; version <= last; version++ {
			api := strconv.Itoa(version) + ".0"
			if result[api] == nil {
				result[api] = make(map[string]Field)
			}
			result[api][field.APIName] = field
		}
	}
	return result
})

// SavedPermissionSetCheckbox returns the Boolean facets observed at this
// version for an exact canonical field name. Other facets are unspecified.
func SavedPermissionSetCheckbox(name, api string) (Field, bool) {
	field, ok := savedPermissionCheckboxes()[api][name]
	return field, ok
}
