package server

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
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

// An explicit Id or null wins over a nested key in SOAP and Bulk; REST refuses the two. An empty cell or element is
// neither.
func suppliesReference(row storage.Record, field string) bool {
	value, ok := row.GetField(field)
	return row.HasExplicitNull(field) || ok && !(value.Kind == storage.ValueString && value.String == "")
}

// refuse gives the next record of the request a result without a save.
func (body *compositeSObjectBody) refuse(result dml.Result) {
	if body.failed == nil {
		body.failed = make(map[int]dml.Result)
	}
	body.failed[len(body.Records)+len(body.failed)] = result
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
