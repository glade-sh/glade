package storage

import (
	"log"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// FieldForm returns value in the kind that a field of this type has in the
// database. A request can send a number as 7 or "7", a date as text and a
// checkbox as "true" or 1. Apex, Bulk and older versions stored other kinds of
// the same value. It reports false, with value as it was, if the value has the
// right kind already, does not parse, or belongs to a type without one kind.
//
// A number keeps its scale. A datetime loses its milliseconds, which no field
// stores.
func FieldForm(field Field, value Value) (Value, bool) {
	switch field.Type {
	case FieldDecimal:
		switch value.Kind {
		case ValueDecimal:
		case ValueInteger:
			return DecimalValue(strconv.FormatInt(value.Integer, 10)), true
		case ValueString:
			if text, ok := decimalText(strings.TrimSpace(value.String)); ok {
				return DecimalValue(text), true
			}
		}
	case FieldInteger:
		if value.Kind != ValueDecimal && value.Kind != ValueString {
			break
		}
		text := value.Decimal
		if value.Kind == ValueString {
			text = strings.TrimSpace(value.String)
		}
		if number, ok := wholeNumber(text); ok {
			return IntegerValue(number), true
		}
	case FieldBoolean:
		switch value.Kind {
		case ValueInteger:
			if value.Integer == 0 || value.Integer == 1 {
				return BooleanValue(value.Integer == 1), true
			}
		case ValueString:
			switch strings.ToLower(value.String) {
			case "true", "1":
				return BooleanValue(true), true
			case "false", "0":
				return BooleanValue(false), true
			}
		}
	case FieldDate:
		if value.Kind == ValueString {
			if day, err := time.Parse(time.DateOnly, value.String); err == nil && fieldHoldsYear(day) {
				return DateValue(value.String), true
			}
		}
	case FieldDateTime:
		if value.Kind != ValueString && value.Kind != ValueDateTime {
			break
		}
		// Whole seconds in UTC, as Salesforce stores them.
		if n := len(value.String); value.Kind == ValueDateTime && n == len("2006-01-02T15:04:05Z") && value.String[n-1] == 'Z' {
			break
		}
		if instant, ok := ParseDateTime(value.String); ok && (value.Kind == ValueDateTime || fieldHoldsYear(instant)) {
			return DateTimeValue(instant.UTC().Format(time.RFC3339)), true
		}
		// Until 0.5.5 a page could store any text. It stays as it was written:
		// nobody can tell the zone of "2026-12-28T10:11". Apex can catch the error
		// of such a value, which it could not do for a String.
		if value.Kind == ValueString && value.String != "" {
			return DateTimeValue(value.String), true
		}
	case FieldTime:
		// A page stored the time of day as the user wrote it. It has no zone. A
		// text with seconds and no Z can come from a request, where it has one.
		if value.Kind == ValueString && strings.Count(value.String, ":") == 1 {
			if clock, ok := pageClock(value.String); ok {
				return StringValue(clock.Format("15:04:05.000Z")), true
			}
		}
	case FieldID, FieldReference:
		if value.Kind == ValueString && !namesMetadata(field) && ValidateID(ID(value.String)) == nil {
			return IDValue(ID(value.String)), true
		}
	case FieldString, FieldPicklist, FieldMultiPicklist:
		switch value.Kind {
		case ValueInteger:
			return StringValue(strconv.FormatInt(value.Integer, 10)), true
		case ValueDecimal:
			return StringValue(value.Decimal), true
		case ValueBoolean:
			return StringValue(strconv.FormatBool(value.Boolean)), true
		}
	}
	return value, false
}

// A lookup to an entity or field definition holds a name, not an Id.
func namesMetadata(field Field) bool {
	for _, target := range field.ReferenceTo {
		if strings.EqualFold(target, "EntityDefinition") || strings.EqualFold(target, "FieldDefinition") {
			return true
		}
	}
	return false
}

// Date fields hold the years 1700 through 4000.
func fieldHoldsYear(day time.Time) bool { return day.UTC().Year() >= 1700 && day.UTC().Year() <= 4000 }

// splitNumber reads a plain number as its digits without leading zeros and the
// number of them after the point, which an exponent can make negative. It
// refuses other text, also the fractions and bases that big.Rat would read.
func splitNumber(text string) (negative bool, digits string, scale int, ok bool) {
	mantissa, exponent := text, ""
	if i := strings.IndexAny(text, "eE"); i >= 0 {
		mantissa, exponent = text[:i], text[i+1:]
		shift, err := strconv.Atoi(exponent)
		if err != nil || shift > 9999 || shift < -9999 {
			return false, "", 0, false
		}
		scale = -shift
	}
	if mantissa != "" && (mantissa[0] == '-' || mantissa[0] == '+') {
		negative, mantissa = mantissa[0] == '-', mantissa[1:]
	}
	whole, fraction, _ := strings.Cut(mantissa, ".")
	digits = whole + fraction
	if digits == "" {
		return false, "", 0, false
	}
	for i := range len(digits) {
		if digits[i] < '0' || digits[i] > '9' {
			return false, "", 0, false
		}
	}
	return negative, strings.TrimLeft(digits, "0"), scale + len(fraction), true
}

// decimalText writes a number as Apex does: 007 is 7, 7.50 stays, 1e3 is 1E+3.
func decimalText(text string) (string, bool) {
	negative, digits, scale, ok := splitNumber(text)
	if !ok {
		return "", false
	}
	sign := ""
	if digits == "" {
		digits = "0"
	} else if negative {
		sign = "-"
	}
	if power := len(digits) - 1 - scale; scale < 0 || power < -6 {
		if len(digits) > 1 {
			digits = digits[:1] + "." + digits[1:]
		}
		if power >= 0 {
			digits += "E+"
		} else {
			digits += "E"
		}
		return sign + digits + strconv.Itoa(power), true
	}
	if scale == 0 {
		return sign + digits, true
	}
	if missing := scale + 1 - len(digits); missing > 0 {
		digits = strings.Repeat("0", missing) + digits
	}
	return sign + digits[:len(digits)-scale] + "." + digits[len(digits)-scale:], true
}

// NumberValue is the number that a cell, path or form gives as text. Text that
// is no number stays for the check of the save.
func NumberValue(text string) Value {
	if number, ok := decimalText(text); ok {
		return DecimalValue(number)
	}
	return DecimalValue(text)
}

// PlainNumber is the value of a JSON number, which has no decimal places of its
// own: 10.0 and 1e1 are 10, and 3.50 is 3.5. A trigger sees the places of the
// field (NATIVE server/testdata/conformance/request_values/org.tsv num_*).
func PlainNumber(text string) Value {
	negative, digits, scale, ok := splitNumber(text)
	if !ok || scale > 60 || scale < -60 {
		return NumberValue(text)
	}
	if strings.Trim(digits, "0") == "" {
		return DecimalValue("0")
	}
	for ; scale > 0 && strings.HasSuffix(digits, "0"); scale-- {
		digits = digits[:len(digits)-1]
	}
	if scale < 0 {
		digits, scale = digits+strings.Repeat("0", -scale), 0
	}
	if len(digits) <= scale {
		digits = strings.Repeat("0", scale-len(digits)+1) + digits
	}
	if scale > 0 {
		digits = digits[:len(digits)-scale] + "." + digits[len(digits)-scale:]
	}
	if negative {
		digits = "-" + digits
	}
	return DecimalValue(digits)
}

func wholeNumber(text string) (int64, bool) {
	negative, digits, scale, ok := splitNumber(text)
	if !ok {
		return 0, false
	}
	for ; scale > 0 && strings.HasSuffix(digits, "0"); scale-- {
		digits = digits[:len(digits)-1]
	}
	if digits == "" {
		return 0, true
	}
	if scale > 0 || len(digits)-scale > 19 {
		return 0, false
	}
	digits += strings.Repeat("0", -scale)
	if negative {
		digits = "-" + digits
	}
	number, err := strconv.ParseInt(digits, 10, 64)
	return number, err == nil
}

// NumberKey gives one text for all forms of a number: 7, 7.0 and 7.00.
func NumberKey(value Value) (string, bool) {
	text := value.Decimal
	switch value.Kind {
	case ValueInteger:
		text = strconv.FormatInt(value.Integer, 10)
	case ValueDecimal:
	default:
		return "", false
	}
	negative, digits, scale, ok := splitNumber(text)
	if !ok {
		return "", false
	}
	significant := strings.TrimRight(digits, "0")
	if significant == "" {
		return "0", true
	}
	power := len(digits) - len(significant) - scale
	if negative {
		significant = "-" + significant
	}
	if power != 0 {
		significant += "e" + strconv.Itoa(power)
	}
	return significant, true
}

// SameNumber compares two numbers by value. A text is not a number.
func SameNumber(left, right Value) bool {
	if left.Kind == right.Kind && left.Decimal == right.Decimal && left.Integer == right.Integer {
		return left.Kind == ValueInteger || left.Kind == ValueDecimal
	}
	leftKey, leftOK := NumberKey(left)
	rightKey, rightOK := NumberKey(right)
	return leftOK && rightOK && leftKey == rightKey
}

// SameContent reports that a field did not change between two saves, or that two writes
// give it the same value: numbers by value, as 1 and 1.0, and all else as ValuesEqual.
func SameContent(left, right Value) bool {
	return ValuesEqual(left, right) || SameNumber(left, right)
}

// ParseDateTime reads the datetime forms that requests and Apex use. A text
// without a zone is in UTC.
func ParseDateTime(text string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999Z0700", "2006-01-02T15:04:05.999999999"} {
		if parsed, err := time.Parse(layout, text); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

// RecordForm gives each field of a record the kind of its type. It copies the
// field map only for a change, and reports the changed fields.
func RecordForm(definition ObjectDefinition, record Record) (Record, []string) {
	var changed []string
	fields := record.Fields
	for name, value := range record.Fields {
		switch value.Kind {
		case ValueNull, ValueID, ValueDate, ValueBlob, ValueList:
			continue // No type changes these. A look at the field copies it.
		}
		field, ok := definition.Fields[name]
		if !ok {
			continue
		}
		typed, ok := FieldForm(field, value)
		if !ok {
			continue
		}
		if changed == nil {
			fields = make(map[string]Value, len(record.Fields))
			for name, value := range record.Fields {
				fields[name] = value
			}
		}
		fields[name] = typed
		changed = append(changed, name)
	}
	record.Fields = fields
	return record, changed
}

func noteConvertedFields(converted map[string]map[string]bool, object string, definition ObjectDefinition, fields []string) {
	for _, name := range fields {
		if !definition.Fields[name].Unique {
			continue
		}
		if converted[object] == nil {
			converted[object] = make(map[string]bool)
		}
		converted[object][name] = true
	}
}

var sharedUniqueValues sync.Map // the warnings of this process

// warnSharedUniqueValues names records that share a value of a unique field.
// An older version kept 7 and "7" apart and saved both. A load keeps them all,
// and each can still be saved while it keeps its value.
func warnSharedUniqueValues(org OrgState, converted map[string]map[string]bool) {
	for name, fields := range converted {
		object := org.Objects[name]
		for field := range fields {
			owners := make(map[string][]string)
			for id, record := range object.Records {
				value, ok := record.Fields[field]
				if !ok || record.System.IsDeleted {
					continue
				}
				if key := uniqueValueText(object.Definition.Fields[field], value); key != "" {
					owners[key] = append(owners[key], string(id))
				}
			}
			for key, ids := range owners {
				if len(ids) < 2 {
					continue
				}
				slices.Sort(ids)
				value := object.Records[ID(ids[0])].Fields[field]
				message := strings.Join([]string{org.OrgID, name, field, key, strings.Join(ids, ", ")}, "\x00")
				if _, warned := sharedUniqueValues.LoadOrStore(message, true); !warned {
					log.Printf("%d %s records have the same value %s in the unique field %s: %s. All are kept. Change all but one of them.", len(ids), name, value.String+value.Decimal, field, strings.Join(ids, ", "))
				}
			}
		}
	}
}

// uniqueValueText gives one text for equal values of a unique field.
func uniqueValueText(field Field, value Value) string {
	if key, ok := NumberKey(value); ok {
		return key
	}
	if value.Kind == ValueString && !field.CaseSensitive {
		return strings.ToLower(value.String)
	}
	return value.String + value.Decimal
}
