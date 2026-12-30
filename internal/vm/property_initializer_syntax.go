package vm

import "strings"

// PropertyInitializerSyntaxError names the initializer that follows a
// property's accessor block. Salesforce takes the block as the end of the
// property and expects the class body to go on.
//
// NATIVE field-named-as-type/org.tsv TopConstPropInitI, TopConstPropInitS,
// TopEnumPropInitI and TopEnumPropInitS at API 50.0 and 58.0.
func PropertyInitializerSyntaxError(source string) *ApexSyntaxError {
	tokens, err := lexWithAnnotations(source, true)
	if err != nil {
		return nil
	}
	depth, accessors := 0, -1
	for i := 0; i < len(tokens); i++ {
		switch tokens[i].text {
		case "{":
			depth++
			if accessors < 0 && opensAccessorBlock(tokens[i+1:]) {
				accessors = depth
			}
		case "}":
			if depth == accessors {
				accessors = -1
				if i+1 < len(tokens) && tokens[i+1].text == "=" {
					message := "Expecting '}' but was: '='"
					return &ApexSyntaxError{Message: message, NativeMessage: message, Offset: tokens[i+1].pos, EndOffset: tokens[i+1].pos + 1}
				}
			}
			depth--
		}
	}
	return nil
}

func opensAccessorBlock(tokens []token) bool {
	for i := 0; i+1 < len(tokens); i++ {
		switch strings.ToLower(tokens[i].text) {
		case "public", "private", "protected", "global":
			continue
		case "get", "set":
			return tokens[i+1].text == ";" || tokens[i+1].text == "{"
		default:
			return false
		}
	}
	return false
}
