package dml

import "github.com/glade-sh/glade/internal/storage"

func (e *Engine) flowLookupIDValuesEqual(definition storage.ObjectDefinition, fieldName string, left, right storage.Value) bool {
	field := definition.Fields[fieldName]
	if fieldName == "Id" || field.Type == storage.FieldID {
		leftID, rightID := idFromStorageValue(left), idFromStorageValue(right)
		if storage.ValidateID(leftID) == nil && storage.ValidateID(rightID) == nil {
			if leftID == rightID {
				return true
			}
			if fieldName == "Id" {
				if _, exact := e.Org.Objects[definition.APIName].Records[rightID]; exact {
					return false
				}
			}
			return leftID == flowAlternateRecordID(rightID)
		}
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
