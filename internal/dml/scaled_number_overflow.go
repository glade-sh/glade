package dml

import (
	"math/big"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// numberRefusal is how the refusal of a number words it.
type numberRefusal int

const (
	numberRefusalLong      numberRefusal = iota // the number 123456 is too large; please enter ...
	numberRefusalShort                          // 123456
	numberRefusalDecimal                        // the number 123456.0 is too large; please enter ...
	numberRefusalTwoPlaces                      // the number 123456.00 is too large; ...
)

// validateNumberField refuses a number that has more digits before the point than its
// field.
//
// NATIVE save_ends_values/org.tsv apex_*, fb_* and fa_* num, dec, cur and pct istest 62.0,
// insert and update, and dec_DecHashProbe_F17 and F20 (surf_collections_strings) 50.0 to
// 68.0. Through API 64 Apex says only the number; from 65.0 it adds "the number <value>
// is too large; ...".
func validateNumberField(fieldName string, field storage.Field, value storage.Value, wording numberRefusal) error {
	text, digits, over := NumberOverflow(field, value)
	if !over {
		return nil
	}
	label := strings.TrimSpace(field.Label)
	if label == "" {
		label = fieldName
	}
	if wording == numberRefusalShort {
		return dmlErrorf("NUMBER_OUTSIDE_VALID_RANGE", []string{fieldName}, "%s: value outside of valid range on numeric field: %s", label, text)
	}
	if !strings.ContainsAny(text, ".eE") {
		switch wording {
		case numberRefusalDecimal:
			text += ".0"
		case numberRefusalTwoPlaces:
			text += ".00"
		}
	}
	return dmlErrorf("NUMBER_OUTSIDE_VALID_RANGE", []string{fieldName}, "%s: value outside of valid range on numeric field: the number %s is too large; please enter a value with no more than %d digits and %d decimal places", label, text, digits, field.Scale)
}

// NumberOverflow reports whether a number has more digits before the point than its
// field, and how many the field has. It asks about Number, Currency and Percent. A field without decimals takes a number that rounds
// to one that fits; accepted fractions keep their original precision in storage.
func NumberOverflow(field storage.Field, value storage.Value) (text string, digits int, over bool) {
	display := strings.ToUpper(strings.TrimSpace(field.DisplayType))
	if field.Type != storage.FieldDecimal || display != "DOUBLE" && (display != "PERCENT" && display != "CURRENCY" || field.Scale == 0) ||
		!field.ScaleSpecified || field.Scale < 0 || field.Precision < 1 || field.Precision > 18 || field.Scale >= field.Precision {
		return "", 0, false
	}
	switch value.Kind {
	case storage.ValueInteger:
		text = strconv.FormatInt(value.Integer, 10)
	case storage.ValueDecimal:
		text = value.Decimal
	default:
		return "", 0, false
	}
	digits = field.Precision - field.Scale
	if whole, _, _ := strings.Cut(strings.TrimPrefix(text, "-"), "."); len(whole) < digits && !strings.ContainsAny(text, "eE/") {
		return text, digits, false
	}
	number, ok := new(big.Rat).SetString(text)
	if !ok {
		return "", 0, false
	}
	limit := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil))
	if field.Scale == 0 {
		limit.Sub(limit, big.NewRat(1, 2))
	}
	return text, digits, new(big.Rat).Abs(number).Cmp(limit) >= 0
}

// roundedNumber is a number with the decimals of its field, as a workflow stores it.
// NATIVE save_ends_values/org.tsv wf_round, wf_dec, wf_cur, wf_pct and wf_num istest 62.0.
// Every other writer stores the decimals that it gets (apex_round, fb_round, fa_round).
func roundedNumber(field storage.Field, value storage.Value) storage.Value {
	if field.Type != storage.FieldDecimal || !field.ScaleSpecified || field.Scale < 0 || value.Kind != storage.ValueDecimal {
		return value
	}
	_, decimals, found := strings.Cut(value.Decimal, ".")
	if !found || len(decimals) <= field.Scale {
		return value
	}
	number, ok := new(big.Rat).SetString(value.Decimal)
	if !ok {
		return value
	}
	return storage.DecimalValue(number.FloatString(field.Scale)) // Halves go away from zero.
}

// workflowFormulaNumber is the stored value of a workflow formula. A formula counts 1 as
// 100 %, both where it reads a Percent field and where it is stored in one. A formula that
// only names a field has given the stored value of that field.
// NATIVE save_ends_formulas/org.tsv wf_sp, wf_spPlus, wf_number, wf_literal, wf_toDec and
// wf_toRaw istest 62.0. A flow does neither (fb_sp, fb_literal, fa_toDec).
func (e *Engine) workflowFormulaNumber(definition storage.ObjectDefinition, formula string, target storage.Field, value storage.Value) storage.Value {
	percent := func(field storage.Field) bool { return strings.EqualFold(field.DisplayType, "PERCENT") }
	source, _ := storage.ResolveFieldName(definition, e.Org.Namespace, strings.TrimSpace(formula))
	fromPercent := percent(definition.Fields[source])
	if fromPercent == percent(target) {
		return value
	}
	text := value.Decimal
	if value.Kind == storage.ValueInteger {
		text = strconv.FormatInt(value.Integer, 10)
	}
	number, ok := new(big.Rat).SetString(text)
	if !ok || value.Kind != storage.ValueInteger && value.Kind != storage.ValueDecimal {
		return value
	}
	_, decimals, _ := strings.Cut(text, ".")
	if fromPercent {
		return storage.DecimalValue(number.Mul(number, big.NewRat(1, 100)).FloatString(len(decimals) + 2))
	}
	return storage.DecimalValue(number.Mul(number, big.NewRat(100, 1)).FloatString(max(len(decimals)-2, 0)))
}
