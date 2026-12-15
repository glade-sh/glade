package dwgo

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"mime/multipart"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func multipartTestFormat() format {
	return format{mime: "multipart/form-data", options: map[string]value{"boundary": evalText("sample")}}
}

func multipartTestObject(fields ...field) value { return value{kind: "map", fields: fields} }

func multipartTestField(name, text string) field { return field{name: name, value: evalText(text)} }

func multipartTestGet(v value, name string) value {
	for _, member := range v.fields {
		if member.name == name {
			return member.value
		}
	}
	return value{}
}

func TestReadMultipartOrderedParts(t *testing.T) {
	binary := "\x00\xff\r\n\x80"
	wire := "note\r\n--sample\r\ncontent-disposition: form-data; name=entry\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\nX-Label: first\r\nX-Label: second\r\n\r\n café \r\n\r\n" +
		"--sample\r\nContent-Disposition: form-data; name=entry; filename=\"dir/file.bin\"\r\n" +
		"Content-Type: application/x-example\r\n\r\n" + binary + "\r\n" +
		"--sample\r\nContent-Disposition: form-data; name=record\r\n" +
		"Content-Type: application/json\r\n\r\n{\"count\":7}\r\n--sample--\r\nepilogue"
	got, err := readMultipart([]byte(wire), multipartTestFormat())
	if err != nil {
		t.Fatal(err)
	}
	if preamble := multipartTestGet(got, "preamble"); preamble.kind != "string" || preamble.text != "note" {
		t.Fatalf("preamble = %#v", preamble)
	}
	parts := multipartTestGet(got, "parts").fields
	if len(parts) != 3 || parts[0].name != "entry" || parts[1].name != "entry" || parts[2].name != "record" {
		t.Fatalf("parts = %#v", parts)
	}
	first := multipartTestGet(parts[0].value, "content")
	if first.kind != "string" || first.text != " café \r\n" {
		t.Fatalf("text = %#v", first)
	}
	firstHeaders := multipartTestGet(parts[0].value, "headers")
	var labels []string
	for _, header := range firstHeaders.fields {
		if header.name == "X-Label" {
			labels = append(labels, header.value.text)
		}
	}
	if !reflect.DeepEqual(labels, []string{"first", "second"}) {
		t.Fatalf("X-Label values = %v", labels)
	}
	second := multipartTestGet(parts[1].value, "content")
	if second.kind != "blob" || second.text != base64.StdEncoding.EncodeToString([]byte(binary)) {
		t.Fatalf("binary = %#v", second)
	}
	secondHeaders := multipartTestGet(parts[1].value, "headers")
	disposition := multipartTestGet(secondHeaders, "Content-Disposition")
	if multipartTestGet(disposition, "filename").text != "dir/file.bin" || multipartTestGet(disposition, "subtype").text != "form-data" {
		t.Fatalf("Content-Disposition = %#v", disposition)
	}
	third := multipartTestGet(parts[2].value, "content")
	if third.kind != "map" || multipartTestGet(third, "count").text != "7" {
		t.Fatalf("JSON content = %#v", third)
	}
	var out bytes.Buffer
	if err := writeMultipart(&out, got, multipartTestFormat()); err != nil {
		t.Fatal(err)
	}
	again, err := readMultipart(out.Bytes(), multipartTestFormat())
	if err != nil || !reflect.DeepEqual(got, again) {
		t.Fatalf("read/write/read = %#v, %v", again, err)
	}
}

func TestReadMultipartContentTypeDefaults(t *testing.T) {
	wire := []byte("--sample\nContent-Disposition: form-data; name=message\n\nhello\n--sample--")
	for _, tc := range []struct{ media, kind, content string }{
		{"", "blob", "aGVsbG8="},
		{"text/plain", "string", "hello"},
	} {
		f := multipartTestFormat()
		if tc.media != "" {
			f.options["defaultContentType"] = evalText(tc.media)
		}
		got, err := readMultipart(wire, f)
		if err != nil {
			t.Fatal(err)
		}
		part := multipartTestGet(multipartTestGet(got, "parts"), "message")
		content := multipartTestGet(part, "content")
		if content.kind != tc.kind || content.text != tc.content {
			t.Fatalf("content for %q = %#v", tc.media, content)
		}
		if multipartTestGet(multipartTestGet(part, "headers"), "Content-Type").kind != "" {
			t.Fatal("default Content-Type became a wire header")
		}
	}
}

func TestReadMultipartPartMediaAndRawTransferEncoding(t *testing.T) {
	wire := "--sample\r\nContent-Disposition: form-data; name=table\r\n" +
		"Content-Type: application/csv; separator=.\r\n\r\nleft.right\r\na.b\r\n" +
		"--sample\r\nContent-Disposition: form-data; name=encoded\r\n" +
		"Content-Type: text/plain\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n=00=FF\r\n--sample--\r\n"
	got, err := readMultipart([]byte(wire), multipartTestFormat())
	if err != nil {
		t.Fatal(err)
	}
	parts := multipartTestGet(got, "parts")
	rows := multipartTestGet(multipartTestGet(parts, "table"), "content")
	if rows.kind != "list" || len(rows.items) != 1 || multipartTestGet(rows.items[0], "right").text != "b" {
		t.Fatalf("CSV content = %#v", rows)
	}
	encoded := multipartTestGet(multipartTestGet(parts, "encoded"), "content")
	if encoded.kind != "blob" || encoded.text != "PTAwPUZG" {
		t.Fatalf("transfer-encoded content = %#v", encoded)
	}
	var out bytes.Buffer
	if err := writeMultipart(&out, got, multipartTestFormat()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "left.right\na.b") || !strings.Contains(out.String(), "\r\n\r\n=00=FF\r\n") {
		t.Fatalf("multipart output = %q", out.String())
	}
}

