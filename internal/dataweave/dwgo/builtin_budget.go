package dwgo

import (
	"unicode"
	"unicode/utf8"
	"unsafe"
)

// Charge the storage produced by a built-in when it enters the evaluator.
// Each individual result is already bounded by its reader, writer or
// collection limit. This bounds the sum retained across calls and callbacks.
func (e *evaluator) budgetBuiltin(name string, fn value) value {
	call := fn.call
	if name == "upper" {
		fn.call = e.budgetCaseTransform(unicode.ToUpper, call)
		return fn
	}
	if name == "lower" {
		fn.call = e.budgetCaseTransform(unicode.ToLower, call)
		return fn
	}
	fn.call = func(args []value) (value, error) {
		result, err := call(args)
		if err != nil {
			return value{}, err
		}
		err = e.chargeBuiltinResult(name, args, result)
		if err != nil {
			return value{}, err
		}
		return result, nil
	}
	return fn
}

// Unicode case conversion may change the UTF-8 width. Reserve the exact
// result before calling the standard library transform.
func (e *evaluator) budgetCaseTransform(convert func(rune) rune, call func([]value) (value, error)) func([]value) (value, error) {
	return func(args []value) (value, error) {
		if len(args) == 1 && (args[0].kind == "string" || args[0].kind == "key") {
			size, changed := 0, false
			for _, r := range args[0].text {
				mapped := convert(r)
				changed = changed || mapped != r
				size += utf8.RuneLen(mapped)
			}
			if changed {
				if size > evalMaxBytes {
					return value{}, evalOutputLimit()
				}
				if err := e.allocate(size, 1); err != nil {
					return value{}, err
				}
			}
		}
		return call(args)
	}
}

func (e *evaluator) chargeBuiltinResult(name string, args []value, result value) error {
	var err error
	switch name {
	case "log", "min", "max", "orElse", "trim", "substringBefore", "substringAfter":
		// These return an operand, a member or a substring.
	case "flatten", "splitBy", "match", "keysOf", "valuesOf", "namesOf":
		// The new array holds borrowed items or substrings of the input.
		err = e.allocate(cap(result.items), evalValueBytes)
	case "entriesOf":
		err = e.allocate(len(result.items), evalValueBytes+3*evalFieldBytes)
	case "scan", "zip", "unzip":
		err = e.allocate(cap(result.items), evalValueBytes)
		for _, match := range result.items {
			if err != nil {
				break
			}
			err = e.allocate(cap(match.items), evalValueBytes)
		}
	case "try":
		// The wrapper owns its fields. Its result belongs to the delegate.
		err = e.allocate(len(result.fields), evalFieldBytes)
		for _, item := range result.fields {
			if err == nil && item.name == "error" {
				err = e.allocate(len(item.value.fields), evalFieldBytes)
			}
		}
	case "read", "fromString", "parseURI", "field":
		err = e.chargeReadValue(result)
	default:
		// String transforms and numeric functions produce scalar results.
		// Some transforms return an operand's original backing string.
		if len(result.text) != 0 && (len(args) == 0 || unsafe.StringData(result.text) != unsafe.StringData(args[0].text)) {
			err = e.allocate(len(result.text), 1)
		}
	}
	return err
}

func (e *evaluator) chargeReadValue(v value) error {
	if err := e.allocate(len(v.text), 1); err != nil {
		return err
	}
	if err := e.allocate(cap(v.items), evalValueBytes); err != nil {
		return err
	}
	for _, item := range v.items {
		if err := e.chargeReadValue(item); err != nil {
			return err
		}
	}
	return e.chargeReadFields(v.fields)
}

func (e *evaluator) chargeReadFields(fields []field) error {
	if err := e.allocate(cap(fields), evalFieldBytes); err != nil {
		return err
	}
	for _, field := range fields {
		if err := e.allocate(len(field.name), 1); err != nil {
			return err
		}
		if err := e.chargeReadValue(field.value); err != nil {
			return err
		}
		if err := e.chargeReadFields(field.attrs); err != nil {
			return err
		}
	}
	return nil
}
