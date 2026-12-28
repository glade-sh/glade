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

// UpdateTextFailure checks a caller's plain text with the same normalization
// and length rules as storage. Trigger edits are checked by the update itself.
func UpdateTextFailure(org *storage.OrgState, object string, record storage.Record) Result {
	def := org.Objects[object].Definition
	for name, value := range record.Fields {
		if value.Kind != storage.ValueString {
			continue
		}
		field := def.Fields[name]
		if field.Length <= 0 || len(value.String) <= field.Length || !isPlainTextWriteField(field) {
			continue
		}
		probe := storage.Record{Fields: map[string]storage.Value{name: normalizeStoredFieldValue(field, value)}}
		NormalizeTextWrites(def, org.Namespace, &probe, "")
		if err := (Engine{Org: org}).applyStringLengthRules(def, &probe, false, false); err != nil {
			return resultFromError(record.ID, err)
		}
	}
	return Result{Success: true}
}
