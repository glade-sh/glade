package storage

import (
	"encoding/json"
	"unicode/utf8"
)

// Blobs hold raw bytes. JSON strings replace invalid UTF-8, so give those
// blobs a separate base64 field. Existing strings, even base64 text, are literal.
type valueJSON Value

type binaryValueJSON struct {
	valueJSON
	Bytes []byte `json:"base64,omitempty"`
}

func (v Value) MarshalJSON() ([]byte, error) {
	if v.Kind != ValueBlob || utf8.ValidString(v.String) {
		return json.Marshal(valueJSON(v))
	}
	data := []byte(v.String)
	v.String = ""
	return json.Marshal(binaryValueJSON{valueJSON(v), data})
}

func (v *Value) UnmarshalJSON(data []byte) error {
	wire := binaryValueJSON{valueJSON: valueJSON(*v)}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*v = Value(wire.valueJSON)
	if v.Kind == ValueBlob && wire.Bytes != nil {
		v.String = string(wire.Bytes)
	}
	return nil
}
