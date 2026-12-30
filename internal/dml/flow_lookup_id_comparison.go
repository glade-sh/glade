package dml

import (
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func (e *Engine) flowLookupIDValuesEqual(definition storage.ObjectDefinition, fieldName string, left, right storage.Value) bool {
	field := definition.Fields[fieldName]
	if fieldName == "Id" || field.Type == storage.FieldID || field.Type == storage.FieldReference {
		leftID, rightID := idFromStorageValue(left), idFromStorageValue(right)
		if storage.ValidateID(leftID) == nil && storage.ValidateID(rightID) == nil {
			if leftID == rightID {
				return true
			}
			if len(leftID) == len(rightID) {
				return false // Two forms of one Id differ in length.
			}
			parents := field.ReferenceTo
			if fieldName == "Id" {
				parents = []string{definition.APIName}
			}
			for _, name := range parents {
				if _, exact := e.Org.Objects[name].Records[rightID]; exact {
					return false
				}
			}
			return leftID == flowAlternateRecordID(rightID)
		}
	}
	if order, ok := flowNumberOrder(left, right); ok {
		return order == 0 // 5 and 5.0 are stored differently.
	}
	return storage.FieldValuesEqual(field, left, right)
}

// flowAlternateRecordID allows alternate-width matching only for a matching checksum.
func flowAlternateRecordID(id storage.ID) storage.ID {
	switch len(id) {
	case 15:
		return storage.ID(storage.ID18(string(id)))
	case 18:
		if storage.ID18(string(id[:15])) == string(id) {
			return id[:15]
		}
	}
	return id
}

func flowFilterTime(value storage.Value) (time.Time, bool) {
	switch value.Kind {
	case storage.ValueDate, storage.ValueDateTime, storage.ValueString:
	default:
		return time.Time{}, false
	}
	text := strings.TrimSpace(value.String)
	if !formulaDateTextIncludesTime(text) {
		return parseFormulaDate(text)
	}
	at, ok := parseFormulaDateTime(text)
	if !ok {
		var err error
		at, err = time.Parse("2006-01-02T15:04:05.999-0700", text)
		ok = err == nil
	}
	return at.UTC(), ok
}

// flowNumberOrder compares two numbers exactly, also beyond 2^53.
func flowNumberOrder(left, right storage.Value) (int, bool) {
	a, ok := flowTypeMatrixNumber(left)
	b, known := flowTypeMatrixNumber(right)
	if !ok || !known {
		return 0, false
	}
	return a.Cmp(b), true
}

// flowFilterText is a value as text.
func flowFilterText(value storage.Value) string {
	if value.Kind == storage.ValueDecimal {
		return value.Decimal
	}
	return workflowValueString(value)
}

// flowStoredFieldValue is the value of a stored record that a filter compares, also for
// the users and the times that are among its system values.
func flowStoredFieldValue(record storage.Record, definition storage.ObjectDefinition, field string) (storage.Value, bool) {
	value, ok := declaredSourceFieldValue(record, definition, field)
	if !ok && !record.HasExplicitNull(field) {
		return existingSystemFieldValue(record, field)
	}
	return value, ok
}
