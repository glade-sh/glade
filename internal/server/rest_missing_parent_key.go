package server

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// resolveExternalParents puts into the lookups of a row the parents that it names by a key
// ("Parent__r": {"Key__c": "abc"}), for an insert, an update and an upsert, or gives the
// refusal of the row: then nothing of it is stored. Members are read in the order of their
// names, so that two bad ones give the same answer every time.
//
// Below API 50.0 no row covers it: a caller without a data restriction keeps the earlier
// answer there. A restricted caller is told of a parent that it does not see like of one
// that is not there.
//
// NATIVE server/testdata/conformance/rest_lookup_bad_ids/keys.tsv key01-key06, keyFound and
// keyCase, at API 50.0, 62.0, 67.0 and 68.0; parent_key_update/org.tsv at 50.0 and 62.0.
func (s *Server) resolveExternalParents(r *http.Request, version string, record storage.Record, raw requestFields) *dml.Error {
	access := s.dataAccess(r)
	captured := capturedRESTMajor(version) != 0
	if !captured && access == nil {
		return nil
	}
	name, ok := storage.ResolveObjectName(*s.Org, record.Object)
	if !ok {
		return nil
	}
	definition := s.Org.Objects[name].Definition
	for _, member := range slices.Sorted(maps.Keys(raw)) {
		data := strings.TrimSpace(string(raw[member]))
		if !strings.HasPrefix(data, "{") {
			continue // refusedField answers for null
		}
		field, lookup, ok := relationshipFieldByName(definition, member)
		if !ok || len(lookup.ReferenceTo) != 1 {
			continue
		}
		delete(record.Fields, member)
		if suppliesReference(record, field) {
			if !captured {
				continue
			}
			return invalidParentKey("Cannot specify both an external ID reference %s and a salesforce id, %s", storage.ParentRelationshipName(lookup), field)
		}
		id, failure := s.namedParent(access, lookup.ReferenceTo[0], []byte(data))
		if failure != nil {
			return failure
		}
		if id == "" {
			continue
		}
		if !readableKey(access, name, field) {
			return unknownRequestKey()
		}
		maps.DeleteFunc(record.Fields, func(key string, _ storage.Value) bool { return strings.EqualFold(key, field) })
		record.Fields[field] = storage.IDValue(id)
	}
	return nil
}

// namedParent is the record that a nested key names.
func (s *Server) namedParent(access *vm.DataAccess, target string, data []byte) (storage.ID, *dml.Error) {
	target, ok := storage.ResolveVisibleObjectName(*s.Org, target)
	var keys requestFields
	if !ok || json.Unmarshal(data, &keys) != nil {
		return "", hiddenParent(access)
	}
	delete(keys, "attributes")
	switch {
	case len(keys) == 0:
		return "", invalidParentKey("No fields provided in an external foreign key reference in entity: %s", target)
	case len(keys) > 1:
		return "", invalidParentKey("More than 1 field provided in an external foreign key reference in entity: %s", target)
	}
	parent := s.Org.Objects[target]
	for sent, encoded := range keys {
		key, field, found := storage.ResolveFieldDefinition(parent.Definition, s.Org.Namespace, sent)
		if access != nil && (!found || !readableKey(access, target, key)) {
			return "", unknownRequestKey()
		}
		if strings.EqualFold(sent, "Id") || found && !field.ExternalID && !field.IDLookup && !nameIsKey(target, field) {
			if key == "" {
				key = "Id"
			}
			return "", invalidParentKey("Field name provided, %s is not an External ID or indexed field for %s", key, target)
		}
		if !found {
			value := unreadableJSON("<unknown>", encoded)
			return "", &dml.Error{StatusCode: "JSON_PARSER_ERROR", Fields: []string{}, Message: value.message("")}
		}
		value, err := decodeStorageValue(encoded)
		if err != nil {
			return "", hiddenParent(access)
		}
		text := value.String
		if value.Kind != storage.ValueString {
			text = string(encoded)
		}
		return parentByKey(access, parent, key, value, text)
	}
	return "", nil
}

// parentByKey is the one record of the object whose field holds the value, for REST and
// Bulk. Text is the value as it was sent.
func parentByKey(access *vm.DataAccess, parent storage.ObjectState, key string, value storage.Value, text string) (storage.ID, *dml.Error) {
	field := parent.Definition.Fields[key]
	if value.Kind == storage.ValueNull {
		return "", &dml.Error{StatusCode: "MISSING_ARGUMENT", Fields: []string{}, Message: key + " not specified"}
	}
	matches := readableMatches(access, parent, dml.NewUpsertKey(key, field, value))
	switch len(matches) {
	case 0:
		if access != nil {
			return "", unknownRequestKey()
		}
		return "", invalidParentKey("Foreign key external ID: %s not found for field %s in entity %s", text, key, parent.Definition.APIName)
	case 1:
		return matches[0], nil
	}
	ids := make([]string, len(matches))
	for i, id := range matches {
		ids[i] = string(id)
	}
	label := field.Label
	if label == "" {
		label = key
	}
	return "", &dml.Error{StatusCode: "DUPLICATE_EXTERNAL_ID", Fields: []string{key}, Message: dml.SeveralMatches(label, ids)}
}

// nameIsKey reports whether the field is the text name of a custom object, which is a key.
// NATIVE parent_key_update/org.tsv *.byname at v62.0
func nameIsKey(object string, field storage.Field) bool {
	return strings.EqualFold(field.APIName, "Name") && field.Type == storage.FieldString && !field.AutoNumber && strings.HasSuffix(strings.ToLower(object), "__c")
}

func invalidParentKey(format string, names ...any) *dml.Error {
	return &dml.Error{StatusCode: "INVALID_FIELD", Fields: []string{}, Message: fmt.Sprintf(format, names...)}
}

func hiddenParent(access *vm.DataAccess) *dml.Error {
	if access == nil {
		return nil
	}
	return unknownRequestKey()
}

// refusedParent is the result of a row that is not saved for this reason. It has no Id.
func refusedParent(failure *dml.Error) dml.Result {
	return dml.Result{StatusCode: failure.StatusCode, Error: failure.Message, Errors: []dml.Error{*failure}, RefusedByParent: true}
}

// writeRefusedParent answers a request for one record.
func writeRefusedParent(w http.ResponseWriter, failure *dml.Error) {
	if failure.StatusCode == "JSON_PARSER_ERROR" {
		writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: failure.StatusCode, Message: failure.Message}})
		return
	}
	writeDMLFailure(w, refusedParent(failure))
}
