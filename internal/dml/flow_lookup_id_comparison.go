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
	return storageValuesEqual(field, left, right)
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

// flowFilterMatchesID compares an Id or a lookup field with an Id for Equal To and Not
// Equal To, as Get and Update Records do: 15 and 18 characters are the same Id, and an
// imported record is found by its exact key first. compared is false for all others.
func (e *Engine) flowFilterMatchesID(item storage.WorkflowCriteriaItem, candidate storage.Record, definition storage.ObjectDefinition, value storage.Value) (matches, compared bool) {
	operation := strings.ToLower(strings.TrimSpace(item.Operation))
	if operation != "equals" && operation != "notequal" {
		return false, false
	}
	name, ok := storage.ResolveFieldName(definition, e.Org.Namespace, strings.TrimSpace(item.Field))
	if kind := definition.Fields[name].Type; !ok || name != "Id" && kind != storage.FieldID && kind != storage.FieldReference {
		return false, false
	}
	if value.Kind == storage.ValueString {
		value.String = strings.TrimSpace(value.String)
	}
	stored, _ := flowStoredFieldValue(candidate, definition, name)
	if storage.ValidateID(idFromStorageValue(value)) != nil || storage.ValidateID(idFromStorageValue(stored)) != nil {
		return false, false
	}
	return e.flowLookupIDValuesEqual(definition, name, stored, value) == (operation == "equals"), true
}

// flowFilterMatchesTime compares a date or datetime field with a time. A date against a
// datetime field is 00:00 GMT of that day, and a datetime against a date field its day in
// GMT. compared is false when one of them is empty or no time.
// NATIVE flow-filter-operators xDays_* and xZone_* istest 50.0 62.0 67.0 68.0.
func (e *Engine) flowFilterMatchesTime(item storage.WorkflowCriteriaItem, candidate storage.Record, definition storage.ObjectDefinition, value storage.Value) (matches, compared bool) {
	name, ok := storage.ResolveFieldName(definition, e.Org.Namespace, strings.TrimSpace(item.Field))
	kind := definition.Fields[name].Type
	if !ok || kind != storage.FieldDate && kind != storage.FieldDateTime {
		return false, false
	}
	held, _ := flowStoredFieldValue(candidate, definition, name)
	return flowFilterTimesMatch(item.Operation, kind, held, value)
}

// flowFilterTimesMatch is flowFilterMatchesTime for a value of a date or datetime field.
func flowFilterTimesMatch(operation string, kind storage.FieldType, held, value storage.Value) (matches, compared bool) {
	stored, known := flowFilterTime(held)
	want, read := flowFilterTime(value)
	if !known || !read {
		return false, false
	}
	if kind == storage.FieldDate {
		stored, want = stored.Truncate(24*time.Hour), want.Truncate(24*time.Hour)
	}
	order := stored.Compare(want)
	switch strings.ToLower(strings.TrimSpace(operation)) {
	case "equals":
		return order == 0, true
	case "notequal":
		return order != 0, true
	case "greaterthan":
		return order > 0, true
	case "greaterthanorequalto":
		return order >= 0, true
	case "lessthan":
		return order < 0, true
	case "lessthanorequalto":
		return order <= 0, true
	}
	return false, false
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

// flowFilterMatchesNumber compares a number that a filter reads with the stored one.
func (e *Engine) flowFilterMatchesNumber(item storage.WorkflowCriteriaItem, candidate storage.Record, definition storage.ObjectDefinition, value storage.Value) (matches, compared bool) {
	name, _ := storage.ResolveFieldName(definition, e.Org.Namespace, strings.TrimSpace(item.Field))
	stored, _ := flowStoredFieldValue(candidate, definition, name)
	order, ok := flowNumberOrder(stored, value)
	if !ok {
		return false, false
	}
	switch strings.ToLower(strings.TrimSpace(item.Operation)) {
	case "equals":
		return order == 0, true
	case "notequal":
		return order != 0, true
	}
	return flowFilterMatchesMore(item.Operation, stored, value)
}

// flowFilterMatchesMore compares numbers by greater and less, and the start and the end of
// a text, with a value that is fixed or read. An empty value fits every record with a
// value, and an empty record fits none.
// NATIVE flow-filter-operators Num_* and Txt_* istest 50.0 62.0 67.0 68.0.
func flowFilterMatchesMore(operation string, stored, value storage.Value) (matches, compared bool) {
	none := func(v storage.Value) bool {
		return v.Kind == "" || v.Kind == storage.ValueNull || v.Kind == storage.ValueString && strings.TrimSpace(v.String) == ""
	}
	operation = strings.ToLower(strings.TrimSpace(operation))
	symbol := map[string]string{"greaterthan": ">", "greaterthanorequalto": ">=", "lessthan": "<", "lessthanorequalto": "<="}[operation]
	switch {
	case symbol == "" && operation != "startswith" && operation != "endswith":
		return false, false
	case none(stored) || none(value):
		return !none(stored), true
	case symbol != "":
		order, ok := flowNumberOrder(stored, value)
		return order > 0 && symbol[0] == '>' || order < 0 && symbol[0] == '<' || order == 0 && len(symbol) == 2, ok
	case stored.Kind != storage.ValueString:
		return false, false
	}
	text, part := strings.ToLower(stored.String), strings.ToLower(strings.TrimSpace(workflowValueString(value)))
	if operation == "startswith" {
		return strings.HasPrefix(text, part), true
	}
	return strings.HasSuffix(text, part), true
}

// flowFilterContains is Contains with a value that is read. An empty value fits every
// record with a value (Txt_Contains_* fmlNull and rec NULL).
func flowFilterContains(stored, value storage.Value) bool {
	if part := workflowValueString(value); part != "" {
		return strings.Contains(workflowValueString(stored), part)
	}
	return workflowValueString(stored) != ""
}

// flowFilterWantsNull reads the Boolean of an Is Null filter. A variable that is not set
// is false.
func flowFilterWantsNull(value storage.Value) bool {
	return value.Kind == storage.ValueBoolean && value.Boolean || strings.EqualFold(strings.TrimSpace(workflowValueString(value)), "true")
}

// flowFilterText is a value as the text comparison of Delete Records takes it.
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
