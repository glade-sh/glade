package dwgo

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestBuiltinLookupAndDenial(t *testing.T) {
	for _, name := range []string{"notABuiltin", "dw::Other::upper", "dw::Core::envVar", "dw::System::upper"} {
		if _, ok := builtinValue(name); ok {
			t.Errorf("resolved unknown builtin %q", name)
		}
	}
	for _, test := range []struct{ name, message string }{
		{"readUrl", "readUrl"},
		{"dw::Core::readUrl", "readUrl"},
		{"envVar", "Environment"},
		{"dw::System::envVar", "Environment"},
		{"dw::System::envVars", "Environment"},
		{"java!java::lang::System::getProperty", "Java interop"},
	} {
		fn, ok := builtinValue(test.name)
		if !ok || fn.kind != "function" || fn.call == nil {
			t.Errorf("%s did not resolve to a function", test.name)
			continue
		}
		const marker = "host-access-argument"
		_, err := fn.call([]value{{kind: "string", text: marker}})
		if err == nil || !strings.Contains(err.Error(), test.message) || strings.Contains(err.Error(), marker) {
			t.Errorf("%s denial: %v", test.name, err)
		}
	}
}

func TestBuiltinCoreValues(t *testing.T) {
	text := func(s string) value { return value{kind: "string", text: s} }
	num := func(s string) value { return value{kind: "decimal", text: s} }
	array := func(items ...value) value { return value{kind: "list", items: items} }
	null := value{kind: "null"}
	for _, test := range []struct {
		name string
		args []value
		want value
	}{
		{"upper", []value{text("first owned")}, text("FIRST OWNED")},
		{"dw::Core::upper", []value{text("owned")}, text("OWNED")},
		{"upper", []value{null}, null},
		{"lower", []value{text("OWNED")}, text("owned")},
		{"trim", []value{text("\t first owned \n")}, text("first owned")},
		{"sizeOf", []value{text("aé")}, num("2")},
		{"sizeOf", []value{array(text("a"), text("b"))}, num("2")},
		{"sizeOf", []value{{kind: "blob", text: "AP+A"}}, num("3")},
		{"sizeOf", []value{value{kind: "object", fields: []field{{name: "a", value: null}}}}, num("1")},
		{"isEmpty", []value{null}, value{kind: "boolean", flag: true}},
		{"contains", []value{array(num("1.0")), {kind: "long", text: "1"}}, value{kind: "boolean", flag: true}},
		{"sum", []value{array()}, num("0")},
		{"sum", []value{array(num("1234567890123456789012345678.125"), num("0.001"))}, num("1234567890123456789012345678.126")},
		{"sum", []value{array(num("3e-40"), num("1e-40"))}, num("0.0000000000000000000000000000000000000004")},
		{"sum", []value{array(value{kind: "long", text: "9007199254740993"}, value{kind: "integer", text: "1"})}, num("9007199254740994")},
		{"avg", []value{array(num("0.125"), num("0.375"))}, num("0.25")},
		{"min", []value{array(num("0.125"), num("0.375"))}, num("0.125")},
		{"max", []value{array(text("first"), text("second"))}, text("second")},
		{"ceil", []value{num("1234567890123456789012345678.001")}, num("1234567890123456789012345679")},
		{"mod", []value{num("2.2"), num("2")}, num("0.2")},
		{"log", []value{text("unchanged")}, text("unchanged")},
		{"log", []value{text("owned label"), array(num("1"), null)}, array(num("1"), null)},
		{"flatten", []value{array(array(num("1"), array(num("2"))), array(), null)}, array(num("1"), array(num("2")), null)},
		{"splitBy", []value{text("first.middle"), text(".")}, array(text("first"), text("middle"))},
		{"joinBy", []value{array(text("first"), text("middle")), text(".")}, text("first.middle")},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := builtinTestCall(t, test.name, test.args...)
			if err != nil || !reflect.DeepEqual(got, test.want) {
				t.Errorf("got %+v, %v, want %+v", got, err, test.want)
			}
		})
	}
	if _, err := builtinTestCall(t, "sum", array(text("1"))); err == nil {
		t.Error("sum accepted a nonnumeric item")
	}
	if _, err := builtinTestCall(t, "upper"); err == nil {
		t.Error("upper accepted no arguments")
	}
}

func TestBuiltinReadAndWriteFormats(t *testing.T) {
	const raw = `{"number": 1234567890123456789012345678.125}`
	json := value{kind: "string", text: "application/json"}
	parsed, err := builtinTestCall(t, "read", value{kind: "string", text: raw}, json)
	if err != nil {
		t.Fatal(err)
	}
	options := value{kind: "object", fields: []field{{name: "indent", value: value{kind: "boolean"}}}}
	written, err := builtinTestCall(t, "write", parsed, json, options)
	if err != nil || written.kind != "string" || written.text != raw {
		t.Fatalf("round trip got %+v, %v, want %s", written, err, raw)
	}
	if _, err := builtinTestCall(t, "read", value{kind: "string", text: "{"}, json); err == nil {
		t.Error("read accepted malformed JSON")
	}
	parsedBlob, err := builtinTestCall(t, "read", value{kind: "blob", text: "MjU="}, json)
	if err != nil || parsedBlob.text != "25" {
		t.Errorf("read Binary JSON got %+v, %v", parsedBlob, err)
	}
	for _, mediaType := range []string{"application/java", `Application/Java; charset="utf-8"`} {
		result, err := builtinTestCall(t, "write", parsed, value{kind: "string", text: mediaType})
		var host *dataweave.HostError
		if !errors.As(err, &host) || host.Kind != "unsupported-output-format" || result.kind != "" || result.text != "" {
			t.Errorf("write(%s) got %+v, %v", mediaType, result, err)
		}
	}
}

func TestBuiltinSourceShadowAndLazyDenial(t *testing.T) {
	const source = `%dw 2.0
import envVar as environment from dw::System
fun readUrl(text) = dw::Core::upper(text)
var external = dw::Core::readUrl
output application/json indent=false
---
if (false) external("unused")
else if (false) environment("unused")
else write(read(readUrl("7"), "application/json"), "application/json", {indent: false})`
	result, err := Execute(context.Background(), dataweave.Request{Source: source, APIVersion: "67.0"})
	if err != nil || string(result.Data) != `"7"` {
		t.Fatalf("source got %s, %v", result.Data, err)
	}
	result, err = Execute(context.Background(), dataweave.Request{
		Source: strings.Replace(source, "else if (false)", "else if (true)", 1), APIVersion: "67.0",
	})
	if err == nil || !strings.Contains(err.Error(), "Environment") || len(result.Data) != 0 {
		t.Errorf("called environment function got %s, %v", result.Data, err)
	}
}

func builtinTestCall(t *testing.T, name string, args ...value) (value, error) {
	t.Helper()
	fn, ok := builtinValue(name)
	if !ok || fn.kind != "function" || fn.call == nil {
		t.Fatalf("%s did not resolve to a function", name)
	}
	return fn.call(args)
}
