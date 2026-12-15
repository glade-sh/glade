package dwgo

import (
	"errors"
	"fmt"
	"time"

	"github.com/glade-sh/glade/internal/dataweave"
)

func fromTyped(typed dataweave.TypedValue) value {
	v := value{kind: typed.Kind, text: typed.Text, class: typed.Type, flag: typed.Boolean}
	switch typed.Kind {
	case "map":
		// Keep the bound wrapper distinct from an object literal or an
		// explicit "as Object {class: ...}" in the transform.
		v.class = "Map_Wrapper"
	case "list":
		// The Apex writer returns an Object list, including for a bound
		// Set or a list whose elements change type during conversion.
		v.class = ""
	}
	if len(typed.Elements) != 0 {
		v.items = make([]value, len(typed.Elements))
		for i, item := range typed.Elements {
			v.items[i] = fromTyped(item)
		}
	}
	if len(typed.Fields) != 0 {
		v.fields = make([]field, len(typed.Fields))
		for i, item := range typed.Fields {
			v.fields[i] = field{name: item.Name, value: fromTyped(item.Value)}
		}
	}
	return v
}

var errApexClassRequired = errors.New("Need to specify Apex object type with 'as' clause")

func toTyped(v value, root string, depth int, nodes *int) (dataweave.TypedValue, error) {
	(*nodes)++
	if depth > maxDepth || *nodes > maxNodes {
		return dataweave.TypedValue{}, &dataweave.HostError{Kind: "typed-output", Detail: "DataWeave typed output exceeds structure limit"}
	}
	typed := dataweave.TypedValue{Kind: v.kind, Type: v.class, Text: v.text, Boolean: v.flag}
	switch v.kind {
	case "query-list":
		return dataweave.TypedValue{}, fmt.Errorf("Invalid type: %q, while writing application/apex at %s.", "Map_Wrapper", root)
	case "map":
		if v.class != "" {
			return dataweave.TypedValue{}, fmt.Errorf("Invalid type: %q, while writing application/apex at %s.", v.class, root)
		}
		return dataweave.TypedValue{}, errApexClassRequired
	case "object":
		if v.class == "" {
			return dataweave.TypedValue{}, errApexClassRequired
		}
		typed.Fields = make([]dataweave.TypedField, len(v.fields))
		for i, item := range v.fields {
			value, err := toTyped(item.value, root, depth+1, nodes)
			if err != nil {
				return dataweave.TypedValue{}, err
			}
			typed.Fields[i] = dataweave.TypedField{Name: item.name, Value: value}
		}
	case "list":
		typed.Elements = make([]dataweave.TypedValue, len(v.items))
		for i, item := range v.items {
			var err error
			typed.Elements[i], err = toTyped(item, root, depth+1, nodes)
			if err != nil {
				return dataweave.TypedValue{}, err
			}
		}
	case "integer", "long":
		typed.Kind = "decimal"
		typed.Type = ""
	case "datetime":
		date, err := time.Parse(time.RFC3339Nano, v.text)
		if err != nil {
			return dataweave.TypedValue{}, err
		}
		typed.Text = date.UTC().Format(time.RFC3339)
	case "key", "type":
		typed.Kind = "string"
	case "string", "decimal", "boolean", "null", "time", "date", "blob":
	default:
		return dataweave.TypedValue{}, &dataweave.HostError{Kind: "unsupported-typed-output", Detail: "DataWeave output cannot be converted to an Apex value"}
	}
	return typed, nil
}
