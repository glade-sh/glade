package dml

import (
	"math/big"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowPercent gives a formula of a flow the number that a percent field shows: 25.5 and
// not 0.255. The formulas of fields and rules read the fraction, and so does a process.
//
// NATIVE flow_percent/org.tsv, istest 62.0.
func (p *formulaParser) flowPercent(reference string, value formulaValue) formulaValue {
	if !p.flowNumberNulls || p.validating || value.kind != formulaNumber {
		return value
	}
	if value.display != "PERCENT" && !p.flowPercentFormulaField(reference) {
		return value
	}
	text := value.numberText
	if text == "" {
		text = value.asString()
	}
	number, ok := new(big.Rat).SetString(text)
	if !ok {
		return value
	}
	number.Mul(number, big.NewRat(100, 1))
	places, exact := number.FloatPrec()
	if !exact {
		return value
	}
	value.number, _ = number.Float64()
	value.numberText = normalizeFormulaNumberText(number.FloatString(places))
	value.display = ""
	return value
}

// flowPercentFormulaField reports a percent field that is itself a formula: its result
// arrives as the fraction that the formula computed.
func (p *formulaParser) flowPercentFormulaField(reference string) bool {
	if p.org == nil {
		return false
	}
	path := storage.FlowRelatedPath(reference)
	if path == nil {
		path = strings.Split(strings.TrimSpace(reference), ".")
	}
	definition := p.definition
	for _, relationship := range path[:len(path)-1] {
		lookup, ok := storage.ParentLookup(definition, relationship)
		if !ok {
			return false
		}
		object, ok := storage.ResolveObjectName(*p.org, lookup.ReferenceTo[0])
		if !ok {
			return false
		}
		definition = p.org.Objects[object].Definition
	}
	name, ok := storage.ResolveFieldName(definition, p.org.Namespace, path[len(path)-1])
	field := definition.Fields[name]
	return ok && strings.TrimSpace(field.Formula) != "" && strings.EqualFold(field.DisplayType, "PERCENT")
}

// flowNumberFunctionWithoutValue reports a function of numbers in a flow formula that gets
// an empty one: it has no value, as a sum has none (NATIVE flow_percent/org.tsv round0,
// max1, 62.0).
func flowNumberFunctionWithoutValue(name string, args []formulaValue) bool {
	switch strings.ToUpper(name) {
	case "ROUND", "MAX", "MIN", "ABS", "FLOOR", "CEILING", "MOD", "SQRT":
	default:
		return false
	}
	for _, arg := range args {
		if arg.kind == formulaNull {
			return true
		}
	}
	return false
}
