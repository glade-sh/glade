package dwgo

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestReadXMLOrderedFieldsAndAttributes(t *testing.T) {
	input := "\ufeff" + `<?xml version="1.0" encoding="UTF-8"?>
<root name="A &amp; B">
  <value>owned &lt;data&gt;</value>
  <value code="&#x41;">second</value>
  <empty/>
</root>`
	got, err := readXML([]byte(input), format{})
	if err != nil {
		t.Fatal(err)
	}
	want := value{kind: "map", fields: []field{{
		name:  "root",
		attrs: []field{{name: "name", value: value{kind: "string", text: "A & B"}}},
		value: value{kind: "map", fields: []field{
			{name: "value", value: value{kind: "string", text: "owned <data>"}},
			{name: "value", value: value{kind: "string", text: "second"}, attrs: []field{
				{name: "code", value: value{kind: "string", text: "A"}},
			}},
			{name: "empty", value: value{kind: "null"}},
		}},
	}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("readXML = %#v, want %#v", got, want)
	}
}

func TestXMLMixedContentRoundTrip(t *testing.T) {
	f := format{options: map[string]value{
		"writeDeclaration": {kind: "boolean"},
		"indent":           {kind: "boolean", flag: true},
	}}
	for _, tc := range []struct{ input, want string }{
		{`<p>before <b>bold</b> <![CDATA[between & ]]><i>italic</i> after</p>`,
			`<p>before <b>bold</b> between &amp; <i>italic</i> after</p>`},
		{`<p><b>bold</b> <i>italic</i></p>`, `<p><b>bold</b> <i>italic</i></p>`},
	} {
		v, err := readXML([]byte(tc.input), format{})
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := writeXML(&out, v, f); err != nil {
			t.Fatal(err)
		}
		if out.String() != tc.want {
			t.Errorf("writeXML = %q, want %q", out.String(), tc.want)
		}
	}
}

func TestXMLRootSelector(t *testing.T) {
	result, err := Execute(context.Background(), dataweave.Request{
		APIVersion: "67.0",
		Source:     "output application/json\n---\npayload.root.value",
		Inputs: map[string]dataweave.Input{"payload": {
			MIMEType: "application/xml",
			Data:     []byte(`<root><value>owned</value></root>`),
		}},
	})
	if err != nil || strings.TrimSpace(string(result.Data)) != `"owned"` {
		t.Fatalf("XML selector = %q, %v", result.Data, err)
	}
}

func TestWriteXMLMultipleInputRecipe(t *testing.T) {
	price := func(currency, amount string) field {
		return field{name: "price", value: value{kind: "decimal", text: amount}, attrs: []field{
			{name: "currency", value: value{kind: "string", text: currency}},
		}}
	}
	book := field{
		name:  "book",
		attrs: []field{{name: "year", value: value{kind: "integer", text: "2005"}}},
		value: value{kind: "object", fields: []field{
			price("EUR", "27.6"), price("ARS", "262.8"),
			{name: "title", value: value{kind: "string", text: "Everyday Italian"}},
			{name: "authors", value: value{kind: "object", fields: []field{
				{name: "author", value: value{kind: "list", items: []value{
					{kind: "string", text: "Giada De Laurentiis"},
					{kind: "string", text: "A & B"},
				}}},
			}}},
		}},
	}
	v := value{kind: "object", fields: []field{{name: "books", value: value{
		kind: "object", fields: []field{book},
	}}}}
	var out bytes.Buffer
	if err := writeXML(&out, v, format{}); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, fragment := range []string{
		`<book year="2005">`,
		`<price currency="EUR">27.6</price><price currency="ARS">262.8</price>`,
		`<author>Giada De Laurentiis</author><author>A &amp; B</author>`,
	} {
		if !strings.Contains(got, fragment) {
			t.Errorf("writeXML = %q, missing %q", got, fragment)
		}
	}
}

func TestReadXMLRejectsUnsupportedDocuments(t *testing.T) {
	for _, tc := range []struct{ name, input, want string }{
		{"DTD", `<!DOCTYPE root><root/>`, "DTD"},
		{"external entity", `<!DOCTYPE root [<!ENTITY outside SYSTEM "file:///owned.xml">]><root>&outside;</root>`, "DTD"},
		{"unknown entity", `<root>&unknown;</root>`, "entity"},
		{"wrong encoding", `<?xml version="1.0" encoding="ISO-8859-1"?><root/>`, "encoding"},
		{"invalid UTF-8", "<root>\xff</root>", "UTF-8"},
		{"duplicate attributes", `<root id="1" id="2"/>`, "duplicate"},
		{"namespace", `<p:root xmlns:p="urn:owned"/>`, "namespace"},
		{"multiple roots", `<root/><other/>`, "root"},
		{"missing root", `<!--comment-->`, "root"},
		{"outside text", `<root/>tail`, "outside"},
		{"depth limit", strings.Repeat("<n>", 65) + strings.Repeat("</n>", 65), "depth limit"},
		{"node limit", `<root>` + strings.Repeat(`<n/>`, 100000) + `</root>`, "node limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := readXML([]byte(tc.input), format{})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestXMLRejectsUnsupportedOptionsAndValues(t *testing.T) {
	f := format{options: map[string]value{"supportDtd": {kind: "boolean", flag: true}}}
	if _, err := readXML([]byte(`<root/>`), f); err == nil || !strings.Contains(err.Error(), "supportDtd") {
		t.Fatalf("read error = %v", err)
	}
	for _, tc := range []struct {
		name string
		root field
		f    format
		want string
	}{
		{"unknown option", field{name: "root"}, f, "supportDtd"},
		{"option type", field{name: "root"}, format{options: map[string]value{
			"indent": {kind: "string", text: "true"},
		}}, "Boolean"},
		{"invalid element name", field{name: `tag/>`}, format{}, "name"},
		{"invalid attribute name", field{name: "tag", attrs: []field{{name: `x="`}}}, format{}, "name"},
		{"invalid character", field{name: "tag", value: value{kind: "string", text: "\x00"}}, format{}, "character"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := writeXML(&out, value{kind: "map", fields: []field{tc.root}}, tc.f)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("write error = %v, want %q", err, tc.want)
			}
		})
	}
}

type xmlTestErrorWriter struct{ err error }

func (w xmlTestErrorWriter) Write([]byte) (int, error) { return 0, w.err }

func TestWriteXMLPropagatesWriterError(t *testing.T) {
	want := errors.New("output limit")
	v := value{kind: "map", fields: []field{{name: "root", value: value{kind: "null"}}}}
	if err := writeXML(xmlTestErrorWriter{err: want}, v, format{}); !errors.Is(err, want) {
		t.Fatalf("write error = %v, want %v", err, want)
	}
}