func TestWriteMultipartDispositionAndTypedContent(t *testing.T) {
	parts := multipartTestObject(
		field{name: "implicit", value: multipartTestObject(multipartTestField("content", "raw\x00text\n--sample"))},
		field{name: "overridden", value: multipartTestObject(
			field{name: "headers", value: multipartTestObject(
				field{name: "content-disposition", value: multipartTestObject(
					multipartTestField("name", "explicit"), multipartTestField("filename", `a"b.json`),
				)},
				multipartTestField("Content-Type", "application/json"),
			)},
			field{name: "content", value: multipartTestObject(multipartTestField("color", "red"))},
		)},
	)
	var out bytes.Buffer
	if err := writeMultipart(&out, multipartTestObject(field{name: "parts", value: parts}), multipartTestFormat()); err != nil {
		t.Fatal(err)
	}
	reader := multipart.NewReader(&out, "sample")
	for _, want := range []struct{ name, filename, content string }{
		{"implicit", "", "raw\x00text\n--sample"},
		{"explicit", `a"b.json`, "{\n  \"color\": \"red\"\n}"},
	} {
		part, err := reader.NextRawPart()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(part)
		if err != nil || part.FormName() != want.name || part.FileName() != want.filename || string(body) != want.content {
			t.Fatalf("part = %q %q %q, %v", part.FormName(), part.FileName(), body, err)
		}
	}
	if _, err := reader.NextRawPart(); err != io.EOF {
		t.Fatalf("trailing multipart data: %v", err)
	}
}

func TestMultipartLimitsAndInvalidInput(t *testing.T) {
	const emptyPart = "--sample\r\nContent-Disposition: form-data; name=item\r\n\r\n\r\n"
	for _, tc := range []struct{ name, wire, want string }{
		{"truncated", strings.TrimSuffix(emptyPart, "\r\n"), "EOF"},
		{"part count", strings.Repeat(emptyPart, multipartMaxParts+1) + "--sample--\r\n", "part limit"},
		{"input size", strings.Repeat("x", dataweave.MaxPayloadBytes+1), "byte limit"},
		{"text encoding", "--sample\r\nContent-Type: text/plain\r\n\r\n\xff\r\n--sample--\r\n", "UTF-8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := readMultipart([]byte(tc.wire), multipartTestFormat()); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("readMultipart error = %v, want %q", err, tc.want)
			}
		})
	}
	for _, name := range []string{"missing", "invalid", "unsupported"} {
		t.Run(name, func(t *testing.T) {
			f := multipartTestFormat()
			switch name {
			case "missing":
				delete(f.options, "boundary")
			case "invalid":
				f.options["boundary"] = evalText("bad\r\nboundary")
			case "unsupported":
				f.options["deferred"] = value{kind: "boolean", flag: true}
			}
			if _, err := readMultipart([]byte("--sample--\r\n"), f); err == nil {
				t.Fatal("reader accepted invalid options")
			}
			if err := writeMultipart(io.Discard, multipartTestObject(field{name: "parts", value: multipartTestObject()}), f); err == nil {
				t.Fatal("writer accepted invalid options")
			}
		})
	}
	for _, tc := range []struct{ name, content, want string }{
		{"boundary collision", "text\r\n--sample\r\ntext", "boundary"},
		{"output size", strings.Repeat("x", dataweave.MaxPayloadBytes), "byte limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			part := field{name: "item", value: multipartTestObject(multipartTestField("content", tc.content))}
			v := multipartTestObject(field{name: "parts", value: multipartTestObject(part)})
			if err := writeMultipart(io.Discard, v, multipartTestFormat()); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("writeMultipart error = %v, want %q", err, tc.want)
			}
		})
	}
	tooManyParts := value{kind: "map", fields: make([]field, multipartMaxParts+1)}
	v := multipartTestObject(field{name: "parts", value: tooManyParts})
	if err := writeMultipart(io.Discard, v, multipartTestFormat()); err == nil || !strings.Contains(err.Error(), "part limit") {
		t.Fatalf("writeMultipart with too many parts = %v", err)
	}
}

type multipartTestErrorWriter struct{ err error }

func (w multipartTestErrorWriter) Write([]byte) (int, error) { return 0, w.err }

func TestWriteMultipartRejectsHeaderInjectionAndWriterErrors(t *testing.T) {
	part := field{name: "item", value: multipartTestObject(
		field{name: "headers", value: multipartTestObject(multipartTestField("X-Test", "value\r\nInjected: yes"))},
		multipartTestField("content", "text"),
	)}
	v := multipartTestObject(field{name: "parts", value: multipartTestObject(part)})
	if err := writeMultipart(io.Discard, v, multipartTestFormat()); err == nil || !strings.Contains(err.Error(), "header") {
		t.Fatalf("writeMultipart with unsafe header = %v", err)
	}
	want := errors.New("output stopped")
	v = multipartTestObject(field{name: "parts", value: multipartTestObject()})
	if err := writeMultipart(multipartTestErrorWriter{want}, v, multipartTestFormat()); !errors.Is(err, want) {
		t.Fatalf("writeMultipart with failing writer = %v", err)
	}
}
