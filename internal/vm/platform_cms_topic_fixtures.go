package vm

import (
	"fmt"
	"math"
	"strings"
)

func validProjectCMSTopicArgs(args []Value) bool {
	kinds := [...]ValueKind{ValueString, ValueList, ValueInt, ValueInt, ValueString, ValueString}
	if len(args) != len(kinds) {
		return false
	}
	for i, arg := range args {
		if arg.Kind == ValueNull {
			continue
		}
		if arg.Kind != kinds[i] {
			return false
		}
		switch arg.Kind {
		case ValueInt:
			if strings.EqualFold(arg.Type, "Long") || arg.Int < math.MinInt32 || arg.Int > math.MaxInt32 {
				return false
			}
		case ValueList:
			elementType, _ := collectionElementType(arg.Type)
			if arg.Type != "" && !strings.EqualFold(elementType, "String") && !strings.EqualFold(elementType, "System.String") {
				return false
			}
			for _, topic := range arg.Coll.GetList() {
				if topic.Kind != ValueString && topic.Kind != ValueNull {
					return false
				}
			}
		}
	}
	return true
}

// A replay row can supply the scalar node shapes read by the Lightning client.
// Nodes with a structured nodeType still use the generated ConnectApi schema.
func decodeProjectCMSTopicNode(node Value, fields []orderedJSONField) (Value, bool, error) {
	var nodeType string
	var isScalar bool
	for _, field := range fields {
		if strings.EqualFold(field.name, "nodeType") {
			nodeType, isScalar = field.value.(string)
			break
		}
	}
	if !isScalar {
		return Null, false, nil
	}
	var contentField string
	switch nodeType {
	case "Text", "RichText":
		contentField = "value"
	case "Media":
		contentField = "url"
	default:
		return Null, true, fmt.Errorf("unsupported CMS topic nodeType %q", nodeType)
	}
	for _, field := range fields {
		var name string
		switch {
		case strings.EqualFold(field.name, "nodeType"):
			name = "nodeType"
		case strings.EqualFold(field.name, contentField):
			name = contentField
		default:
			return Null, true, fmt.Errorf("unknown CMS topic %s node field %s", nodeType, field.name)
		}
		if _, exists := node.Fields[name]; exists {
			return Null, true, fmt.Errorf("duplicate CMS topic node field %s", name)
		}
		if field.value == nil {
			node.Fields[name] = Null
		} else if text, ok := field.value.(string); ok {
			node.Fields[name] = String(text)
		} else {
			return Null, true, fmt.Errorf("expected string for CMS topic node field %s", name)
		}
	}
	return node, true, nil
}
