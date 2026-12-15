package dwgo

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func csvTestString(s string) value { return value{kind: "string", text: s} }

func csvTestList(items ...value) value { return value{kind: "list", items: items} }

func csvTestMap(fields ...field) value { return value{kind: "map", fields: fields} }

func csvTestField(name, text string) field { return field{name: name, value: csvTestString(text)} }

func TestReadCSV(t *testing.T) {
	t.Run("ordered string fields", func(t *testing.T) {
		input := "name,revenue,note\r\nFirst Owned,1.25,\r\n\r\nSecond Owned,2.5,\"one\r\ntwo\""
		want := csvTestList(
			csvTestMap(csvTestField("name", "First Owned"), csvTestField("revenue", "1.25"), csvTestField("note", "")),
			csvTestMap(csvTestField("name", "Second Owned"), csvTestField("revenue", "2.5"), csvTestField("note", "one\r\ntwo")),
		)
		got, err := readCSV([]byte(input), format{mime: "application/csv"})
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("readCSV() = %#v, %v, want %#v", got, err, want)
		}
	})
	t.Run("headerless custom dialect", func(t *testing.T) {
		f := format{mime: "application/csv", options: map[string]value{
			"header": {kind: "boolean"}, "ignoreEmptyLine": {kind: "boolean"},
			"separator": csvTestString("§"), "quote": csvTestString("'"), "escape": csvTestString("!"),
		}}
		input := "'a§b'§c!§d§'it!'s'§'can''t'§\n\n"
		want := csvTestList(
			csvTestList(csvTestString("a§b"), csvTestString("c§d"), csvTestString("it's"), csvTestString("can't"), csvTestString("")),
			csvTestList(csvTestString("")),
		)
		got, err := readCSV([]byte(input), f)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("readCSV() = %#v, %v, want %#v", got, err, want)
		}
	})
	t.Run("empty and header only", func(t *testing.T) {
		for _, input := range []string{"", "\n\r\n", "name,count\n"} {
			got, err := readCSV([]byte(input), format{})
			if err != nil || !reflect.DeepEqual(got, csvTestList()) {
				t.Fatalf("readCSV(%q) = %#v, %v, want empty list", input, got, err)
			}
		}
	})
	t.Run("invalid records", func(t *testing.T) {
		for _, input := range []string{"name\n\"unterminated", "name\n\"closed\"x", "name\nx,y"} {
			if _, err := readCSV([]byte(input), format{}); err == nil {
				t.Errorf("readCSV(%q) accepted an invalid record", input)
			}
		}
	})
}

func TestReadCSVNodeLimit(t *testing.T) {
	f := format{options: map[string]value{"header": {kind: "boolean"}}}
	for _, input := range []string{strings.Repeat("x\n", 175_001), strings.Repeat(",", 175_000)} {
		if _, err := readCSV([]byte(input), f); err == nil || !strings.Contains(err.Error(), "175000") {
			t.Fatalf("readCSV() for oversized input returned %v", err)
		}
	}
	if _, err := readCSV([]byte(strings.Repeat(",", 174_997)), f); err != nil {
		t.Fatalf("readCSV() at the node limit: %v", err)
	}
}

func TestWriteCSV(t *testing.T) {
	tests := []struct {
		name    string
		input   value
		options map[string]value
		want    string
	}{
		{
			name: "exact legacy newline",
			input: csvTestList(csvTestMap(csvTestField("label", "owned"),
				field{name: "count", value: value{kind: "integer", text: "7"}})),
			options: map[string]value{"lineSeparator": csvTestString("\n")},
			want:    "label,count\nowned,7\n",
		},
		{
			name: "custom dialect and null cell",
			input: csvTestList(csvTestMap(csvTestField("name", "a;b"), csvTestField("note", "it's!"),
				field{name: "empty", value: value{kind: "null"}})),
			options: map[string]value{
				"quoteHeader": {kind: "boolean", flag: true}, "lineSeparator": csvTestString("\r\n"),
				"separator": csvTestString(";"), "quote": csvTestString("'"), "escape": csvTestString("!"),
			},
			want: "'name';'note';'empty'\r\n'a;b';'it!'s!!';\r\n",
		},
		{
			name:  "quote header separately from values",
			input: csvTestList(csvTestMap(csvTestField("a", "b"), csvTestField("c", ""))),
			options: map[string]value{
				"quoteValues": {kind: "boolean", flag: true}, "lineSeparator": csvTestString("\r"),
			},
			want: "a,c\r\"b\",\"\"\r",
		},
		{
			name:  "headerless rows",
			input: csvTestList(csvTestList(csvTestString("")), csvTestList(csvTestString("second"))),
			options: map[string]value{
				"header": {kind: "boolean"},
			},
			want: "\"\"\nsecond\n",
		},
		{
			name: "columns follow first row",
			input: csvTestList(csvTestMap(csvTestField("b", "first"), csvTestField("a", "second")),
				csvTestMap(csvTestField("a", "fourth"), csvTestField("b", "third"))),
			want: "b,a\nfirst,second\nthird,fourth\n",
		},
		{name: "empty output", input: csvTestList()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			err := writeCSV(&out, tt.input, format{mime: "application/csv", options: tt.options})
			if err != nil || out.String() != tt.want {
				t.Fatalf("writeCSV() = %q, %v, want %q", out.String(), err, tt.want)
			}
		})
	}
}

type csvTestFailWriter struct{ err error }

func (w csvTestFailWriter) Write([]byte) (int, error) { return 0, w.err }

func TestWriteCSVWriterError(t *testing.T) {
	want := errors.New("output limit")
	input := csvTestList(csvTestMap(csvTestField("name", strings.Repeat("a", 8192))))
	for _, tc := range []struct{ writer, want error }{{want, want}, {nil, io.ErrShortWrite}} {
		if err := writeCSV(csvTestFailWriter{err: tc.writer}, input, format{}); !errors.Is(err, tc.want) {
			t.Fatalf("writeCSV() = %v, want %v", err, tc.want)
		}
	}
}

func TestCSVDirectives(t *testing.T) {
	result, err := Execute(t.Context(), dataweave.Request{
		APIVersion: "67.0",
		Source: `%dw 2.0
input records application/csv separator=";"
output application/csv header=false, quoteValues=true, lineSeparator="\r\n"
---
records`,
		Inputs: map[string]dataweave.Input{"records": {Data: []byte("label;count\nowned;7\n")}},
	})
	const want = "\"owned\",\"7\"\r\n"
	if err != nil || result.MIMEType != "application/csv" || string(result.Data) != want {
		t.Fatalf("Execute() = %q (%s), %v, want %q", result.Data, result.MIMEType, err, want)
	}
}
