package dwgo

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func simpleTestField(name, text string) field {
	return field{name: name, value: value{kind: "string", text: text}}
}

func TestSimpleURLEncoded(t *testing.T) {
	input := "tag=one&display+name=%40here&tag=two+words&flag%25&empty=&=%2B%3D"
	want := value{kind: "map", fields: []field{
		simpleTestField("tag", "one"), simpleTestField("display name", "@here"),
		simpleTestField("tag", "two words"), simpleTestField("flag%", ""),
		simpleTestField("empty", ""), simpleTestField("", "+="),
	}}
	got, err := readURLEncoded([]byte(input), format{})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("readURLEncoded() = %#v, %v, want %#v", got, err, want)
	}

	want.fields[3].value = value{kind: "null"}
	want.fields = append(want.fields,
		field{name: "count", value: value{kind: "integer", text: "37"}},
		simpleTestField("✓", "*-.~_;=中"),
	)
	var out strings.Builder
	err = writeURLEncoded(&out, want, format{})
	wantOutput := input + "&count=37&%E2%9C%93=*-.%7E_%3B%3D%E4%B8%AD"
	if err != nil || out.String() != wantOutput {
		t.Fatalf("writeURLEncoded() = %q, %v, want %q", out.String(), err, wantOutput)
	}

	got, err = readURLEncoded([]byte("&&key=a=b&&"), format{})
	if err != nil || !reflect.DeepEqual(got.fields, []field{simpleTestField("key", "a=b")}) {
		t.Fatalf("readURLEncoded() with empty components = %#v, %v", got, err)
	}
}

func TestSimpleProperties(t *testing.T) {
	input := " \t# ignore\\\r\nhost: localhost\rport  =  1234\n" +
		"host=example\npath\\ with\\ spaces\\:\\==start\\\r\n\t middle\\\r\f  end  \n" +
		"bare\n=empty key\nescaped=\\t\\n\\r\\f\\\\\\!\\b\\u00e9\\uD83D\\uDE00\n"
	want := value{kind: "map", fields: []field{
		simpleTestField("host", "localhost"), simpleTestField("port", "1234"),
		simpleTestField("host", "example"), simpleTestField("path with spaces:=", "startmiddleend  "),
		simpleTestField("bare", ""), simpleTestField("", "empty key"),
		simpleTestField("escaped", "\t\n\r\f\\!bé😀"),
	}}
	got, err := readProperties([]byte(input), format{})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("readProperties() = %#v, %v, want %#v", got, err, want)
	}

	want.fields = append(want.fields, simpleTestField("#!", "  =value:\\"),
		simpleTestField("odd", "left\\#right"))
	var out strings.Builder
	f := format{options: map[string]value{
		"encoding": {kind: "string", text: "UTF-8"}, "deferred": {kind: "boolean"},
		"bufferSize": {kind: "decimal", text: "9.0"},
	}}
	if err := writeProperties(&out, want, f); err != nil {
		t.Fatal(err)
	}
	wantOutput := "host=localhost\nport=1234\nhost=example\npath\\ with\\ spaces\\:\\==startmiddleend  \n" +
		"bare=\n=empty key\nescaped=\\t\\n\\r\\f\\\\\\!bé😀\n\\#\\!=\\ \\ \\=value\\:\\\\\nodd=left\\\\\\#right\n"
	if out.String() != wantOutput {
		t.Fatalf("writeProperties() = %q, want %q", out.String(), wantOutput)
	}
	got, err = readProperties([]byte(out.String()), format{})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("readProperties() after writing = %#v, %v, want %#v", got, err, want)
	}
}

func TestSimpleFormatRejectsMalformedInput(t *testing.T) {
	tests := []struct {
		read  func([]byte, format) (value, error)
		input string
		want  string
	}{
		{readURLEncoded, "good=x&bad%Q0=y", "field 2 key"},
		{readURLEncoded, "a=%", "field 1 value"},
		{readURLEncoded, "a=%FF", "UTF-8"},
		{readProperties, "valid=yes\nbad=\\u12xz", "line 2 value"},
		{readProperties, "\\uu0020=value", "line 1 key"},
		{readProperties, "bad=\\uD800\\u0061", "surrogate"},
		{readProperties, "bad=\\uDC00", "surrogate"},
		{readProperties, "bad=\\", "line 1"},
		{readProperties, "bad=\\\n", "line 1"},
		{readProperties, "bad=\xff", "UTF-8"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got, err := tt.read([]byte(tt.input), format{}); err == nil ||
				!strings.Contains(err.Error(), tt.want) || got.kind != "" {
				t.Fatalf("read(%q) = %#v, %v, want diagnostic containing %q", tt.input, got, err, tt.want)
			}
		})
	}
}

func TestSimpleFormatOptionsAndBounds(t *testing.T) {
	tests := []struct {
		name, field string
		read        func([]byte, format) (value, error)
		write       func(io.Writer, value, format) error
	}{
		{"urlencoded", "x=1&", readURLEncoded, writeURLEncoded},
		{"properties", "x=1\n", readProperties, writeProperties},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			readOptions := format{options: map[string]value{
				"other": {}, "encoding": {kind: "string", text: "UTF-8"},
			}}
			if _, err := tt.read(nil, readOptions); err == nil || !strings.Contains(err.Error(), `"encoding"`) {
				t.Fatalf("reader with unsupported options returned %v", err)
			}
			object := value{kind: "map", fields: []field{simpleTestField("key", "value")}}
			for name, v := range map[string]value{
				"encoding": {kind: "string", text: "Latin-1"}, "deferred": {kind: "boolean", flag: true},
				"bufferSize": {kind: "decimal", text: "8.9"}, "other": {kind: "string"},
			} {
				f := format{options: map[string]value{name: v}}
				if err := tt.write(io.Discard, object, f); err == nil || !strings.Contains(err.Error(), name) {
					t.Errorf("writer with invalid %s returned %v", name, err)
				}
			}
			if got, err := tt.read([]byte(strings.Repeat(tt.field, maxNodes-1)), format{}); err != nil ||
				len(got.fields) != maxNodes-1 {
				t.Fatalf("reader at node limit returned %d fields, %v", len(got.fields), err)
			}
			if _, err := tt.read([]byte(strings.Repeat(tt.field, maxNodes)), format{}); err == nil ||
				!strings.Contains(err.Error(), "node limit") {
				t.Fatalf("reader above node limit returned %v", err)
			}
			if err := tt.write(io.Discard, value{kind: "map", fields: make([]field, maxNodes)}, format{}); err == nil ||
				!strings.Contains(err.Error(), "node limit") {
				t.Fatalf("writer above node limit returned %v", err)
			}
			for _, item := range []field{
				{name: "nested", value: value{kind: "list"}},
				{name: "attrs", value: value{kind: "string"}, attrs: []field{simpleTestField("x", "1")}},
				simpleTestField("invalid UTF-8", string([]byte{0xff})),
			} {
				if err := tt.write(io.Discard, value{kind: "map", fields: []field{item}}, format{}); err == nil {
					t.Errorf("writer accepted %#v", item)
				}
			}
			if err := tt.write(simpleTestShortWriter{}, object, format{}); !errors.Is(err, io.ErrShortWrite) {
				t.Fatalf("writer with short write returned %v", err)
			}
		})
	}
}

type simpleTestShortWriter struct{}

func (simpleTestShortWriter) Write([]byte) (int, error) { return 0, nil }
