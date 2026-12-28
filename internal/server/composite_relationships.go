package server

import (
	"bytes"
	"encoding/json"
	"maps"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// Field names are case-insensitive. Of two spellings the first sent wins, and
// of a repeated one the last value, before JSON loses its input order.
type requestFields map[string]json.RawMessage

func (fields *requestFields) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || data[0] != '{' {
		return json.Unmarshal(data, (*map[string]json.RawMessage)(fields))
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if _, err := decoder.Token(); err != nil {
		return err
	}
	out := make(requestFields)
	seen := make(map[string]string)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		name := token.(string)
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			return err
		}
		folded := strings.ToLower(name)
		if first, ok := seen[folded]; !ok || first == name {
			seen[folded] = name
			if folded == "id" {
				name = "Id"
			}
			out[name] = raw
		}
	}
	*fields = out
	return nil
}

// An explicit Id or null wins over a nested key. An empty cell or element is
// neither.
func suppliesReference(row storage.Record, field string) bool {
	value, ok := row.GetField(field)
	return row.HasExplicitNull(field) || ok && !(value.Kind == storage.ValueString && value.String == "")
}

// Resolve a nested key before DML, using the same readable matches as REST.
func (body *compositeSObjectBody) add(org *storage.OrgState, access *vm.DataAccess, row storage.Record, raw map[string]json.RawMessage) {
	if access != nil {
		object, _ := storage.ResolveObjectName(*org, row.Object)
		def := org.Objects[object].Definition
		for name, data := range raw {
			if len(data) == 0 || data[0] != '{' {
				continue
			}
			field, rel, ok := relationshipFieldByName(def, name)
			if !ok || len(rel.ReferenceTo) != 1 {
				continue
			}
			delete(row.Fields, name)
			if suppliesReference(row, field) {
				continue
			}
			id, found := compositeParentKey(org, access, rel.ReferenceTo[0], data)
			if !found || !readableKey(access, object, field) {
				if body.failed == nil {
					body.failed = make(map[int]dml.Result)
				}
				body.failed[len(body.Records)+len(body.failed)] = unknownRelationshipResult()
				return
			}
			maps.DeleteFunc(row.Fields, func(key string, _ storage.Value) bool { return strings.EqualFold(key, field) })
			row.Fields[field] = storage.IDValue(id)
		}
	}
	body.Records = append(body.Records, row)
}

func compositeParentKey(org *storage.OrgState, access *vm.DataAccess, target string, data json.RawMessage) (storage.ID, bool) {
	var fields requestFields
	if json.Unmarshal(data, &fields) != nil {
		return "", false
	}
	delete(fields, "attributes")
	name, ok := storage.ResolveVisibleObjectName(*org, target)
	if !ok || len(fields) != 1 {
		return "", false
	}
	parent := org.Objects[name]
	for key, raw := range fields {
		field, def, ok := storage.ResolveFieldDefinition(parent.Definition, org.Namespace, key)
		if !ok || !readableKey(access, name, field) || !def.ExternalID && !def.IDLookup {
			return "", false
		}
		value, err := decodeStorageValue(raw)
		if err != nil || value.Kind == storage.ValueNull {
			return "", false
		}
		_, id, matches := findExternalIDRecord(access, parent, field, def, value)
		return id, matches == 1
	}
	return "", false
}

// Keep failures in input order so allOrNone also rolls back resolved rows.
func (body *compositeSObjectBody) results(saved []dml.Result) []dml.Result {
	if len(body.failed) == 0 {
		return saved
	}
	rows := make([]dml.Result, len(body.failed)+len(saved))
	for i := range rows {
		if failure, ok := body.failed[i]; ok {
			rows[i] = failure
		} else {
			rows[i], saved = saved[0], saved[1:]
		}
	}
	return rows
}
