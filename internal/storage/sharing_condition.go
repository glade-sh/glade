package storage

import "strings"

// Captured reports whether a row shows whom the condition gives access. The
// loader leaves out a rule with another condition, and the engine gives nothing
// for it: an empty element of a list, for one, is a part of every text.
//
// NATIVE rule_criteria/rules.tsv rest 62.0 share.eq, ne, sw, co, nc, leq, lne, lco, empty_eq, empty_ne
func (c CriteriaSharingCondition) Captured() bool {
	if c.Value == "" {
		return c.Operation == "equals" || c.Operation == "notEqual"
	}
	if strings.Contains(c.Value, `"`) {
		return false
	}
	elements := strings.Split(c.Value, ",")
	for _, element := range elements {
		if element == "" || element != strings.TrimSpace(element) {
			return false
		}
	}
	switch c.Operation {
	case "equals", "notEqual", "contains":
		return true
	case "startsWith", "notContain":
		return len(elements) == 1
	}
	return false
}
