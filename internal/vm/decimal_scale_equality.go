package vm

import (
	"slices"
	"strings"
)

// decimalScalesDiffer reports two Decimals of equal value but different scale.
// Native dec_DecHashColl_S09 and dec_a03 (surf_collections_strings, API 62.0
// and 67.0): List<Decimal>{1.5} == List<Decimal>{1.50} is false, because a list
// compares its Decimals as java.math.BigDecimal.equals does. A Double and a
// scalar Decimal comparison keep value equality.
func decimalScalesDiffer(left, right Value) bool {
	if left.Kind != ValueDecimal || right.Kind != ValueDecimal || isFloatBackedDecimal(left) || isFloatBackedDecimal(right) {
		return false
	}
	if left.Decimal != right.Decimal || left.Text == "" && !exactIntegralDecimal(left) || right.Text == "" && !exactIntegralDecimal(right) {
		return false
	}
	return decimalTextScale(left.Text) != decimalTextScale(right.Text)
}

// valueScaleDiffers reports a scale difference between two Decimals anywhere
// inside two otherwise equal collections: nested lists, sets, map values and the
// Decimal fields of the records a list holds. Native dec rows (DecEq, API 62.0
// and 67.0): List ==, equals, contains and indexOf, nested lists, a List<Object>
// and a Set of Decimals all compare scale (1.5 versus 1.50 and 3 versus 3.0).
func valueScaleDiffers(left, right Value) bool {
	return valueScaleDiffersWithin(left, right, nil)
}

// within holds the pairs that left and right were reached through. Records can
// name each other: a pair that is met again has nothing new to compare.
func valueScaleDiffersWithin(left, right Value, within [][2]uint64) bool {
	if left.Kind == ValueDecimal && right.Kind == ValueDecimal {
		return decimalScalesDiffer(left, right)
	}
	if left.Kind != right.Kind {
		return false
	}
	if left.Ref != 0 && right.Ref != 0 {
		pair := [2]uint64{left.Ref, right.Ref}
		if slices.Contains(within, pair) {
			return false
		}
		within = append(within, pair)
	}
	switch left.Kind {
	case ValueList:
		if len(left.Coll.GetList()) != len(right.Coll.GetList()) {
			return false
		}
		for i := range left.Coll.GetList() {
			if valueScaleDiffersWithin(left.Coll.GetList()[i], right.Coll.GetList()[i], within) {
				return true
			}
		}
	case ValueSet:
		return setDecimalScalesDiffer(left.Coll.GetSet(), right.Coll.GetSet())
	case ValueMap:
		for key, l := range left.Coll.GetMap() {
			if r, ok := right.Coll.GetMap()[key]; ok && valueScaleDiffersWithin(l, r, within) {
				return true
			}
		}
	case ValueObject:
		// Only a record's Decimal fields: an instance of a class with its own
		// equals() goes through that equals(), never through this walk.
		if left.classInstance || left.projectClass || right.classInstance || right.projectClass || !sObjectValueType(left.Type) {
			return false
		}
		if len(left.Fields) != len(right.Fields) || len(left.Fields) == 0 {
			return false
		}
		for key, l := range left.Fields {
			if r, ok := right.Fields[key]; ok && valueScaleDiffersWithin(l, r, within) {
				return true
			}
		}
	}
	return false
}

// setDecimalScalesDiffer is the Set case of valueScaleDiffers: some left text
// Decimal has right text Decimals of the same value and none of the same
// scale. The right Decimals are grouped by value (map keys compare as ==, so
// +0 and -0 share a group and NaN matches nothing, as in the pairwise loop),
// and a Set without text Decimals on the right returns at once.
func setDecimalScalesDiffer(left, right []Value) bool {
	var byValue map[float64][]Value
	for _, r := range right {
		if r.Kind == ValueDecimal && !isFloatBackedDecimal(r) {
			if byValue == nil {
				byValue = make(map[float64][]Value)
			}
			byValue[r.Decimal] = append(byValue[r.Decimal], r)
		}
	}
	if byValue == nil {
		return false
	}
	for _, l := range left {
		if l.Kind != ValueDecimal || isFloatBackedDecimal(l) {
			continue
		}
		candidates := byValue[l.Decimal]
		if len(candidates) == 0 {
			continue
		}
		matched := false
		for _, r := range candidates {
			if !decimalScalesDiffer(l, r) {
				matched = true
				break
			}
		}
		if !matched {
			return true
		}
	}
	return false
}

func decimalTextScale(text string) int {
	text = strings.TrimSpace(text)
	mantissa, exponent, hasExponent := strings.Cut(strings.ToLower(text), "e")
	scale := 0
	if _, fraction, ok := strings.Cut(mantissa, "."); ok {
		scale = len(fraction)
	}
	if hasExponent {
		value := 0
		sign := 1
		for i, r := range exponent {
			switch {
			case i == 0 && r == '-':
				sign = -1
			case i == 0 && r == '+':
			case r >= '0' && r <= '9':
				value = value*10 + int(r-'0')
			}
		}
		scale -= sign * value
	}
	return scale
}
