package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// textWriteTrimSet is the captured trim set: space and tab. Base already trims
// spaces on STRING fields. Trigger textarea inputs also trim edge line breaks.
const textWriteTrimSet = " \t"

// NormalizeTextWrites trims space and tab at the edges of plain Text fields
// and converts blank values to null for DML storage.
func NormalizeTextWrites(definition storage.ObjectDefinition, namespace string, record *storage.Record, matchField string) {
	normalizeTextWrites(definition, namespace, record, matchField, false, nil)
}

// NormalizeTriggerTextWrites also trims Text Area and Long Text Area fields
// on working records. Explicit-key upserts and unassigned query fields keep line breaks.
func NormalizeTriggerTextWrites(definition storage.ObjectDefinition, namespace string, record *storage.Record, matchField string, supplied func(string) bool) {
	normalizeTextWrites(definition, namespace, record, matchField, true, supplied)
}

func normalizeTextWrites(definition storage.ObjectDefinition, namespace string, record *storage.Record, matchField string, includeTextAreas bool, supplied func(string) bool) {
	if record == nil {
		return
	}
	for name, value := range record.Fields {
		if value.Kind != storage.ValueString {
			continue
		}
		if !hasTrimEdge(value.String) {
			continue
		}
		canonical, ok := storage.ResolveFieldName(definition, namespace, name)
		if !ok || canonical == matchField {
			continue
		}
		field := definition.Fields[canonical]
		isArea := includeTextAreas && isTextAreaWriteField(field)
		if !isPlainTextWriteField(field) && !isArea {
			continue
		}
		lineBreaks := isArea && matchField == "" && (supplied == nil || supplied(canonical))
		trimmed := trimTextWriteEdges(value.String, lineBreaks)
		if trimmed == "" {
			delete(record.Fields, name)
			if record.ExplicitNulls == nil {
				record.ExplicitNulls = map[string]bool{}
			}
			record.ExplicitNulls[name] = true
			continue
		}
		if trimmed != value.String {
			value.String = trimmed
			record.Fields[name] = value
		}
	}
}

// Each pass strips edge padding and, when requested, whole LF or CRLF breaks.
func trimTextWriteEdges(value string, lineBreaks bool) string {
	value = strings.Trim(value, textWriteTrimSet)
	for lineBreaks {
		trimmed := strings.TrimPrefix(strings.TrimLeft(value, "\n"), "\r\n")
		if before, ok := strings.CutSuffix(trimmed, "\n"); ok {
			trimmed = strings.TrimSuffix(before, "\r")
		}
		if trimmed == value {
			break
		}
		value = strings.Trim(trimmed, textWriteTrimSet)
	}
	return value
}

func isPlainTextWriteField(field storage.Field) bool {
	if field.Type != storage.FieldString || field.LongTextArea || field.AutoNumber || field.Encrypted || field.Formula != "" {
		return false
	}
	switch strings.ToUpper(strings.TrimSpace(field.DisplayType)) {
	case "", "STRING":
		return true
	}
	return false
}

func isTextAreaWriteField(field storage.Field) bool {
	if field.Type != storage.FieldString || field.Encrypted || field.Formula != "" {
		return false
	}
	switch strings.ToUpper(strings.TrimSpace(field.DisplayType)) {
	case "TEXTAREA", "LONGTEXTAREA":
		return true
	}
	return false
}

// hasTrimEdge reports whether text starts or ends with a possible trim character.
func hasTrimEdge(text string) bool {
	const edgeChars = textWriteTrimSet + "\r\n"
	if text == "" {
		return false
	}
	return strings.IndexByte(edgeChars, text[0]) >= 0 || strings.IndexByte(edgeChars, text[len(text)-1]) >= 0
}

// GivenValueFailure checks the values that a caller sends, before a trigger sees the
// record: a plain text that is too long, a number with too many digits and a value that a
// restricted picklist does not have. It asks the rules of checkStoredValues. An inactive
// picklist value is refused later, by the statement. What a trigger writes is checked
// there too.
//
// NATIVE save_ends/org.tsv apex_text, apex_num, apex_nope and apex_old, insert and update,
// istest 50.0 62.0.
func GivenValueFailure(org *storage.OrgState, object string, record storage.Record, shortNumbers bool) Result {
	def := org.Objects[object].Definition
	wording := numberRefusalLong
	if shortNumbers {
		wording = numberRefusalShort
	}
	for name, value := range record.Fields {
		field := def.Fields[name]
		switch value.Kind {
		case storage.ValueInteger, storage.ValueDecimal:
			if err := validateNumberField(name, field, value, wording); err != nil {
				return resultFromError(record.ID, err)
			}
		case storage.ValueString:
			if field.Type == storage.FieldPicklist {
				if !field.RestrictedPicklist || isCustomAddressStateCode(def, name) {
					continue
				}
				value = normalizeStoredFieldValue(field, value)
				if err := validateRestrictedPicklistField(&record, name, field, value); err != nil && !inactivePicklistValue(field, value) {
					return resultFromError(record.ID, err)
				}
				continue
			}
			if field.Length <= 0 || len(value.String) <= field.Length || !isPlainTextWriteField(field) {
				continue
			}
			probe := storage.Record{Fields: map[string]storage.Value{name: normalizeStoredFieldValue(field, value)}}
			NormalizeTextWrites(def, org.Namespace, &probe, "")
			if err := (Engine{Org: org}).applyStringLengthRules(def, &probe, false, false); err != nil {
				return resultFromError(record.ID, err)
			}
		}
	}
	return Result{Success: true}
}

// RefusesGivenValue reports a refusal of GivenValueFailure.
func RefusesGivenValue(row Result) bool {
	return row.StatusCode == "STRING_TOO_LONG" || row.StatusCode == "NUMBER_OUTSIDE_VALID_RANGE" || row.StatusCode == "INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST"
}

// RefusesInactiveValue reports a statement that refused an inactive picklist value. The
// other rows of the statement finish their turn.
func RefusesInactiveValue(row Result) bool {
	return row.StatusCode == "INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST" && row.RetryPartialTriggers
}
