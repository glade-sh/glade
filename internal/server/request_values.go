package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// This file gives the values of requests the form that Salesforce stores, and
// refuses what it refuses. JSON, SOAP and CSV cells are read differently.
// NATIVE testdata/conformance/request_values/org.tsv rest and bulk 50.0-68.0
// NATIVE testdata/conformance/request_values_routes/org.tsv all routes 50.0-68.0

// restFieldValue converts the JSON value of a field. ok is false for a form
// without a captured row. refused names the type that cannot hold the value.
func restFieldValue(field storage.Field, raw json.RawMessage, zone *time.Location) (value storage.Value, refused string, ok bool) {
	token := strings.TrimSpace(string(raw))
	if token == "" || token == "null" {
		return value, "", false
	}
	text, isText := "", token[0] == '"'
	if isText && json.Unmarshal(raw, &text) != nil {
		return value, "", false
	}
	isNumber := token[0] == '-' || token[0] >= '0' && token[0] <= '9'
	switch field.Type {
	case storage.FieldReference:
		if token[0] == '{' {
			return value, "reference", true // parent_key_update/org.tsv *.lookupid
		}
	case storage.FieldDecimal:
		switch {
		case isText && strings.TrimSpace(text) == "":
			return storage.DecimalValue("0"), "", true
		case isText:
			value, ok = storage.FieldForm(field, storage.StringValue(text))
			if !ok {
				return value, "double", true
			}
			return value, "", true
		case isNumber:
			return storage.PlainNumber(token), "", true
		case token == "true" || token == "false":
			return value, "double", true
		}
	case storage.FieldString:
		switch {
		case isText && text == "":
			return storage.NullValue(), "", true
		case isNumber || token == "true":
			return storage.StringValue(token), "", true
		}
	case storage.FieldBoolean:
		switch {
		case isText && text == "":
			return storage.BooleanValue(false), "", true
		case isText && text != "true" && text != "false":
			return value, "boolean", true
		case isNumber:
			whole, err := strconv.ParseInt(token, 10, 64)
			return storage.BooleanValue(whole != 0), "", err == nil
		}
	case storage.FieldDate:
		if !isText {
			break
		}
		if day, ok := dayText(text, true); ok {
			return storage.DateValue(day), "", true
		}
		if instant, ok := storage.ParseDateTime(text); ok {
			return storage.DateValue(instant.UTC().Format(time.DateOnly)), "", true
		}
		return value, "date", true
	case storage.FieldDateTime:
		if !isText {
			break
		}
		if text == "" {
			return storage.NullValue(), "", true
		}
		if day, ok := dayText(text, false); ok {
			return storage.DateTimeValue(day + "T00:00:00Z"), "", true
		}
		if _, ok := storage.ParseDateTime(text); !ok {
			return value, "datetime", true
		}
	case storage.FieldTime:
		if !isText {
			break
		}
		clock, err := time.Parse(time.TimeOnly, strings.TrimSuffix(text, "Z"))
		if err != nil {
			return value, "time", true
		}
		if strings.HasSuffix(text, "Z") {
			zone = time.UTC
		}
		// A time without a zone is the user's own, with the offset that the zone
		// had on 1 January 1970.
		// NATIVE testdata/conformance/request_values_routes/zones.tsv
		local := time.Date(1970, 1, 1, clock.Hour(), clock.Minute(), clock.Second(), clock.Nanosecond(), zone)
		return storage.StringValue(local.UTC().Format("15:04:05.000Z")), "", true
	}
	return value, "", false
}

var dayPattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$`)

// dayText reads a date. A day after the end of its month can roll over.
func dayText(text string, rollOver bool) (string, bool) {
	if !dayPattern.MatchString(text) {
		return "", false
	}
	if day, err := time.Parse(time.DateOnly, text); err == nil {
		return day.Format(time.DateOnly), true
	}
	if !rollOver {
		return "", false
	}
	year, _ := strconv.Atoi(text[:4])
	month, _ := strconv.Atoi(text[5:7])
	day, _ := strconv.Atoi(text[8:])
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC).Format(time.DateOnly), true
}

// restValues applies restFieldValue to a decoded record. A refused value keeps
// the form of the plain decoder.
func (s *Server) restValues(record *storage.Record, raw map[string]json.RawMessage) {
	object, ok := storage.ResolveObjectName(*s.Org, record.Object)
	if !ok {
		return
	}
	definition := s.Org.Objects[object].Definition
	for name, value := range raw {
		_, field, ok := storage.ResolveFieldDefinition(definition, s.Org.Namespace, name)
		if !ok || strings.EqualFold(name, "Id") {
			continue
		}
		typed, refused, ok := restFieldValue(field, value, s.requestZone(field))
		switch {
		case !ok || refused != "":
		case typed.Kind == storage.ValueNull:
			delete(record.Fields, name)
			record.ExplicitNulls[name] = true
		default:
			record.Fields[name] = typed
		}
	}
}

func (s *Server) requestZone(field storage.Field) *time.Location {
	if field.Type != storage.FieldTime {
		return time.UTC
	}
	return newRecordTimeContext(s.Org).ldsLocation()
}

// valueRoute names the way in which a request sends its records. It is empty for
// the pages and the UI API, which have no captured refusals.
func valueRoute(r *http.Request) string {
	if r == nil {
		return ""
	}
	if r.Context().Value(compositeSubrequestKey{}) != nil {
		return "composite"
	}
	if strings.HasPrefix(r.URL.Path, "/services/async/") {
		return "bulk 1"
	}
	if strings.HasPrefix(r.URL.Path, "/services/Soap/") {
		return "soap"
	}
	path, data := strings.CutPrefix(r.URL.Path, "/services/data/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if !data || len(parts) < 3 {
		return ""
	}
	switch parts = parts[1:]; {
	case parts[0] == "jobs":
		return "bulk 2"
	case parts[0] == "sobjects" && r.Method == http.MethodPost && len(parts) == 2:
		return "insert"
	case parts[0] == "sobjects" && r.Method == http.MethodPatch && len(parts) == 3:
		return "update"
	case parts[0] == "sobjects" && r.Method == http.MethodPatch && len(parts) == 4:
		return "upsert"
	case parts[0] == "composite" && parts[1] == "tree":
		return "tree"
	case parts[0] == "composite" && parts[1] == "sobjects" && r.Method == http.MethodPost:
		return "collection insert"
	case parts[0] == "composite" && parts[1] == "sobjects" && len(parts) > 2:
		return "collection upsert"
	case parts[0] == "composite" && parts[1] == "sobjects":
		return "collection update"
	}
	return ""
}

// unreadableValue is a JSON value that its field cannot hold.
type unreadableValue struct {
	kind, token, text string
	line, column      int
}

func (v unreadableValue) message(place string) string {
	text := fmt.Sprintf("Cannot deserialize instance of %s from %s value %s or request may be missing a required field", v.kind, v.token, v.text)
	if place != "" {
		text += " at " + place
	}
	return text
}

func (v unreadableValue) place() string { return fmt.Sprintf("[line:%d, column:%d]", v.line, v.column) }

// noPlace stands for the place in a request that Salesforce reads as a whole
// before it reads its records.
const noPlace = "[Source: N/A; line: -1, column: -1][line:-1, column:-1]"

func readJSONValue(field storage.Field, raw json.RawMessage) (unreadableValue, bool) {
	_, refused, _ := restFieldValue(field, raw, time.UTC)
	if refused == "" {
		return unreadableValue{}, false
	}
	return unreadableJSON(refused, raw), true
}

func unreadableJSON(kind string, raw json.RawMessage) unreadableValue {
	value := unreadableValue{kind: kind, token: "VALUE_STRING"}
	switch {
	case raw[0] == '{':
		value.token, value.text = "START_OBJECT", "{"
	case json.Unmarshal(raw, &value.text) != nil:
		value.token, value.text = "VALUE_"+strings.ToUpper(string(raw)), string(raw)
	}
	return value
}

// refuseDocument answers a request for one record, or for a tree, if a value of
// it cannot be read. objectName is the object of the document. The records
// inside it can name their own.
func (s *Server) refuseDocument(w http.ResponseWriter, r *http.Request, objectName string) bool {
	switch valueRoute(r) {
	case "insert", "update", "upsert", "composite", "tree":
	default:
		return false
	}
	if r.Body == nil {
		return false
	}
	body, err := io.ReadAll(r.Body)
	// The decoder gets the same bytes, and the same error after them.
	r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(body), failingReader{err}))
	if err != nil {
		return false
	}
	atomic, inComposite := r.Context().Value(compositeSubrequestKey{}).(bool)
	if inComposite {
		var compact bytes.Buffer
		if json.Compact(&compact, body) == nil {
			body = compact.Bytes()
		}
	}
	value, refused := s.unreadableMember(body, 0, len(body), objectName)
	if !refused {
		return false
	}
	failure := salesforceError{ErrorCode: "JSON_PARSER_ERROR", Message: value.message(value.place())}
	if atomic {
		failure.Message, failure.Fields = value.message(noPlace), []string{}
	}
	writeJSON(w, http.StatusBadRequest, []salesforceError{failure})
	return true
}

// unreadableMember reads the object or list at body[start:end] and the records
// inside it.
func (s *Server) unreadableMember(body []byte, start, end int, objectName string) (unreadableValue, bool) {
	none := unreadableValue{}
	decoder := json.NewDecoder(bytes.NewReader(body[start:end]))
	first, err := decoder.Token()
	if err != nil {
		return none, false
	}
	if first == json.Delim('[') {
		for decoder.More() {
			var item json.RawMessage
			if decoder.Decode(&item) != nil {
				return none, false
			}
			at := start + int(decoder.InputOffset())
			if value, refused := s.unreadableMember(body, at-len(item), at, objectName); refused {
				return value, true
			}
		}
		return none, false
	}
	if first != json.Delim('{') {
		return none, false
	}
	var named struct{ Attributes struct{ Type string } }
	if json.Unmarshal(body[start:end], &named) == nil && named.Attributes.Type != "" {
		objectName = named.Attributes.Type
	}
	var definition storage.ObjectDefinition
	if object, ok := storage.ResolveObjectName(*s.Org, objectName); ok {
		definition = s.Org.Objects[object].Definition
	}
	for before := start + int(decoder.InputOffset()); decoder.More(); before = start + int(decoder.InputOffset()) {
		token, err := decoder.Token()
		name, isName := token.(string)
		if err != nil || !isName {
			return none, false
		}
		var raw json.RawMessage
		if decoder.Decode(&raw) != nil {
			return none, false
		}
		after := start + int(decoder.InputOffset())
		_, field, isField := storage.ResolveFieldDefinition(definition, s.Org.Namespace, name)
		if raw[0] == '[' || raw[0] == '{' && !(isField && field.Type == storage.FieldReference) {
			inner := ""
			if strings.EqualFold(name, "records") {
				inner = objectName // a list of the document's own object
			}
			if name != "attributes" {
				if value, refused := s.unreadableMember(body, after-len(raw), after, inner); refused {
					return value, true
				}
			}
			continue
		}
		if !isField {
			continue
		}
		value, refused := readJSONValue(field, raw)
		if !refused {
			continue
		}
		// The place is behind what was read before the name of the field, and for
		// a time or an empty text behind the value.
		// NATIVE testdata/conformance/request_values_routes/bodies.tsv
		at := before
		if value.kind == "time" || value.token == "VALUE_STRING" && value.text == "" {
			at = after
		}
		value.line = bytes.Count(body[:at], []byte("\n")) + 1
		value.column = at - bytes.LastIndexByte(body[:at], '\n')
		return value, true
	}
	return none, false
}

// unreadableRecord refuses one record of a collection.
func (s *Server) unreadableRecord(objectName string, raw map[string]json.RawMessage) *dml.Result {
	object, ok := storage.ResolveObjectName(*s.Org, objectName)
	if !ok {
		return nil
	}
	definition := s.Org.Objects[object].Definition
	for _, name := range slices.Sorted(maps.Keys(raw)) {
		_, field, ok := storage.ResolveFieldDefinition(definition, s.Org.Namespace, name)
		if !ok || len(raw[name]) == 0 {
			continue
		}
		if value, refused := readJSONValue(field, raw[name]); refused {
			failure := dml.Error{StatusCode: "JSON_PARSER_ERROR", Message: value.message(noPlace), Fields: []string{}}
			return &dml.Result{StatusCode: failure.StatusCode, Error: failure.Message, Fields: failure.Fields, Errors: []dml.Error{failure}}
		}
	}
	return nil
}

// withoutUnreadIDs takes the Ids out of an answer that undoes all records because
// one could not be read: Salesforce did not start to save them.
func withoutUnreadIDs(rows []dml.Result) {
	if slices.ContainsFunc(rows, func(row dml.Result) bool { return row.StatusCode == "JSON_PARSER_ERROR" }) {
		for i := range rows {
			rows[i].ID, rows[i].UpsertCreated = "", false
		}
	}
}

// refusedRows checks the records of a request before their save, and gives the
// results of those that it refuses, by position. A known record keeps its Id
// from API 62.0 on. keyField is the external key of an upsert. places are those of the
// rows in the request, if some are missing.
func (s *Server) refusedRows(r *http.Request, op string, rows []storage.Record, keyField string, places ...int) (kept []storage.Record, refused map[int]dml.Result) {
	if valueRoute(r) == "" {
		return rows, nil
	}
	major := requestMajor(r)
	access := s.dataAccess(r)
	repeated := s.repeatedKeys(op, rows, keyField, places)
	for i, row := range rows {
		if result, twice := repeated[i]; twice {
			if refused == nil {
				refused = make(map[int]dml.Result)
			}
			refused[i] = result
			continue
		}
		failure := s.refusedField(row, major)
		if failure == nil && parentRoute(r) {
			failure = s.refusedMaster(access, op, row, keyField)
		}
		var stored storage.Record
		var created, hidden bool
		if failure != nil && row.ID == "" && keyField != "" {
			stored, created, hidden = upsertedRecord(access, s.Org, row, keyField)
		}
		if failure == nil || hidden {
			kept = append(kept, row)
			continue
		}
		if refused == nil {
			refused = make(map[int]dml.Result)
		}
		result := dml.Result{ID: row.ID, StatusCode: failure.StatusCode, Error: failure.Message, Fields: failure.Fields, Errors: []dml.Error{*failure}}
		if row.ID == "" {
			result.ID, result.UpsertCreated = stored.ID, created
		}
		if major < 62 {
			result.ID = ""
		}
		refused[i] = result
	}
	return kept, refused
}

// repeatedKeys refuses the rows of an upsert whose key another row has too. A row that
// was refused before keeps its place in the 200 (no captured row has one).
//
// NATIVE upsert_key_match/rest-org.tsv *.both, *.two and *.twosame 49.0 50.0 62.0
func (s *Server) repeatedKeys(op string, rows []storage.Record, keyField string, places []int) map[int]dml.Result {
	if op != "upsert" || keyField == "" || len(rows) < 2 {
		return nil
	}
	key := func(i int) (string, dml.UpsertKey, bool) {
		object, ok := storage.ResolveObjectName(*s.Org, rows[i].Object)
		if !ok || rows[i].ID != "" {
			return "", dml.UpsertKey{}, false
		}
		name, field, ok := storage.ResolveFieldDefinition(s.Org.Objects[object].Definition, s.Org.Namespace, keyField)
		value, given := rows[i].GetField(name)
		return object, dml.NewUpsertKey(name, field, value), ok && given
	}
	if len(places) != len(rows) {
		return dml.RepeatedKeys(len(rows), key)
	}
	at := make(map[int]int, len(places))
	for i, place := range places {
		at[place] = i
	}
	var refused map[int]dml.Result
	for place, result := range dml.RepeatedKeys(places[len(places)-1]+1, func(place int) (string, dml.UpsertKey, bool) {
		i, ok := at[place]
		if !ok {
			return "", dml.UpsertKey{}, false
		}
		return key(i)
	}) {
		if refused == nil {
			refused = make(map[int]dml.Result)
		}
		refused[at[place]] = result
	}
	return refused
}

// parentRoute names the routes whose answers to a missing parent and to the
// change of a master are captured. Bulk API 1.0, SOAP and the UI API have no row
// and answer as before.
func parentRoute(r *http.Request) bool {
	switch valueRoute(r) {
	case "", "bulk 1", "soap":
		return false
	}
	return true
}

// upsertedRecord finds the one record that a row of an upsert updates. created
// means that there is none. hidden means that the caller cannot read the key or
// the record: the save gives such a row its access refusal, and nothing of the
// record goes into an answer.
func upsertedRecord(a *vm.DataAccess, org *storage.OrgState, row storage.Record, keyField string) (stored storage.Record, created, hidden bool) {
	object, ok := storage.ResolveObjectName(*org, row.Object)
	if !ok {
		return storage.Record{}, false, false
	}
	state := org.Objects[object]
	name, field, ok := storage.ResolveFieldDefinition(state.Definition, org.Namespace, keyField)
	if !ok {
		return storage.Record{}, false, false
	}
	if !readableKey(a, object, name) {
		return storage.Record{}, false, true
	}
	value, _ := row.GetField(name)
	key := dml.NewUpsertKey(name, field, value)
	stored, id, matches := findExternalIDRecord(nil, state, key)
	if a != nil && matches != 0 {
		if _, _, seen := findExternalIDRecord(a, state, key); seen != matches {
			return storage.Record{}, false, true
		}
	}
	if matches != 1 {
		return storage.Record{}, matches == 0, false
	}
	stored.ID = id
	return stored, false, false
}

// nameHiddenReference adds the Id that the request sent for a parent that the
// caller cannot see. NATIVE upsert_single_parent/org.tsv user.*.hiddenParent*
func nameHiddenReference(a *vm.DataAccess, org *storage.OrgState, row storage.Record, result *dml.Result) {
	const text = "insufficient access rights on cross-reference id"
	object, ok := storage.ResolveObjectName(*org, row.Object)
	if !ok || result.Success || len(result.Errors) != 1 || result.Errors[0].Message != text {
		return
	}
	definition := org.Objects[object].Definition
	for _, name := range slices.Sorted(maps.Keys(row.Fields)) {
		value := row.Fields[name]
		name, field, ok := storage.ResolveFieldDefinition(definition, org.Namespace, name)
		if !ok || field.Type != storage.FieldReference {
			continue
		}
		id := string(value.ID)
		if value.Kind != storage.ValueID {
			id = value.String
		}
		one := storage.Record{Object: object, Fields: map[string]storage.Value{name: value}}
		if len(id) >= 15 && !a.CanReference(one) {
			result.Error = text + ": " + id[:15]
			result.Errors[0].Message = result.Error
			return
		}
	}
}

// nameRefusedUpserts gives the failed rows of an upsert the Id of the record
// that they found, from API 62.0 on.
//
// NATIVE collection_parent_and_flow_text/org.tsv upsertOld.* and bulk2.tsv
func (s *Server) nameRefusedUpserts(r *http.Request, rows []storage.Record, keyField string, results []dml.Result) []dml.Result {
	if keyField == "" || !parentRoute(r) || requestMajor(r) < 62 || len(rows) != len(results) {
		return results
	}
	var access *vm.DataAccess
	for i, result := range results {
		if result.Success || result.ID != "" || result.UpsertCreated {
			continue
		}
		if access == nil {
			access = s.dataAccess(r)
		}
		stored, _, _ := upsertedRecord(access, s.Org, rows[i], keyField)
		results[i].ID = stored.ID
	}
	return results
}

// refusedMaster refuses the change of a master that cannot change. An update
// cannot even name it; an upsert can repeat it.
//
// NATIVE collection_parent_and_flow_text/org.tsv update.CpDet__c.* and
// upsertOld.CpDet__c.*, single.tsv single.update.CpDet__c.*, and bulk2.tsv
func (s *Server) refusedMaster(a *vm.DataAccess, op string, row storage.Record, keyField string) *dml.Error {
	if op != "update" && op != "upsert" {
		return nil
	}
	object, ok := storage.ResolveObjectName(*s.Org, row.Object)
	if !ok {
		return nil
	}
	definition := s.Org.Objects[object].Definition
	for _, name := range slices.Sorted(maps.Keys(row.Fields)) {
		value := row.Fields[name]
		name, field, ok := storage.ResolveFieldDefinition(definition, s.Org.Namespace, name)
		if !ok || !field.MasterDetail || field.ReparentableMasterDetail {
			continue
		}
		if op == "update" {
			return &dml.Error{StatusCode: "INVALID_FIELD_FOR_INSERT_UPDATE", Fields: []string{name}, Message: "Unable to create/update fields: " + name + ". Please check the security settings of this field and verify that it is read/write for your profile or permission set."}
		}
		if a != nil && !a.ReadField(object, name) {
			return nil // The save refuses the field without its value.
		}
		stored, _, _ := upsertedRecord(a, s.Org, row, keyField)
		if stored.ID == "" {
			return nil
		}
		text := func(value storage.Value) string {
			if value.Kind == storage.ValueID {
				return storage.ID18(string(value.ID))
			}
			return storage.ID18(value.String)
		}
		current, _ := stored.GetField(name)
		if sent, held := text(value), text(current); sent != "" && sent != held {
			return &dml.Error{StatusCode: "INVALID_FIELD_FOR_INSERT_UPDATE", Fields: []string{name}, Message: "Attempting to update (as part of an upsert) parent field " + name + " with new value " + sent + ", current value is " + held}
		}
	}
	return nil
}

// refusedField refuses a null checkbox, null for a parent record ("Parent__r": null), and
// a number that is too large for its field.
func (s *Server) refusedField(record storage.Record, major int) *dml.Error {
	object, ok := storage.ResolveObjectName(*s.Org, record.Object)
	if !ok {
		return nil
	}
	definition := s.Org.Objects[object].Definition
	label := func(name string, field storage.Field) string {
		if text := strings.TrimSpace(field.Label); text != "" {
			return text
		}
		return name
	}
	for _, name := range slices.Sorted(maps.Keys(record.ExplicitNulls)) {
		if _, lookup, ok := relationshipFieldByName(definition, name); ok && record.HasExplicitNull(name) {
			// NATIVE parent_key_update/org.tsv *.nullrel at 50.0, 62.0 and 68.0
			name = storage.ParentRelationshipName(lookup)
			return &dml.Error{StatusCode: "INVALID_FIELD_FOR_INSERT_UPDATE", Message: object + ": bad field names on insert/update call: " + name, Fields: []string{name}}
		}
		if name, field, ok := storage.ResolveFieldDefinition(definition, s.Org.Namespace, name); ok && field.Type == storage.FieldBoolean && record.HasExplicitNull(name) {
			if !storage.FieldFlagValue(field.Createable, true) || !storage.FieldFlagValue(field.Updateable, true) || name == "OptionsPreserveGuestCartEnabled" {
				continue // A read-only field has its own error. A null here is a default of WebStore.
			}
			return &dml.Error{StatusCode: "INVALID_TYPE_ON_FIELD_IN_RECORD", Message: label(name, field) + ": value not of required type: ", Fields: []string{name}}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(record.Fields)) {
		value := record.Fields[name]
		name, field, ok := storage.ResolveFieldDefinition(definition, s.Org.Namespace, name)
		if !ok {
			continue
		}
		text, digits, over := dml.NumberOverflow(field, value)
		if !over {
			continue
		}
		if number, err := strconv.ParseFloat(text, 64); err == nil {
			text = string(restQueryDouble(number))
		}
		if major >= 65 {
			text = fmt.Sprintf("the number %s is too large; please enter a value with no more than %d digits and %d decimal places", text, digits, field.Scale)
		}
		return &dml.Error{StatusCode: "NUMBER_OUTSIDE_VALID_RANGE", Message: label(name, field) + ": value outside of valid range on numeric field: " + text, Fields: []string{name}}
	}
	return nil
}

// requestMajor is the API version in the path of a request.
func requestMajor(r *http.Request) int {
	for _, part := range strings.Split(r.URL.Path, "/") {
		if major := canonicalRESTMajor(part); major != 0 {
			return major
		}
	}
	return 0
}

type failingReader struct{ err error }

func (f failingReader) Read([]byte) (int, error) {
	if f.err != nil {
		return 0, f.err
	}
	return 0, io.EOF
}

// bulkCellValue converts a cell of a Bulk job or a SOAP element. ok is false for a
// form without a captured row, and refused is the end of Salesforce's message.
func bulkCellValue(field storage.Field, cell string) (value storage.Value, refused string, ok bool) {
	switch field.Type {
	case storage.FieldDecimal:
		if value, ok = storage.FieldForm(field, storage.StringValue(cell)); ok {
			return value, "", true
		}
		return value, "is not valid for the type xsd:double", true
	case storage.FieldBoolean:
		switch strings.ToLower(cell) {
		case "true", "1":
			return storage.BooleanValue(true), "", true
		case "false", "0":
			return storage.BooleanValue(false), "", true
		}
		return value, "is not valid for type xsd:boolean, should be '0', '1', 'true' or 'false'", true
	case storage.FieldDate:
		text := cell
		if _, ok := storage.ParseDateTime(cell); ok {
			text = cell[:len(time.DateOnly)] // the day as it is written
		}
		if day, ok := dayText(text, false); ok {
			return storage.DateValue(day), "", true
		}
		return value, "is not a valid value for the type xsd:date", true
	case storage.FieldDateTime:
		if _, ok := storage.ParseDateTime(cell); ok {
			return storage.DateTimeValue(cell), "", true
		}
		return value, "is not a valid value for the type xsd:dateTime", true
	case storage.FieldTime:
		if clock, err := time.Parse(time.TimeOnly, strings.TrimSuffix(cell, "Z")); err == nil {
			return storage.StringValue(clock.Format("15:04:05.000Z")), "", true
		}
		return value, "is not a valid value for the type xsd:time", true
	}
	return value, "", false
}

// bulkCellError refuses one cell of a row. Columns count from zero.
type bulkCellError struct {
	column       int
	field, cell  string
	notValidText string
}

const bulkCellFailure = "Failed to deserialize field at col "

// refusedValueCode reports whether a row failed because of one value.
func refusedValueCode(code, message string) bool {
	return code == "INVALID_FIELD" && strings.HasPrefix(message, bulkCellFailure) || code == "NUMBER_OUTSIDE_VALID_RANGE" || code == "INVALID_TYPE_ON_FIELD_IN_RECORD"
}

func (e bulkCellError) Error() string {
	return fmt.Sprintf(bulkCellFailure+"%d. Due to, '%s' %s", e.column, e.cell, e.notValidText)
}

// bulkResultCell writes a cell of a result file as Salesforce repeats it.
func bulkResultCell(field storage.Field, cell string) string {
	value, refused, ok := bulkCellValue(field, cell)
	if cell == "" || !ok || refused != "" {
		return cell
	}
	switch value.Kind {
	case storage.ValueDecimal:
		if number, err := strconv.ParseFloat(value.Decimal, 64); err == nil {
			return string(restQueryDouble(number))
		}
	case storage.ValueBoolean:
		return strconv.FormatBool(value.Boolean)
	case storage.ValueDateTime:
		if instant, ok := storage.ParseDateTime(cell); ok {
			return instant.UTC().Format("2006-01-02T15:04:05.000Z")
		}
	case storage.ValueDate, storage.ValueString:
		return value.String
	}
	return cell
}

// restDateTime writes a stored datetime as REST answers it, and other text as
// it is.
func restDateTime(text string) string {
	if len(text) < len("2006-01-02T15:04:05") || text[10] != 'T' {
		return text
	}
	if instant, ok := storage.ParseDateTime(text); ok {
		return instant.UTC().Format("2006-01-02T15:04:05.000+0000")
	}
	return text
}
