package dwgo

import (
	"encoding/base64"
	"fmt"
)

const binaryModule = "dw::core::Binaries"

func binaryBuiltin(name string) (value, bool) {
	switch name {
	case "toBase64":
		return value{kind: "function", class: "1", call: encodeBase64}, true
	case "fromBase64":
		return value{kind: "function", class: "1", call: decodeBase64}, true
	default:
		return value{}, false
	}
}

func encodeBase64(args []value) (value, error) {
	if len(args) != 1 {
		return value{}, fmt.Errorf("toBase64 expects one argument")
	}
	switch args[0].kind {
	case "blob":
		return value{kind: "string", text: args[0].text}, nil
	case "string":
		text := args[0].text
		if base64.StdEncoding.EncodedLen(len(text)) > evalMaxBytes {
			return value{}, outputLimit()
		}
		return value{kind: "string", text: base64.StdEncoding.EncodeToString([]byte(text))}, nil
	default:
		return value{}, fmt.Errorf("toBase64 expects a Binary or String value")
	}
}

func decodeBase64(args []value) (value, error) {
	if len(args) != 1 || args[0].kind != "string" {
		return value{}, fmt.Errorf("fromBase64 expects one String argument")
	}
	data, err := base64.StdEncoding.Strict().DecodeString(args[0].text)
	if err != nil {
		return value{}, fmt.Errorf("invalid Base64 value")
	}
	return value{kind: "blob", text: base64.StdEncoding.EncodeToString(data)}, nil
}
