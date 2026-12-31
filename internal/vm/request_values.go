package vm

import (
	"maps"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// requestForms gives the values of a request the kind of their field, as the
// engine does when it stores them. Apex has no blank number, date or checkbox,
// so an empty text or cell is null for it, or false.
func (vm *VM) requestForms(rows []storage.Record) []storage.Record {
	out := make([]storage.Record, len(rows))
	for i, row := range rows {
		out[i] = row
		object, ok := vm.resolveObjectName(row.Object)
		if !ok {
			continue
		}
		definition := vm.Org.Objects[object].Definition
		copied := false
		for name, value := range row.Fields {
			canonical, ok := vm.resolveFieldName(definition, name)
			if !ok {
				continue
			}
			field := definition.Fields[canonical]
			typed, changed := storage.FieldForm(field, value)
			if field.Type == storage.FieldDecimal && field.ScaleSpecified && field.Scale == 0 && typed.Kind == storage.ValueDecimal && isDigits(typed.Decimal) {
				// NATIVE request_values/org.tsv ValueTrig__c whole_text: a trigger sees 7.0
				typed, changed = storage.DecimalValue(typed.Decimal+".0"), true
			}
			if !changed {
				if typed, changed = blankForApex(field, value); !changed {
					continue
				}
			}
			if !copied {
				out[i].Fields, out[i].ExplicitNulls, copied = maps.Clone(row.Fields), maps.Clone(row.ExplicitNulls), true
			}
			if typed.Kind != storage.ValueNull {
				out[i].Fields[name] = typed
				continue
			}
			delete(out[i].Fields, name)
			if out[i].ExplicitNulls == nil {
				out[i].ExplicitNulls = make(map[string]bool)
			}
			out[i].ExplicitNulls[name] = true
		}
	}
	return out
}

func isDigits(text string) bool {
	return text != "" && strings.Trim(strings.TrimPrefix(text, "-"), "0123456789") == ""
}

func blankForApex(field storage.Field, value storage.Value) (storage.Value, bool) {
	switch value.Kind {
	case storage.ValueString, storage.ValueDate, storage.ValueDateTime, storage.ValueDecimal:
	default:
		return value, false
	}
	if value.String != "" || value.Decimal != "" {
		return value, false
	}
	switch field.Type {
	case storage.FieldBoolean:
		return storage.BooleanValue(false), true
	case storage.FieldDecimal, storage.FieldInteger, storage.FieldDate, storage.FieldDateTime:
		return storage.NullValue(), true
	}
	return value, false
}
