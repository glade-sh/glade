package dml

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

var errUpdateRequiresID = errors.New("dml: update requires id")

func storageValuesEqual(field storage.Field, left, right storage.Value) bool {
	if left.Kind == storage.ValueString && right.Kind == storage.ValueString && !field.CaseSensitive {
		return strings.EqualFold(left.String, right.String)
	}
	if left.Kind != right.Kind {
		if left.Kind == storage.ValueID && right.Kind == storage.ValueString {
			return string(left.ID) == right.String
		}
		if left.Kind == storage.ValueString && right.Kind == storage.ValueID {
			return left.String == string(right.ID)
		}
		return false
	}
	switch left.Kind {
	case storage.ValueNull:
		return true
	case storage.ValueString, storage.ValueDate, storage.ValueDateTime, storage.ValueBlob:
		return left.String == right.String
	case storage.ValueDecimal:
		return left.Decimal == right.Decimal
	case storage.ValueInteger:
		return left.Integer == right.Integer
	case storage.ValueBoolean:
		return left.Boolean == right.Boolean
	case storage.ValueID:
		return left.ID == right.ID
	default:
		return false
	}
}

type dmlError struct {
	code                         string
	fields                       []string
	message                      string
	duplicate                    *DuplicateResult
	additionalErrors             []Error
	platformFault                bool
	platformFaultMessageOnly     bool
	platformFaultType            string
	savedLetterheadFault         SavedLetterheadFault
	retryPartialTriggers         bool
	rowDeleted                   bool
	workOrderLinePricebookInsert bool
}

func (e dmlError) Error() string {
	return e.message
}

func dmlErrorf(code string, fields []string, format string, args ...any) error {
	return dmlError{code: code, fields: append([]string(nil), fields...), message: fmt.Sprintf(format, args...)}
}

func customMetadataReadOnlyError(objectName string) error {
	return dmlErrorf("INVALID_TYPE", nil, "dml: custom metadata object %s is read-only", objectName)
}

// recordDMLErrors preserves the ordered errors reported for one DML row.
type recordDMLErrors []error

func (e recordDMLErrors) Error() string   { return e[0].Error() }
func (e recordDMLErrors) Unwrap() []error { return e }

func resultFromError(id storage.ID, err error) Result {
	var faults recordDMLErrors
	if errors.As(err, &faults) && len(faults) != 0 {
		result := resultFromError(id, faults[0])
		for _, fault := range faults[1:] {
			result.Errors = append(result.Errors, resultFromError(id, fault).Errors...)
		}
		return result
	}
	var typed dmlError
	if errors.As(err, &typed) {
		result := failedResult(id, typed.message, typed.code, typed.fields)
		result.Errors[0].Duplicate = typed.duplicate
		result.Errors[0].WorkOrderLinePricebookInsert = typed.workOrderLinePricebookInsert
		for _, additional := range typed.additionalErrors {
			additional.Fields = slices.Clone(additional.Fields)
			result.Errors = append(result.Errors, additional)
		}
		result.occupiedSlot, _ = errors.AsType[*occupiedEmailSlot](err)
		result.PlatformFault = typed.platformFault
		result.platformFaultMessageOnly = typed.platformFaultMessageOnly
		result.platformFaultType = typed.platformFaultType
		result.savedLetterheadFault = typed.savedLetterheadFault
		result.RetryPartialTriggers = typed.retryPartialTriggers
		result.RowDeleted = typed.rowDeleted
		return result
	}
	msg := err.Error()
	code := "FIELD_CUSTOM_VALIDATION_EXCEPTION"
	var fields []string
	switch {
	case contains(msg, "unknown object"):
		code = "INVALID_TYPE"
	case contains(msg, "unknown field"):
		code = "INVALID_FIELD_FOR_INSERT_UPDATE"
		fields = extractField(msg)
	case contains(msg, "required field"):
		code = "REQUIRED_FIELD_MISSING"
		fields = extractField(msg)
	case contains(msg, "duplicate id"):
		code = "DUPLICATE_VALUE"
		fields = []string{"Id"}
	case contains(msg, "deleted"):
		code = "ENTITY_IS_DELETED"
	case contains(msg, "update requires id") || contains(msg, "delete requires id") || contains(msg, "undelete requires id"):
		code = "MISSING_ARGUMENT"
		fields = []string{"Id"}
		if contains(msg, "update requires id") {
			msg = "Id not specified in an update call"
		}
	case contains(msg, "does not exist"):
		code = "ENTITY_IS_DELETED"
	}
	return failedResult(id, msg, code, fields)
}

func failedResult(id storage.ID, message, statusCode string, fields []string) Result {
	copiedFields := slices.Clone(fields)
	return Result{
		ID:         id,
		Success:    false,
		Error:      message,
		StatusCode: statusCode,
		Fields:     copiedFields,
		Errors: []Error{{
			Message:    message,
			StatusCode: statusCode,
			Fields:     slices.Clone(copiedFields),
		}},
	}
}

func extractField(msg string) []string {
	// Extract field name from "dml: ... field Object.Field" or "dml: ... field Object.Field is null"
	parts := strings.Split(msg, ".")
	if len(parts) >= 2 {
		field := strings.TrimSpace(parts[len(parts)-1])
		field = strings.TrimSuffix(field, " is null")
		if field != "" {
			return []string{field}
		}
	}
	return nil
}

func contains(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), substr)
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func copySequences(in map[string]uint64) map[string]uint64 {
	out := make(map[string]uint64, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func maxSequences(left, right map[string]uint64) map[string]uint64 {
	out := copySequences(left)
	if out == nil {
		out = make(map[string]uint64, len(right))
	}
	for key, value := range right {
		if out[key] < value {
			out[key] = value
		}
	}
	return out
}

// FormulaDefaultShouldEvaluate identifies defaults that need formula evaluation
// before storage's literal-default fallback.
func FormulaDefaultShouldEvaluate(field storage.Field, rawDefault string) bool {
	if rawDefault == "" {
		return false
	}
	switch field.Type {
	case storage.FieldString, storage.FieldPicklist, storage.FieldMultiPicklist, storage.FieldDate, storage.FieldDateTime, storage.FieldTime, storage.FieldAny:
		if field.Type == storage.FieldString && !field.AutoNumber && (field.DisplayType == "" || strings.EqualFold(field.DisplayType, "STRING")) {
			tokens := tokenizeFormula(rawDefault)
			if len(tokens) == 2 && tokens[0].typ == formulaTokenIdent && strings.HasPrefix(tokens[0].text, "$Setup.") && len(strings.Split(tokens[0].text, ".")) == 3 {
				return true
			}
		}
		if rawDefault[0] == '"' || rawDefault[0] == '\'' {
			// Tokenize so an ampersand inside a single literal stays text.
			tokens := tokenizeFormula(rawDefault)
			return len(tokens) > 2 && tokens[1].typ == formulaTokenSymbol && tokens[1].text == "&"
		}
		return defaultLooksLikeFormulaCall(rawDefault)
	default:
		return false
	}
}

func defaultLooksLikeFormulaCall(rawDefault string) bool {
	rawDefault = strings.TrimSpace(rawDefault)
	open := strings.IndexByte(rawDefault, '(')
	if open <= 0 {
		return false
	}
	for i := 0; i < open; i++ {
		c := rawDefault[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' {
			continue
		}
		return false
	}
	return true
}
