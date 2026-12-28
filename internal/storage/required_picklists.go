package storage

import (
	_ "embed"
	"strconv"
	"strings"
	"sync"
)

// Each row is one createable, not nillable picklist of a standard object in a
// plain Developer org, with the API versions that describe it. Kind r needs an
// input and kind d is defaulted on create.
//
// NATIVE internal/apextest/testdata/conformance/required_picklists/org.tsv
//
//go:embed seeddata/required_picklists.tsv
var requiredPicklistRows string

type requiredPicklist struct {
	name      string
	from, to  int
	defaulted bool
}

var requiredPicklists = sync.OnceValue(func() map[string][]requiredPicklist {
	result := make(map[string][]requiredPicklist)
	_, rows, _ := strings.Cut(requiredPicklistRows, "\n")
	for line := range strings.SplitSeq(strings.TrimSuffix(rows, "\n"), "\n") {
		cells := strings.Split(line, "\t")
		if len(cells) != 5 || cells[4] != "r" && cells[4] != "d" {
			panic("invalid required picklist row")
		}
		from, fromErr := strconv.Atoi(cells[2])
		to, toErr := strconv.Atoi(cells[3])
		if fromErr != nil || toErr != nil || from < 50 || to > 68 || from > to {
			panic("invalid required picklist interval")
		}
		object := strings.ToLower(cells[0])
		result[object] = append(result[object], requiredPicklist{name: cells[1], from: from, to: to, defaulted: cells[4] == "d"})
	}
	return result
})

// RequiredPicklistNames includes fields absent from the local schema.
// Only the input flags, not the complete set of choices, are measured here.
func RequiredPicklistNames(object, api string) []string {
	rows := requiredPicklists()[strings.ToLower(object)]
	if len(rows) == 0 {
		return nil
	}
	version, _ := strconv.Atoi(strings.TrimSuffix(api, ".0"))
	var names []string
	for _, row := range rows {
		if row.from <= version && version <= row.to {
			names = append(names, row.name)
		}
	}
	return names
}

// ApplyRequiredPicklist sets the input flags of a standard picklist that
// Salesforce describes as createable and not nillable at this API version.
func ApplyRequiredPicklist(object string, api string, field *Field) {
	for _, known := range requiredPicklists()[strings.ToLower(object)] {
		if !strings.EqualFold(known.name, field.APIName) {
			continue
		}
		version, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
		if err != nil || version < known.from || version > known.to {
			continue
		}
		field.DisplayType = "PICKLIST"
		field.Createable, field.Nillable = BoolFlag(true), BoolFlag(false)
		if !field.DefaultValueFromMetadata {
			field.DefaultedOnCreate = BoolFlag(known.defaulted)
		}
		return
	}
}
