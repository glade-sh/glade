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
	from, to  int
	defaulted bool
}

var requiredPicklists = sync.OnceValue(func() map[string]requiredPicklist {
	result := make(map[string]requiredPicklist)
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
		result[strings.ToLower(cells[0]+"."+cells[1])] = requiredPicklist{from: from, to: to, defaulted: cells[4] == "d"}
	}
	return result
})

// ApplyRequiredPicklist sets the input flags of a standard picklist that
// Salesforce describes as createable and not nillable at this API version.
// It leaves every other field alone.
func ApplyRequiredPicklist(object string, api string, field *Field) {
	known, ok := requiredPicklists()[strings.ToLower(object+"."+field.APIName)]
	if !ok {
		return
	}
	version, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
	if err != nil || version < known.from || version > known.to {
		return
	}
	field.DisplayType = "PICKLIST"
	field.Createable, field.Nillable = BoolFlag(true), BoolFlag(false)
	if !field.DefaultValueFromMetadata {
		field.DefaultedOnCreate = BoolFlag(known.defaulted)
	}
}
